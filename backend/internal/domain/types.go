// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package domain

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

const (
	StateAccepted         = "accepted"
	StateNotifying        = "notifying"
	StateAwaitingAck      = "awaiting_ack"
	StateAcknowledged     = "acknowledged"
	StateAwaitingDecision = "awaiting_decision" // Forge Decision Record open; human must freeze/attest
	StateActionPending    = "action_pending"
	StateActionExecuted   = "action_executed"
	StateVerifying        = "verifying"
	StateVerified         = "verified"
	StateEscalated        = "escalated"
	StateFailed           = "failed"

	// DecisionBackendNative is Relay's built-in approve→act path (default).
	DecisionBackendNative = "native"
	// DecisionBackendForge delegates approval to Forge Decision Records (human freeze/attest).
	DecisionBackendForge = "forge"

	TagForgeDecisionRecordID = "forge_decision_record_id"
	TagForgeDecisionPhase    = "forge_decision_phase"
)

func NewID(prefix string) string {
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		return prefix + "_fallback"
	}
	return prefix + "_" + hex.EncodeToString(b)
}

// BackoffDuration returns exponential backoff for job/outbox retries: 2s, 4s, 8s… capped at 60s.
// Enterprise schedules retries via jobs.run_at (equivalent to Downloads’ next_attempt_at on events).
func BackoffDuration(retryCount int) time.Duration {
	if retryCount < 0 {
		retryCount = 0
	}
	if retryCount > 5 {
		retryCount = 5
	}
	d := time.Duration(1<<uint(retryCount)) * 2 * time.Second
	if d > 60*time.Second {
		d = 60 * time.Second
	}
	return d
}

type Event struct {
	ID                    string            `json:"id"`
	TenantID              string            `json:"tenant_id"`
	Type                  string            `json:"type"`
	Source                string            `json:"source"`
	Severity              string            `json:"severity"`
	State                 string            `json:"state"`
	CorrelationID         string            `json:"correlation_id,omitempty"`
	IdempotencyKey        string            `json:"idempotency_key"`
	Data                  map[string]any    `json:"data"`
	OccurredAt            time.Time         `json:"occurred_at"`
	AcceptedAt            time.Time         `json:"accepted_at"`
	UpdatedAt             time.Time         `json:"updated_at"`
	PolicyID              string            `json:"policy_id,omitempty"`
	Tags                  map[string]string `json:"tags,omitempty"`
	ForgeDecisionRecordID string            `json:"forge_decision_record_id,omitempty"`
}

// NormalizeDecisionBackend returns native when unset/unknown empty; forge when requested.
func NormalizeDecisionBackend(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case DecisionBackendForge:
		return DecisionBackendForge
	default:
		return DecisionBackendNative
	}
}

// ForgeDecisionID returns the Decision Record id from the first-class field or tags.
func (e Event) ForgeDecisionID() string {
	if e.ForgeDecisionRecordID != "" {
		return e.ForgeDecisionRecordID
	}
	if e.Tags != nil {
		return e.Tags[TagForgeDecisionRecordID]
	}
	return ""
}

type NotificationAttempt struct {
	ID             string            `json:"id"`
	TenantID       string            `json:"tenant_id"`
	EventID        string            `json:"event_id"`
	Channel        string            `json:"channel"`
	Recipient      string            `json:"recipient"`
	Template       string            `json:"template"`
	Variables      map[string]string `json:"variables,omitempty"`
	IdempotencyKey string            `json:"idempotency_key"`
	Attempt        int               `json:"attempt"`
	State          string            `json:"state"`
	Provider       string            `json:"provider"`
	ProviderID     string            `json:"provider_id,omitempty"`
	Error          string            `json:"error,omitempty"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
}

type Ack struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	EventID   string    `json:"event_id"`
	Actor     string    `json:"actor"`
	Decision  string    `json:"decision"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type ActionIntent struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	EventID        string         `json:"event_id"`
	Target         string         `json:"target"`
	Command        string         `json:"command"`
	IdempotencyKey string         `json:"idempotency_key"`
	Payload        map[string]any `json:"payload"`
	State          string         `json:"state"`
	ProviderID     string         `json:"provider_id,omitempty"`
	Error          string         `json:"error,omitempty"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type Verification struct {
	ID         string         `json:"id"`
	TenantID   string         `json:"tenant_id"`
	EventID    string         `json:"event_id"`
	ActionID   string         `json:"action_id"`
	Verifier   string         `json:"verifier"`
	State      string         `json:"state"`
	Evidence   map[string]any `json:"evidence,omitempty"`
	ObservedAt time.Time      `json:"observed_at"`
}

type AuditEntry struct {
	Seq      int64          `json:"seq"`
	TenantID string         `json:"tenant_id"`
	EventID  string         `json:"event_id"`
	At       time.Time      `json:"at"`
	Kind     string         `json:"kind"`
	State    string         `json:"state"`
	Actor    string         `json:"actor,omitempty"`
	Message  string         `json:"message,omitempty"`
	Details  map[string]any `json:"details,omitempty"`
}

type Job struct {
	ID         string         `json:"id"`
	TenantID   string         `json:"tenant_id"`
	EventID    string         `json:"event_id"`
	Kind       string         `json:"kind"`
	RunAt      time.Time      `json:"run_at"`
	Attempts   int            `json:"attempts"`
	Max        int            `json:"max_attempts"`
	Status     string         `json:"status"`
	LeaseUntil time.Time      `json:"lease_until,omitempty"`
	Payload    map[string]any `json:"payload,omitempty"`
	LastError  string         `json:"last_error,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type EscalationStep struct {
	AfterSeconds int    `json:"after_seconds"`
	Channel      string `json:"channel"`
	Template     string `json:"template"`
}

