// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package state

import (
	"encoding/json"
	"time"
)

type Event struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Source    string                 `json:"source"`
	Type      string                 `json:"type"`
	Severity  string                 `json:"severity"`
	Subject   string                 `json:"subject"`
	Message   string                 `json:"message"`
	Labels    map[string]string      `json:"labels,omitempty"`
	Metrics   map[string]float64     `json:"metrics,omitempty"`
	Payload   map[string]interface{} `json:"payload,omitempty"`
}

type AuditEntry struct {
	At      time.Time              `json:"at"`
	Actor   string                 `json:"actor"`
	Action  string                 `json:"action"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type Incident struct {
	ID                 string            `json:"id"`
	Key                string            `json:"key"`
	Title              string            `json:"title"`
	Severity           string            `json:"severity"`
	Status             string            `json:"status"`
	FirstSeen          time.Time         `json:"first_seen"`
	LastSeen           time.Time         `json:"last_seen"`
	EventIDs           []string          `json:"event_ids"`
	Labels             map[string]string `json:"labels,omitempty"`
	Summary            string            `json:"summary,omitempty"`
	RecommendedActions []string          `json:"recommended_actions,omitempty"`
	Owner              string            `json:"owner,omitempty"`
	Audit              []AuditEntry      `json:"audit,omitempty"`
}

type Approval struct {
	ID        string          `json:"id"`
	Tool      string          `json:"tool"`
	Args      json.RawMessage `json:"args"`
	Risk      string          `json:"risk"`
	Reason    string          `json:"reason"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type MemoryEntry struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}
