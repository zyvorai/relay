// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type snapshot struct {
	Events    map[string]Event       `json:"events"`
	Incidents map[string]Incident    `json:"incidents"`
	Approvals map[string]Approval    `json:"approvals"`
	Memory    map[string]MemoryEntry `json:"memory"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data snapshot
}

func New(path string) (*Store, error) {
	s := &Store{path: path, data: snapshot{Events: map[string]Event{}, Incidents: map[string]Incident{}, Approvals: map[string]Approval{}, Memory: map[string]MemoryEntry{}}}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if len(b) == 0 {
		return s, nil
	}
	if err := json.Unmarshal(b, &s.data); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	if s.data.Events == nil {
		s.data.Events = map[string]Event{}
	}
	if s.data.Incidents == nil {
		s.data.Incidents = map[string]Incident{}
	}
	if s.data.Approvals == nil {
		s.data.Approvals = map[string]Approval{}
	}
	if s.data.Memory == nil {
		s.data.Memory = map[string]MemoryEntry{}
	}
	return s, nil
}

func (s *Store) persistLocked() error {
	if s.path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) PutEvent(e Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Events[e.ID] = e
	return s.persistLocked()
}
func (s *Store) GetEvent(id string) (Event, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.data.Events[id]
	return e, ok
}
func (s *Store) Events() []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Event, 0, len(s.data.Events))
	for _, e := range s.data.Events {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Timestamp.After(out[j].Timestamp) })
	return out
}

func (s *Store) PutIncident(i Incident) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Incidents[i.ID] = i
	return s.persistLocked()
}
func (s *Store) GetIncident(id string) (Incident, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i, ok := s.data.Incidents[id]
	return i, ok
}
func (s *Store) FindOpenIncidentByKey(key string) (Incident, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, i := range s.data.Incidents {
		if i.Key == key && i.Status != "resolved" && i.Status != "closed" {
			return i, true
		}
	}
	return Incident{}, false
}
func (s *Store) Incidents() []Incident {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Incident, 0, len(s.data.Incidents))
	for _, i := range s.data.Incidents {
		out = append(out, i)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	return out
}

func (s *Store) PutApproval(a Approval) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Approvals[a.ID] = a
	return s.persistLocked()
}
func (s *Store) GetApproval(id string) (Approval, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.data.Approvals[id]
	return a, ok
}
func (s *Store) Approvals() []Approval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Approval, 0, len(s.data.Approvals))
	for _, a := range s.data.Approvals {
		out = append(out, a)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out
}
// Allowed approval transitions (CAS). Terminal states cannot move backwards.
//
//	pending  → approved | rejected
//	approved → executing | rejected
//	executing → executed | failed
var approvalTransitions = map[string]map[string]bool{
	"pending":   {"approved": true, "rejected": true},
	"approved":  {"executing": true, "rejected": true},
	"executing": {"executed": true, "failed": true},
}

// SetApprovalStatus applies a strict state-machine transition.
// Prefer TransitionApproval when the caller knows the expected prior status.
func (s *Store) SetApprovalStatus(id, status string) (Approval, error) {
	return s.TransitionApproval(id, "", status)
}

// TransitionApproval compare-and-swaps approval status.
// If from is non-empty, the current status must equal from.
func (s *Store) TransitionApproval(id, from, to string) (Approval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.data.Approvals[id]
	if !ok {
		return Approval{}, fmt.Errorf("approval %s not found", id)
	}
	if from != "" && a.Status != from {
		return Approval{}, fmt.Errorf("approval %s expected status %q, got %q", id, from, a.Status)
	}
	allowed := approvalTransitions[a.Status]
	if allowed == nil || !allowed[to] {
		return Approval{}, fmt.Errorf("invalid approval transition %s → %s", a.Status, to)
	}
	a.Status = to
	a.UpdatedAt = time.Now().UTC()
	s.data.Approvals[id] = a
	return a, s.persistLocked()
}

func (s *Store) MemoryGet(key string) (MemoryEntry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.data.Memory[key]
	return v, ok
}
func (s *Store) MemoryPut(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Memory[key] = MemoryEntry{Key: key, Value: value, UpdatedAt: time.Now().UTC()}
	return s.persistLocked()
}
func (s *Store) MemoryAll() []MemoryEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]MemoryEntry, 0, len(s.data.Memory))
	for _, v := range s.data.Memory {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
