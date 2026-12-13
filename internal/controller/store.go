package controller

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/theweebsamurai/pocketgrid/internal/protocol"
)

type storedNode struct {
	Node        protocol.Node `json:"node"`
	Token       string        `json:"token"`
	ManualDrain bool          `json:"manual_drain,omitempty"`
}

type diskState struct {
	Nodes map[string]storedNode       `json:"nodes"`
	Jobs  map[string]protocol.JobSpec `json:"jobs"`
	Logs  map[string]string           `json:"logs"`
}

type Store struct {
	mu    sync.RWMutex
	path  string
	nodes map[string]storedNode
	jobs  map[string]protocol.JobSpec
	logs  map[string]string
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, nodes: make(map[string]storedNode), jobs: make(map[string]protocol.JobSpec), logs: make(map[string]string)}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var d diskState
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, err
	}
	if d.Nodes != nil {
		s.nodes = d.Nodes
	}
	if d.Jobs != nil {
		s.jobs = d.Jobs
	}
	if d.Logs != nil {
		s.logs = d.Logs
	}
	return s, nil
}

func (s *Store) ApplyJob(j protocol.JobSpec) (protocol.JobSpec, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if j.Name == "" || len(j.Command) == 0 {
		return protocol.JobSpec{}, errors.New("name and command are required")
	}
	if j.Replicas < 1 {
		j.Replicas = 1
	}
	if j.ID == "" {
		id, err := randomHex(12)
		if err != nil {
			return protocol.JobSpec{}, err
		}
		j.ID = id
		j.CreatedAt = time.Now().UTC()
	}
	s.jobs[j.ID] = j
	return j, s.persistLocked()
}
func (s *Store) Jobs() []protocol.JobSpec {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]protocol.JobSpec, 0, len(s.jobs))
	for _, j := range s.jobs {
		out = append(out, j)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}
func (s *Store) Allocations(nodeID, token string) ([]protocol.Allocation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n, ok := s.nodes[nodeID]
	if !ok || n.Token != token {
		return nil, errors.New("unknown node or invalid node token")
	}
	if n.Node.State != protocol.StateReady {
		return []protocol.Allocation{}, nil
	}
	out := []protocol.Allocation{}
	used := 0
	for _, id := range sortedJobIDs(s.jobs) {
		j := s.jobs[id]
		if !matches(n.Node.Labels, j.Selector) {
			continue
		}
		for r := 0; r < j.Replicas; r++ {
			if used%len(s.nodes) == 0 && r > 0 {
			}
			eligible := s.eligibleLocked(j)
			if len(eligible) == 0 {
				break
			}
			target := eligible[r%len(eligible)]
			if target == nodeID {
				out = append(out, protocol.Allocation{ID: j.ID + "-" + string(rune('0'+r)), JobID: j.ID, Name: j.Name, Command: j.Command})
			}
			used++
		}
	}
	return out, nil
}
func (s *Store) Report(nodeID, token, allocationID string, r protocol.AllocationReport) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n, ok := s.nodes[nodeID]
	if !ok || n.Token != token {
		return errors.New("unknown node or invalid node token")
	}
	if r.Log != "" {
		s.logs[allocationID] += r.Log
		if len(s.logs[allocationID]) > 65536 {
			s.logs[allocationID] = s.logs[allocationID][len(s.logs[allocationID])-65536:]
		}
	}
	return s.persistLocked()
}
func (s *Store) Logs(id string) string { s.mu.RLock(); defer s.mu.RUnlock(); return s.logs[id] }
func (s *Store) eligibleLocked(j protocol.JobSpec) []string {
	out := []string{}
	for id, n := range s.nodes {
		if n.Node.State == protocol.StateReady && matches(n.Node.Labels, j.Selector) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}
func matches(have, want map[string]string) bool {
	for k, v := range want {
		if have[k] != v {
			return false
		}
	}
	return true
}
func sortedJobIDs(jobs map[string]protocol.JobSpec) []string {
	out := make([]string, 0, len(jobs))
	for id := range jobs {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func (s *Store) Register(name string, labels map[string]string) (protocol.Node, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	id, err := randomHex(12)
	if err != nil {
		return protocol.Node{}, "", err
	}
	token, err := randomHex(32)
	if err != nil {
		return protocol.Node{}, "", err
	}
	if labels == nil {
		labels = map[string]string{}
	}
	n := protocol.Node{ID: id, Name: name, Labels: labels, State: protocol.StateReady, JoinedAt: now, LastHeartbeat: now}
	s.nodes[id] = storedNode{Node: n, Token: token}
	return n, token, s.persistLocked()
}

func (s *Store) Heartbeat(id, token string, state protocol.NodeState, health protocol.Health) (protocol.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.nodes[id]
	if !ok || v.Token != token {
		return protocol.Node{}, errors.New("unknown node or invalid node token")
	}
	if state != protocol.StateReady && state != protocol.StateBusy && state != protocol.StateDraining {
		return protocol.Node{}, errors.New("invalid state")
	}
	v.Node.State, v.Node.Health, v.Node.LastHeartbeat = state, health, time.Now().UTC()
	if v.ManualDrain {
		v.Node.State = protocol.StateDraining
		v.Node.Health.Reason = "operator requested drain"
	}
	s.nodes[id] = v
	return v.Node, s.persistLocked()
}

func (s *Store) Drain(id, reason string) (protocol.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.nodes[id]
	if !ok {
		return protocol.Node{}, errors.New("node not found")
	}
	v.Node.State = protocol.StateDraining
	v.Node.Health.Reason = reason
	v.ManualDrain = true
	s.nodes[id] = v
	return v.Node, s.persistLocked()
}

func (s *Store) Ready(id string) (protocol.Node, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.nodes[id]
	if !ok {
		return protocol.Node{}, errors.New("node not found")
	}
	v.ManualDrain = false
	v.Node.State = protocol.StateReady
	v.Node.Health.Reason = ""
	s.nodes[id] = v
	return v.Node, s.persistLocked()
}

func (s *Store) Nodes(offlineAfter time.Duration) []protocol.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	now := time.Now().UTC()
	out := make([]protocol.Node, 0, len(s.nodes))
	for _, v := range s.nodes {
		n := v.Node
		if now.Sub(n.LastHeartbeat) > offlineAfter {
			n.State = protocol.StateOffline
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Store) persistLocked() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(diskState{Nodes: s.nodes, Jobs: s.jobs, Logs: s.logs}, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func randomHex(bytes int) (string, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
