// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package store

import (
	"context"
	"errors"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"time"
)

var ErrDuplicate = errors.New("duplicate idempotency key")
var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")

// EventFilter narrows ListEventsFiltered. Zero values mean "no constraint".
// From is inclusive and To exclusive, both compared with the event's accepted_at.
type EventFilter struct {
	From, To time.Time
	Type     string
	Severity string
	State    string
}

// On-call document kinds.
const (
	OnCallContact  = "contact"
	OnCallTeam     = "team"
	OnCallSchedule = "schedule"
	OnCallOverride = "override"
	OnCallSilence  = "silence"
	OnCallInhibit  = "inhibit"
)

type Store interface {
	Health(ctx context.Context) error
	CreateEvent(ctx context.Context, e domain.Event, initial domain.Job, audit domain.AuditEntry) (bool, domain.Event, error)
	GetEvent(ctx context.Context, tenant, id string) (domain.Event, error)
	ListEvents(ctx context.Context, tenant string, limit int) ([]domain.Event, error)
	// ListEventsFiltered returns events matching f, newest first, at most limit (limit > 0).
	ListEventsFiltered(ctx context.Context, tenant string, f EventFilter, limit int) ([]domain.Event, error)
	// DeleteFinishedEventsBefore deletes up to limit events (across all tenants) whose state
	// is one of states and whose updated_at is before cutoff, together with every row that
	// references them (jobs, outbox, audits, acks, notifications, actions, verifications and
	// their idempotency indexes). In-flight events are never matched. Returns the number deleted.
	DeleteFinishedEventsBefore(ctx context.Context, cutoff time.Time, states []string, limit int) (int, error)
	UpdateEventState(ctx context.Context, tenant, id, state string, at time.Time) error
	// MergeEventTags merges tags into the event (and syncs forge_decision_record_id when present).
	MergeEventTags(ctx context.Context, tenant, id string, tags map[string]string, at time.Time) error

	AppendAudit(ctx context.Context, a domain.AuditEntry) error
	Timeline(ctx context.Context, tenant, eventID string) ([]domain.AuditEntry, error)

	CreateAck(ctx context.Context, a domain.Ack) (bool, error)
	HasAck(ctx context.Context, tenant, eventID string) (bool, domain.Ack, error)

	// AddApproval records that actor approved the event's action. created is false when actor
	// had already approved (it never counts twice). ListApprovals returns them oldest first.
	AddApproval(ctx context.Context, a domain.Approval) (created bool, err error)
	ListApprovals(ctx context.Context, tenant, eventID string) ([]domain.Approval, error)

	CreateNotification(ctx context.Context, n domain.NotificationAttempt) (bool, error)
	UpdateNotification(ctx context.Context, tenant, id, state, providerID, errMsg string, at time.Time) error
	ListNotifications(ctx context.Context, tenant, eventID string) ([]domain.NotificationAttempt, error)

	CreateAction(ctx context.Context, a domain.ActionIntent) (bool, domain.ActionIntent, error)
	UpdateAction(ctx context.Context, a domain.ActionIntent) error
	GetAction(ctx context.Context, tenant, id string) (domain.ActionIntent, error)
	ListActions(ctx context.Context, tenant string, limit int) ([]domain.ActionIntent, error)

	CreateVerification(ctx context.Context, v domain.Verification) error
	ListVerifications(ctx context.Context, tenant, eventID string) ([]domain.Verification, error)

	PutPolicy(ctx context.Context, p domain.Policy) error
	ListPolicies(ctx context.Context, tenant string) ([]domain.Policy, error)
	MatchPolicy(ctx context.Context, tenant, eventType, severity string) (domain.Policy, error)
	DeletePolicy(ctx context.Context, tenant, id string) error

	// Tenant is the tenant registry (see domain.Tenant). PurgeTenantData wipes
	// every data row for tenant (events, jobs, policies, categories,
	// scenarios, settings, etc.) but leaves the registry row itself intact;
	// DeleteTenant does the same purge and then removes the registry row.
	PutTenant(ctx context.Context, t domain.Tenant) error
	ListTenants(ctx context.Context) ([]domain.Tenant, error)
	GetTenant(ctx context.Context, id string) (domain.Tenant, error)
	DeleteTenant(ctx context.Context, id string) error
	PurgeTenantData(ctx context.Context, tenant string) error
	// DeleteEventsByType deletes every event of the given types for tenant
	// (plus jobs/outbox/audits/acks/notifications/actions/verifications that
	// reference them), for a category-scoped purge — everything else for
	// tenant is untouched. Returns the number of events deleted.
	DeleteEventsByType(ctx context.Context, tenant string, types []string) (int, error)

	// AdminAuditEntry records platform/admin actions (tenant CRUD, category
	// apply/purge, Settings changes) — see domain.AdminAuditEntry. Callers
	// treat AppendAdminAudit as best-effort (log on failure, don't fail the
	// request). ListAdminAudit with tenant=="" lists across all tenants.
	AppendAdminAudit(ctx context.Context, a domain.AdminAuditEntry) error
	ListAdminAudit(ctx context.Context, tenant string, limit int) ([]domain.AdminAuditEntry, error)

	// RevokeToken blocklists one JWT (by its jti claim) until expiresAt —
	// its own Exp, so the blocklist entry can be dropped once the token
	// would have expired naturally anyway. IsTokenRevoked reports whether
	// jti is currently blocklisted (false once expiresAt has passed).
	RevokeToken(ctx context.Context, jti string, expiresAt time.Time) error
	IsTokenRevoked(ctx context.Context, jti string) (bool, error)

	// API keys (service accounts). GetAPIKey looks a key up by its public id
	// across tenants (authentication does not know the tenant yet). Revoke
	// marks the key revoked (idempotent) and returns ErrNotFound for a key that
	// does not belong to tenant. TouchAPIKey records last use, best effort.
	CreateAPIKey(ctx context.Context, k domain.APIKey) error
	GetAPIKey(ctx context.Context, id string) (domain.APIKey, error)
	ListAPIKeys(ctx context.Context, tenant string) ([]domain.APIKey, error)
	RevokeAPIKey(ctx context.Context, tenant, id string, at time.Time) error
	TouchAPIKey(ctx context.Context, id string, at time.Time) error

	// Outbound webhooks. PutWebhook upserts. Deliveries are a log keyed by their webhook-id;
	// PutWebhookDelivery upserts so each attempt updates the same row.
	PutWebhook(ctx context.Context, w domain.Webhook) error
	GetWebhook(ctx context.Context, tenant, id string) (domain.Webhook, error)
	ListWebhooks(ctx context.Context, tenant string) ([]domain.Webhook, error)
	DeleteWebhook(ctx context.Context, tenant, id string) error
	PutWebhookDelivery(ctx context.Context, d domain.WebhookDelivery) error
	ListWebhookDeliveries(ctx context.Context, tenant, webhookID string, limit int) ([]domain.WebhookDelivery, error)

	// On-call documents: contacts, teams, schedules and overrides, stored as JSON keyed by
	// (tenant, kind, id). kind is one of OnCallContact, OnCallTeam, OnCallSchedule, OnCallOverride.
	// Get and Delete return ErrNotFound for a missing document; Put replaces.
	PutOnCallDoc(ctx context.Context, kind, tenant, id string, doc []byte) error
	GetOnCallDoc(ctx context.Context, kind, tenant, id string) ([]byte, error)
	ListOnCallDocs(ctx context.Context, kind, tenant string) ([][]byte, error)
	DeleteOnCallDoc(ctx context.Context, kind, tenant, id string) error

	// Category is a reusable onboarding template (see domain.Category).
	PutCategory(ctx context.Context, c domain.Category) error
	ListCategories(ctx context.Context, tenant string) ([]domain.Category, error)
	GetCategory(ctx context.Context, tenant, id string) (domain.Category, error)
	DeleteCategory(ctx context.Context, tenant, id string) error

	// Scenario is an admin-editable "quick simulate" event template (POST /v1/simulate/{scenario}).
	PutScenario(ctx context.Context, s domain.Scenario) error
	ListScenarios(ctx context.Context, tenant string) ([]domain.Scenario, error)
	GetScenario(ctx context.Context, tenant, id string) (domain.Scenario, error)
	DeleteScenario(ctx context.Context, tenant, id string) error

	// Tenant runtime settings (admin UX). Missing row → ErrNotFound.
	GetTenantSettings(ctx context.Context, tenant string) (domain.TenantSettings, error)
	PutTenantSettings(ctx context.Context, s domain.TenantSettings) error

	ScheduleJob(ctx context.Context, j domain.Job) error
	// ClaimDueJobs leases due jobs. If kinds is non-empty, only those job kinds are claimed.
	ClaimDueJobs(ctx context.Context, now time.Time, kinds []string, limit int, lease time.Duration) ([]domain.Job, error)
	CompleteJob(ctx context.Context, tenant, id string) error
	RetryJob(ctx context.Context, tenant, id string, runAt time.Time, errMsg string) error
	DeadLetterJob(ctx context.Context, tenant, id, errMsg string) error
	ListDeadLetterJobs(ctx context.Context, tenant string, limit int) ([]domain.Job, error)
	ReplayDeadLetterJob(ctx context.Context, tenant, id string, runAt time.Time) error
	ResolveDeadLetterJob(ctx context.Context, tenant, id string) error
	// CountPendingJobs returns counts of pending/retry/leased jobs by kind (tenant-scoped when tenant != "").
	CountPendingJobs(ctx context.Context, tenant string) (map[string]int, error)

	Dashboard(ctx context.Context, tenant string) (domain.Dashboard, error)
	IncrementDuplicate(ctx context.Context, tenant string) error

	// Transactional outbox + consumer inbox (reliability Gate 1).
	EnqueueOutbox(ctx context.Context, o domain.OutboxMessage) error
	ClaimOutbox(ctx context.Context, now time.Time, limit int) ([]domain.OutboxMessage, error)
	MarkOutboxPublished(ctx context.Context, tenant, id string, at time.Time) error
	RetryOutbox(ctx context.Context, tenant, id string, attempts int, runAt time.Time, errMsg string) error
	CountPendingOutbox(ctx context.Context, tenant string) (int, error)
	ClaimInbox(ctx context.Context, tenant, consumer, messageKey, eventID string, at time.Time) (bool, error)
}
