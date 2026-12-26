// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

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
	// StateSuppressed: accepted and recorded, but nobody was paged because a silence, a repeat of
	// an earlier event, or a related open event covered it. Not terminal: an operator can still
	// replay the notification or act on it.
	StateSuppressed = "suppressed"
	// StateCompensating: verification failed and the policy's rollback action is in flight.
	StateCompensating = "compensating"
	// StateCompensated: the rollback action ran. Terminal; the forward action did not stick.
	StateCompensated = "compensated"

	// ActionKindCompensation marks the rollback ActionIntent created after a failed verification.
	ActionKindCompensation = "compensation"

	// DecisionBackendNative is Relay's built-in approve→act path (default).
	DecisionBackendNative = "native"
	// DecisionBackendForge delegates approval to Forge Decision Records (human freeze/attest).
	DecisionBackendForge = "forge"

	TagForgeDecisionRecordID = "forge_decision_record_id"
	TagForgeDecisionPhase    = "forge_decision_phase"
	// TagOrigin is "agent" on an event proposed by an agent-role caller; TagProposedBy names it.
	// TagGroupKey is the server-computed group an event belongs to under its policy's group_by;
	// TagSuppressedBy says why it did not page ("silence:<id>", "group:<leader id>", "inhibit:<rule>:<event>").
	TagGroupKey     = "group_key"
	TagSuppressedBy = "suppressed_by"
	TagOrigin     = "origin"
	TagProposedBy = "proposed_by"
	OriginAgent   = "agent"
)

// IsTerminalState reports whether an event in state can no longer change course.
func IsTerminalState(state string) bool {
	return state == StateVerified || state == StateFailed || state == StateCompensated
}

// CanTransition reports whether an event may move from cur to next. A terminal event
// may not return to an in-flight state (worker races after reject/verify/rollback);
// moves between terminal states are allowed, as before.
func CanTransition(cur, next string) bool {
	return !IsTerminalState(cur) || IsTerminalState(next)
}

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
	// Kind is empty for a forward action and ActionKindCompensation for a rollback.
	Kind string `json:"kind,omitempty"`
	// CompensatesActionID is the forward action a compensation rolls back.
	CompensatesActionID string    `json:"compensates_action_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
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

// AdminAuditEntry records a platform/admin action that isn't tied to one
// event — tenant CRUD, category apply/purge, Settings changes. Unlike
// AuditEntry (per-event, keyed by event_id), this is keyed by Seq alone and
// filtered by TenantID (the tenant acted upon/within).
type AdminAuditEntry struct {
	Seq      int64          `json:"seq"`
	TenantID string         `json:"tenant_id"`
	Actor    string         `json:"actor"`
	Action   string         `json:"action"`
	Target   string         `json:"target,omitempty"`
	At       time.Time      `json:"at"`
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
	// Targets, when set, are who this step notifies (contacts, teams, or whoever is on call on a
	// schedule when the step runs). Without targets the step goes to the event's own recipient.
	Targets []Target `json:"targets,omitempty"`
}

type Policy struct {
	ID                string           `json:"id"`
	TenantID          string           `json:"tenant_id"`
	Name              string           `json:"name"`
	Description       string           `json:"description,omitempty"`
	EventTypes        []string         `json:"event_types"`
	Severities        []string         `json:"severities"`
	InitialChannels   []string         `json:"initial_channels"`
	// InitialTargets, when set, are who the first notification goes to; see EscalationStep.Targets.
	InitialTargets    []Target         `json:"initial_targets,omitempty"`
	// GroupBy folds repeats: events of this policy with the same values for these keys (type,
	// severity, source, tag.<n>, data.<n>) within GroupWindowSeconds of the first one are accepted
	// but not paged again. Empty means no grouping.
	GroupBy            []string `json:"group_by,omitempty"`
	GroupWindowSeconds int      `json:"group_window_seconds,omitempty"`
	AckRequired       bool             `json:"ack_required"`
	AckTimeoutSeconds int              `json:"ack_timeout_seconds"`
	Escalations       []EscalationStep `json:"escalations"`
	RequireApproval   bool             `json:"require_approval"`
	// Approval is the policy's approval tier: "" (legacy: RequireApproval decides), "none",
	// "single" (one operator approves), "dual" (two different operators must approve before the
	// action runs) or "auto" (no human approval; Relay runs the action after notifying, and is
	// refused for critical events). See service.approvalMode.
	Approval string `json:"approval,omitempty"`
	// DecisionBackend is "native" (default) or "forge". Forge creates a Decision Record
	// for human research/freeze; native approves and acts inside Relay.
	DecisionBackend        string `json:"decision_backend,omitempty"`
	VerifyAction           bool   `json:"verify_action"`
	VerificationTTLSeconds int    `json:"verification_ttl_seconds"`
	// VerifyDeadlineSeconds, when > 0, is how long after an action executes its outcome may
	// stay unverified. Past it, the verification counts as failed (rollback if configured,
	// else the event fails). 0 means no deadline.
	VerifyDeadlineSeconds int               `json:"verify_deadline_seconds,omitempty"`
	MaxAttempts           int               `json:"max_attempts"`
	Enabled               bool              `json:"enabled"`
	Labels                map[string]string `json:"labels,omitempty"`
	// PayloadSchema, when set, is a JSON-schema subset (see internal/jsonschema) that the
	// event's data must satisfy; non-conforming events are rejected before they are accepted.
	PayloadSchema map[string]any `json:"payload_schema,omitempty"`
	// Compensation, when set, is the rollback Relay runs automatically if an executed action
	// fails verification (manual "failed" verification, or automatic verification that
	// exhausts its attempts). It is sent through the same Action Gateway with the
	// Idempotency-Key "comp/<action id>".
	Compensation *Compensation `json:"compensation,omitempty"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// Approval records one person approving an event's action. There is at most one per
