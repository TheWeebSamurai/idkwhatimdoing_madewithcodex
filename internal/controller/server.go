package controller

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/theweebsamurai/pocketgrid/internal/protocol"
)

type Server struct {
	store        *Store
	joinToken    string
	adminToken   string
	offlineAfter time.Duration
}

func NewServer(store *Store, joinToken, adminToken string, offlineAfter time.Duration) *Server {
	return &Server{store: store, joinToken: joinToken, adminToken: adminToken, offlineAfter: offlineAfter}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("POST /v1/nodes/register", s.register)
	mux.HandleFunc("POST /v1/nodes/{id}/heartbeat", s.heartbeat)
	mux.HandleFunc("GET /v1/nodes", s.nodes)
	mux.HandleFunc("POST /v1/nodes/{id}/drain", s.drain)
	mux.HandleFunc("POST /v1/nodes/{id}/ready", s.ready)
	return logging(mux)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r, s.joinToken) {
		http.Error(w, "invalid join token", http.StatusUnauthorized)
		return
	}
	var req protocol.RegisterRequest
	if !decode(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len(req.Name) > 64 {
		http.Error(w, "name is required and must be at most 64 characters", http.StatusBadRequest)
		return
	}
	node, token, err := s.store.Register(req.Name, req.Labels)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, protocol.RegisterResponse{Node: node, Token: token})
}

func (s *Server) heartbeat(w http.ResponseWriter, r *http.Request) {
	var req protocol.HeartbeatRequest
	if !decode(w, r, &req) {
		return
	}
	node, err := s.store.Heartbeat(r.PathValue("id"), r.Header.Get("X-PocketGrid-Node-Token"), req.State, req.Health)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) nodes(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r, s.adminToken) {
		http.Error(w, "invalid admin token", http.StatusUnauthorized)
		return
	}
	writeJSON(w, http.StatusOK, s.store.Nodes(s.offlineAfter))
}

func (s *Server) drain(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r, s.adminToken) {
		http.Error(w, "invalid admin token", http.StatusUnauthorized)
		return
	}
	var req protocol.DrainRequest
	if !decode(w, r, &req) {
		return
	}
	node, err := s.store.Drain(r.PathValue("id"), strings.TrimSpace(req.Reason))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r, s.adminToken) {
		http.Error(w, "invalid admin token", http.StatusUnauthorized)
		return
	}
	node, err := s.store.Ready(r.PathValue("id"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, node)
}

func (s *Server) authorized(r *http.Request, expected string) bool {
	return expected != "" && r.Header.Get("X-PocketGrid-Token") == expected
}
func decode(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(target); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(started).Round(time.Millisecond))
	})
}
