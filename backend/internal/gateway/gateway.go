// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package gateway

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store persists Idempotency-Key results before and after side effects so retries
// never re-execute a physical controller command.
type Store interface {
	Get(key string) (Result, bool, error)
	// PutIfAbsent returns (stored, created, err). created=false means a concurrent writer won.
	PutIfAbsent(key string, r Result) (Result, bool, error)
	Put(key string, r Result) error
}

type Result struct {
	ProviderID string         `json:"provider_id"`
	State      string         `json:"state"`
	Evidence   map[string]any `json:"evidence,omitempty"`
	Command    string         `json:"command,omitempty"`
	Target     string         `json:"target,omitempty"`
	At         time.Time      `json:"at"`
}

type MemoryStore struct {
	mu   sync.Mutex
	data map[string]Result
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{data: map[string]Result{}} }

func (s *MemoryStore) Get(key string) (Result, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key]
	return r, ok, nil
}

func (s *MemoryStore) Put(key string, r Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = r
	return nil
}

func (s *MemoryStore) PutIfAbsent(key string, r Result) (Result, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.data[key]; ok {
		return existing, false, nil
	}
	s.data[key] = r
	return r, true, nil
}

// FileStore is a durable demo store for single-node Action Gateway deploys.
type FileStore struct {
	path string
	mu   sync.Mutex
	data map[string]Result
}

func NewFileStore(path string) (*FileStore, error) {
	s := &FileStore{path: path, data: map[string]Result{}}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if err == nil && len(b) > 0 {
		_ = json.Unmarshal(b, &s.data)
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return s, nil
}

func (s *FileStore) Get(key string) (Result, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.data[key]
	return r, ok, nil
}

func (s *FileStore) Put(key string, r Result) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = r
	b, _ := json.MarshalIndent(s.data, "", "  ")
	return os.WriteFile(s.path, b, 0o600)
}

func (s *FileStore) PutIfAbsent(key string, r Result) (Result, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.data[key]; ok {
		return existing, false, nil
	}
	s.data[key] = r
	b, _ := json.MarshalIndent(s.data, "", "  ")
	if err := os.WriteFile(s.path, b, 0o600); err != nil {
		return Result{}, false, err
	}
	return r, true, nil
}

type Server struct {
	Store Store
	Now   func() time.Time
}

func NewServer(st Store) *Server {
	return &Server{Store: st, Now: func() time.Time { return time.Now().UTC() }}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok", "product": "zyvor-action-gateway"})
	})
	mux.HandleFunc("POST /v1/actions", s.execute)
	return mux
}

func (s *Server) execute(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, `{"error":"Idempotency-Key required"}`, http.StatusBadRequest)
		return
	}
	if existing, ok, err := s.Store.Get(key); err == nil && ok {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		_ = json.NewEncoder(w).Encode(existing)
		return
	}
	var in struct {
		ActionID string         `json:"action_id"`
		EventID  string         `json:"event_id"`
		Command  string         `json:"command"`
		Payload  map[string]any `json:"payload"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	// Persist BEFORE executing the physical side effect (atomic insert-if-absent).
	result := Result{
		ProviderID: "gw_" + key[:min(12, len(key))],
		State:      "executed",
		Command:    in.Command,
		Evidence: map[string]any{
			"action_id": in.ActionID,
			"event_id":  in.EventID,
			"payload":   in.Payload,
			"mode":      "action-gateway",
		},
		At: s.Now(),
	}
	stored, created, err := s.Store.PutIfAbsent(key, result)
	if err != nil {
		http.Error(w, `{"error":"persist failed"}`, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Action-ID", stored.ProviderID)
	if !created {
		w.Header().Set("X-Idempotent-Replay", "true")
	}
	_ = json.NewEncoder(w).Encode(stored)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