// (event, actor): approving twice does not count twice.
type Approval struct {
	TenantID  string    `json:"tenant_id"`
	EventID   string    `json:"event_id"`
	Actor     string    `json:"actor"`
	Note      string    `json:"note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// Compensation describes a rollback action. Target defaults to the target of the action
// being rolled back.
type Compensation struct {
	Command string         `json:"command"`
	Target  string         `json:"target,omitempty"`
	Payload map[string]any `json:"payload,omitempty"`
}

// Tenant is a lightweight registry row — metadata only, not a duplicate of
// TenantSettings (which holds the actual config). Status "purged" blocks
// login and is rejected by auth middleware even for a still-valid JWT.
type Tenant struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Status      string    `json:"status"` // "active" | "purged"
	Builtin     bool      `json:"builtin"`
	TemplateID  string    `json:"template_id,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Category is a reusable onboarding template: applying it upserts a Policy
// (from PolicyTemplate), wires an action target, and — when RelayEdgeFamily
// is set and the tenant has a RelayEdgeBaseURL configured — best-effort
// seeds/enables that family on relay-edge. Builtin categories (the shipped
// generic templates) cannot be edited or deleted; only their resulting
// Policy can be customized after Apply.
type Category struct {
	ID                         string    `json:"id"`
	TenantID                   string    `json:"tenant_id"`
	Name                       string    `json:"name"`
	Description                string    `json:"description,omitempty"`
	Icon                       string    `json:"icon,omitempty"`
	Tone                       string    `json:"tone,omitempty"` // "info" | "warn" | "critical" | "neutral"
	PolicyTemplate             Policy    `json:"policy_template"`
	ActionTargetKey            string    `json:"action_target_key,omitempty"`
	ActionTargetURLPlaceholder string    `json:"action_target_url_placeholder,omitempty"`
	RelayEdgeFamily            string    `json:"relay_edge_family,omitempty"` // "firewater" | "fleet" | "remote-edge" | ""
	Builtin                    bool      `json:"builtin"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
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

// TenantSettings is the admin UX configuration document (all operator-facing knobs).
// Secrets are write-only on GET. Some fields require process restart (see SettingsResponse.RestartRequired).
type TenantSettings struct {
	TenantID string `json:"tenant_id"`

	// Identity / process
	Demo          bool   `json:"demo"`
	DemoUser      string `json:"demo_user,omitempty"`
	DemoPassword  string `json:"demo_password,omitempty"` // write-only
	JWTSecret     string `json:"jwt_secret,omitempty"`    // write-only; restart recommended
	PublicBaseURL string `json:"public_base_url,omitempty"`
	Storage       string `json:"storage,omitempty"`      // memory|postgres; restart
	DatabaseURL   string `json:"database_url,omitempty"` // write-only; restart
	TLSCert       string `json:"tls_cert,omitempty"`     // path; restart
	TLSKey        string `json:"tls_key,omitempty"`      // path; restart
	Addr          string `json:"addr,omitempty"`         // listen; restart

	OIDCIssuer         string `json:"oidc_issuer,omitempty"`
	OIDCClientID       string `json:"oidc_client_id,omitempty"`
	OIDCClientSecret   string `json:"oidc_client_secret,omitempty"` // write-only
	OIDCRedirectURI    string `json:"oidc_redirect_uri,omitempty"`
	OIDCScopes         string `json:"oidc_scopes,omitempty"`
	OIDCRoleClaim      string `json:"oidc_role_claim,omitempty"`
	OIDCAdminGroups    string `json:"oidc_admin_groups,omitempty"`
	OIDCOperatorGroups string `json:"oidc_operator_groups,omitempty"`

	NotifyWorkers   int    `json:"notify_workers,omitempty"`   // restart
	EscalateWorkers int    `json:"escalate_workers,omitempty"` // restart
	ActionWorkers   int    `json:"action_workers,omitempty"`   // restart
	OutboxWorkers   int    `json:"outbox_workers,omitempty"`   // restart
	JobBatchSize    int    `json:"job_batch_size,omitempty"`   // restart
	WorkerInterval  string `json:"worker_interval,omitempty"`  // e.g. 750ms; restart

	GCPProjectID string `json:"gcp_project_id,omitempty"`
	PubSubTopic  string `json:"pubsub_topic,omitempty"`

	ActionTargets      map[string]string `json:"action_targets,omitempty"`
	RelayEdgeBaseURL   string            `json:"relay_edge_base_url,omitempty"`
	VerifyProbeURL     string            `json:"verify_probe_url,omitempty"`
	SMTPAddr           string            `json:"smtp_addr,omitempty"`
	SMTPFrom           string            `json:"smtp_from,omitempty"`
	SMTPUser           string            `json:"smtp_user,omitempty"`
	SMTPPassword       string            `json:"smtp_password,omitempty"` // write-only
	SMSWebhookURL      string            `json:"sms_webhook_url,omitempty"`
	WhatsAppWebhookURL string            `json:"whatsapp_webhook_url,omitempty"`
	SlackWebhookURL    string            `json:"slack_webhook_url,omitempty"`
	TeamsWebhookURL    string            `json:"teams_webhook_url,omitempty"`
	NtfyURL            string            `json:"ntfy_url,omitempty"`
	FirebaseProjectID  string            `json:"firebase_project_id,omitempty"`
	ForgeBaseURL       string            `json:"forge_base_url,omitempty"`
	ForgeAPIKey        string            `json:"forge_api_key,omitempty"` // write-only

	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by,omitempty"`
}

// SettingsResponse is GET/PUT /v1/settings.
type SettingsResponse struct {
	Editable        TenantSettings  `json:"editable"`
	Secrets         map[string]bool `json:"secrets_set"`
	RestartRequired []string        `json:"restart_required,omitempty"`
	HotApplied      []string        `json:"hot_applied,omitempty"`
	Bootstrap       map[string]any  `json:"bootstrap"` // process status snapshot
	Source          string          `json:"source"`    // "store" | "env"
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
	TenantID      string            `json:"tenant_id"`
	ID            string            `json:"id"`
	EventID       string            `json:"event_id"`
	Topic         string            `json:"topic"`
	Payload       []byte            `json:"payload"`
	Attributes    map[string]string `json:"attributes,omitempty"`
	Status        string            `json:"status"`
	Attempts      int               `json:"attempts"`
	NextAttemptAt *time.Time        `json:"next_attempt_at,omitempty"`
	LastError     string            `json:"last_error,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	PublishedAt   *time.Time        `json:"published_at,omitempty"`
}

// APIKey is a long-lived machine credential (service account) scoped to one
// tenant and one role. The secret is shown exactly once at creation; only its
// SHA-256 hash is stored. Keys can be revoked and may expire.
type APIKey struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	SecretHash string     `json:"-"` // never serialized
	CreatedBy  string     `json:"created_by,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	RevokedAt  *time.Time `json:"revoked_at,omitempty"`
}

// Usable reports whether the key may authenticate at now.
func (k APIKey) Usable(now time.Time) bool {
	if k.RevokedAt != nil {
		return false
	}
	return k.ExpiresAt == nil || now.Before(*k.ExpiresAt)
}

// Webhook is an outbound subscription: Relay posts signed JSON to URL for every topic in Events.
type Webhook struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Secret    string    `json:"secret,omitempty"` // signing secret; returned only when created or rotated
	Events    []string  `json:"events"`
	Enabled   bool      `json:"enabled"`
	CreatedBy string    `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// WebhookDelivery is the log of one message to one endpoint, updated on every attempt.
type WebhookDelivery struct {
	ID         string    `json:"id"` // the webhook-id header; stable across retries
	TenantID   string    `json:"tenant_id"`
	WebhookID  string    `json:"webhook_id"`
	EventID    string    `json:"event_id,omitempty"`
	Topic      string    `json:"topic"`
	Status     string    `json:"status"` // pending, delivered, retrying, failed
	Attempts   int       `json:"attempts"`
	HTTPStatus int       `json:"http_status,omitempty"`
	Response   string    `json:"response,omitempty"`
	LastError  string    `json:"last_error,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