type Policy struct {
	ID                     string            `json:"id"`
	TenantID               string            `json:"tenant_id"`
	Name                   string            `json:"name"`
	Description            string            `json:"description,omitempty"`
	EventTypes             []string          `json:"event_types"`
	Severities             []string          `json:"severities"`
	InitialChannels        []string          `json:"initial_channels"`
	AckRequired            bool              `json:"ack_required"`
	AckTimeoutSeconds      int               `json:"ack_timeout_seconds"`
	Escalations            []EscalationStep  `json:"escalations"`
	RequireApproval        bool              `json:"require_approval"`
	// DecisionBackend is "native" (default) or "forge". Forge creates a Decision Record
	// for human research/freeze; native approves and acts inside Relay.
	DecisionBackend        string            `json:"decision_backend,omitempty"`
	VerifyAction           bool              `json:"verify_action"`
	VerificationTTLSeconds int               `json:"verification_ttl_seconds"`
	MaxAttempts            int               `json:"max_attempts"`
	Enabled                bool              `json:"enabled"`
	Labels                 map[string]string `json:"labels,omitempty"`
	CreatedAt              time.Time         `json:"created_at"`
	UpdatedAt              time.Time         `json:"updated_at"`
}

// Scenario is an admin-editable "quick simulate" event template, used by
// POST /v1/simulate/{scenario} and shown as a runnable card in the console's
// Simulator screen. Distinct from Policy: a Scenario is a sample event to
// fire; a Policy is the reliability contract that governs how any event of
// a given type/severity is handled once accepted.
type Scenario struct {
	ID          string         `json:"id"`
	TenantID    string         `json:"tenant_id"`
	Label       string         `json:"label"`
	Description string         `json:"description,omitempty"`
	Tag         string         `json:"tag,omitempty"`
	Type        string         `json:"type"`
	Severity    string         `json:"severity"`
	Source      string         `json:"source,omitempty"`
	SampleData  map[string]any `json:"sample_data,omitempty"`
	PolicyID    string         `json:"policy_id,omitempty"`
	Enabled     bool           `json:"enabled"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type ProviderHealth struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	State       string    `json:"state"`
	SuccessRate float64   `json:"success_rate"`
	Pending     int       `json:"pending"`
	LastError   string    `json:"last_error,omitempty"`
	CheckedAt   time.Time `json:"checked_at"`
}

type Dashboard struct {
	AcceptedEvents      int              `json:"accepted_events"`
	ActiveEvents        int              `json:"active_events"`
	AwaitingAck         int              `json:"awaiting_ack"`
	Escalated           int              `json:"escalated"`
	VerifiedActions     int              `json:"verified_actions"`
	DuplicateSuppressed int              `json:"duplicate_suppressed"`
	DLQ                 int              `json:"dlq"`
	NotificationSuccess float64          `json:"notification_success"`
	AckRate             float64          `json:"ack_rate"`
	Providers           []ProviderHealth `json:"providers"`
	RecentEvents        []Event          `json:"recent_events"`
}

// OutboxMessage is the transactional outbox row published after durable event accept.
type OutboxMessage struct {
	TenantID     string            `json:"tenant_id"`
	ID           string            `json:"id"`
	EventID      string            `json:"event_id"`
	Topic        string            `json:"topic"`
	Payload      []byte            `json:"payload"`
	Attributes   map[string]string `json:"attributes,omitempty"`
	Status       string            `json:"status"`
	Attempts     int               `json:"attempts"`
	NextAttemptAt *time.Time       `json:"next_attempt_at,omitempty"`
	LastError    string            `json:"last_error,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	PublishedAt  *time.Time        `json:"published_at,omitempty"`
}
