// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package forge

import (
	"context"
	"fmt"
	"sync"
)

// MockDecisions is an in-memory Decisions implementation for tests.
type MockDecisions struct {
	mu         sync.Mutex
	ByID       map[string]Record
	ByKey      map[string]string // clientRequestId → id
	Creates    []CreateRequest
	FailCreate error
	FailGet    error
	NextID     int
}

func NewMock() *MockDecisions {
	return &MockDecisions{ByID: map[string]Record{}, ByKey: map[string]string{}, NextID: 1}
}

func (m *MockDecisions) Create(_ context.Context, req CreateRequest) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Creates = append(m.Creates, req)
	if m.FailCreate != nil {
		return Record{}, m.FailCreate
	}
	if req.ClientRequestID != "" {
		if id, ok := m.ByKey[req.ClientRequestID]; ok {
			return m.ByID[id], nil
		}
	}
	id := fmt.Sprintf("dr_%d", m.NextID)
	m.NextID++
	rec := Record{
		ID:                 id,
		Phase:              "Open",
		Summary:            req.Summary,
		RecommendationText: req.RecommendationText,
		ActionType:         req.ActionType,
		ClientRequestID:    req.ClientRequestID,
	}
	m.ByID[id] = rec
	if req.ClientRequestID != "" {
		m.ByKey[req.ClientRequestID] = id
	}
	return rec, nil
}

func (m *MockDecisions) Get(_ context.Context, id string) (Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.FailGet != nil {
		return Record{}, m.FailGet
	}
	rec, ok := m.ByID[id]
	if !ok {
		return Record{}, fmt.Errorf("forge decisions: not found")
	}
	return rec, nil
}

// Freeze sets phase Frozen and decision (Approved/Rejected/Noted).
func (m *MockDecisions) Freeze(id, decision string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rec := m.ByID[id]
	rec.Phase = "Frozen"
	rec.Decision = decision
	m.ByID[id] = rec
}
