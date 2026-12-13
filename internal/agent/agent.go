package agent

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/theweebsamurai/pocketgrid/internal/protocol"
)

type Config struct {
	ControllerURL   string   `json:"controller_url"`
	NodeID          string   `json:"node_id"`
	NodeToken       string   `json:"node_token"`
	Name            string   `json:"name"`
	AllowedSSIDs    []string `json:"allowed_ssids"`
	RequireCharging bool     `json:"require_charging"`
	MinBatteryPct   int      `json:"min_battery_pct"`
	IntervalSeconds int      `json:"interval_seconds"`
}

func (c *Config) interval() time.Duration {
	if c.IntervalSeconds <= 0 {
		return 15 * time.Second
	}
	return time.Duration(c.IntervalSeconds) * time.Second
}

func Load(path string) (Config, error) {
	var c Config
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	return c, json.Unmarshal(b, &c)
}
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0600)
}

func Enroll(controllerURL, joinToken, name string, labels map[string]string, configPath string) (Config, error) {
	req := protocol.RegisterRequest{Name: name, Labels: labels}
	b, _ := json.Marshal(req)
	h, err := http.NewRequest(http.MethodPost, strings.TrimRight(controllerURL, "/")+"/v1/nodes/register", bytes.NewReader(b))
	if err != nil {
		return Config{}, err
	}
	h.Header.Set("Content-Type", "application/json")
	h.Header.Set("X-PocketGrid-Token", joinToken)
	resp, err := (&http.Client{Timeout: 15 * time.Second}).Do(h)
	if err != nil {
		return Config{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return Config{}, fmt.Errorf("enrollment failed: %s", resp.Status)
	}
	var out protocol.RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return Config{}, err
	}
	c := Config{ControllerURL: strings.TrimRight(controllerURL, "/"), NodeID: out.Node.ID, NodeToken: out.Token, Name: name, RequireCharging: true, MinBatteryPct: 65, IntervalSeconds: 15}
	return c, Save(configPath, c)
}

func Run(configPath string, once bool) error {
	c, err := Load(configPath)
	if err != nil {
		return err
	}
	for {
		if err := heartbeat(c); err != nil {
			fmt.Fprintf(os.Stderr, "heartbeat: %v\n", err)
		} else {
			_ = syncAllocations(c)
		}
		if once {
			return nil
		}
		time.Sleep(c.interval())
	}
}

var running = map[string]*exec.Cmd{}

func syncAllocations(c Config) error {
	req, e := http.NewRequest(http.MethodGet, c.ControllerURL+"/v1/nodes/"+c.NodeID+"/allocations", nil)
	if e != nil {
		return e
	}
	req.Header.Set("X-PocketGrid-Node-Token", c.NodeToken)
	resp, e := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	var all []protocol.Allocation
	if e = json.NewDecoder(resp.Body).Decode(&all); e != nil {
		return e
	}
	wanted := map[string]protocol.Allocation{}
	for _, a := range all {
		wanted[a.ID] = a
		if _, ok := running[a.ID]; !ok {
			start(c, a)
		}
	}
	for id, cmd := range running {
		if _, ok := wanted[id]; !ok && cmd.Process != nil {
			_ = cmd.Process.Kill()
			delete(running, id)
		}
	}
	return nil
}
func start(c Config, a protocol.Allocation) {
	if len(a.Command) == 0 {
		return
	}
	cmd := exec.Command(a.Command[0], a.Command[1:]...)
	out, e := cmd.StdoutPipe()
	if e != nil {
		return
	}
	cmd.Stderr = cmd.Stdout
	if e = cmd.Start(); e != nil {
		report(c, a.ID, "error", e.Error()+"\n")
		return
	}
	running[a.ID] = cmd
	report(c, a.ID, "running", "")
	go func() {
		scanner := bufio.NewScanner(out)
		// Permit a single log line up to 1 MiB without silently truncating it.
		scanner.Buffer(make([]byte, 4096), 1024*1024)
		for scanner.Scan() {
			report(c, a.ID, "running", scanner.Text()+"\n")
		}
		if err := scanner.Err(); err != nil {
			report(c, a.ID, "error", "log stream: "+err.Error()+"\n")
		}
		e := cmd.Wait()
		delete(running, a.ID)
		if e != nil {
			report(c, a.ID, "exited", e.Error()+"\n")
		} else {
			report(c, a.ID, "exited", "")
		}
	}()
}
func report(c Config, id, status, line string) {
	b, _ := json.Marshal(protocol.AllocationReport{Status: status, Log: line})
	r, _ := http.NewRequest(http.MethodPost, c.ControllerURL+"/v1/nodes/"+c.NodeID+"/allocations/"+id+"/report", bytes.NewReader(b))
	if r == nil {
		return
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-PocketGrid-Node-Token", c.NodeToken)
	resp, e := (&http.Client{Timeout: 12 * time.Second}).Do(r)
	if e == nil {
		resp.Body.Close()
	}
}

func heartbeat(c Config) error {
	health, state := inspect(c)
	b, _ := json.Marshal(protocol.HeartbeatRequest{State: state, Health: health})
	req, err := http.NewRequest(http.MethodPost, c.ControllerURL+"/v1/nodes/"+c.NodeID+"/heartbeat", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-PocketGrid-Node-Token", c.NodeToken)
	resp, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("controller returned %s", resp.Status)
	}
	return nil
}

func inspect(c Config) (protocol.Health, protocol.NodeState) {
	h := protocol.Health{BatteryPct: -1}
	readTermuxBattery(&h)
	readTermuxWiFi(&h)
	readDisk(&h)
	if len(c.AllowedSSIDs) > 0 && !contains(c.AllowedSSIDs, h.WiFiSSID) {
		h.Reason = "not connected to an approved Wi-Fi network"
		return h, protocol.StateDraining
	}
	if c.RequireCharging && !h.IsCharging {
		h.Reason = "not charging"
		return h, protocol.StateDraining
	}
	if c.MinBatteryPct > 0 && h.BatteryPct >= 0 && h.BatteryPct < c.MinBatteryPct {
		h.Reason = "battery below minimum"
		return h, protocol.StateDraining
	}
	return h, protocol.StateReady
}

func readTermuxBattery(h *protocol.Health) {
	out, err := exec.Command("termux-battery-status").Output()
	if err != nil {
		return
	}
	var v struct {
		Percentage int    `json:"percentage"`
		Plugged    string `json:"plugged"`
		Status     string `json:"status"`
	}
	if json.Unmarshal(out, &v) == nil {
		h.BatteryPct = v.Percentage
		h.IsCharging = v.Plugged != "UNPLUGGED" || strings.EqualFold(v.Status, "charging")
	}
}
func readTermuxWiFi(h *protocol.Health) {
	out, err := exec.Command("termux-wifi-connectioninfo").Output()
	if err != nil {
		return
	}
	var v struct {
		SSID  string `json:"ssid"`
		BSSID string `json:"bssid"`
	}
	if json.Unmarshal(out, &v) == nil {
		h.WiFiSSID, h.WiFiBSSID = strings.Trim(v.SSID, "\""), v.BSSID
	}
}
func readDisk(h *protocol.Health) {
	var s syscallStatfs
	if statfs(os.Getenv("HOME"), &s) == nil {
		h.FreeStorageMB = int64(s.Bavail) * int64(s.Bsize) / (1024 * 1024)
	}
}
func contains(values []string, target string) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}

// statfs is isolated behind OS-specific source files so the agent can build on Termux and laptops.
type syscallStatfs struct {
	Bavail uint64
	Bsize  int64
}

var statfs = func(path string, s *syscallStatfs) error {
	return errors.New("storage inspection unsupported on this build")
}
