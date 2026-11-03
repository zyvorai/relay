// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

//go:build postgres

package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/zyvorai/relay/backend/internal/domain"
	"github.com/zyvorai/relay/backend/internal/store"
)

func testURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://relay:relay@127.0.0.1:5432/relay?sslmode=disable"
	}
	return url
}

func openTestStore(t *testing.T) (*Store, func()) {
	t.Helper()
	ctx := context.Background()
	st, closeFn, err := Open(ctx, testURL(t))
	if err != nil {
		t.Skipf("postgres unavailable: %v", err)
	}
	if err := st.Health(ctx); err != nil {
		closeFn()
		t.Skipf("postgres not ready: %v", err)
	}
	s := st.(*Store)
	_, _ = s.pool.Exec(ctx, `TRUNCATE relay_audit, relay_acks, relay_notifications, relay_actions, relay_verifications, relay_jobs, relay_events, relay_policies, relay_counters, relay_outbox, relay_inbox, relay_categories, relay_tenants, relay_scenarios, relay_settings, relay_admin_audit, relay_revoked_tokens, relay_api_keys RESTART IDENTITY`)
	return s, closeFn
}

func TestCreateEventIdempotency(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	e := domain.Event{
		ID: "evt_test1", TenantID: "t1", Type: "crop.advisory", Source: "test", Severity: "info",
		State: domain.StateAccepted, IdempotencyKey: "idem-1", Data: map[string]any{"k": "v"},
		OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
	}
	j := domain.Job{TenantID: "t1", ID: "job_test1", EventID: e.ID, Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: "t1", EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}

	created, out, err := s.CreateEvent(ctx, e, j, a)
	if err != nil || !created {
		t.Fatalf("first create: created=%v err=%v", created, err)
	}
	dup, dupOut, err := s.CreateEvent(ctx, e, j, a)
	if err != nil {
		t.Fatal(err)
	}
	if dup {
		t.Fatal("duplicate create should return created=false")
	}
	if dupOut.ID != out.ID {
		t.Fatalf("duplicate should return same event id: %s vs %s", dupOut.ID, out.ID)
	}
}

func TestOutboxClaimAndPublish(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Now().UTC()
	e := domain.Event{
		ID: "evt_ob", TenantID: "t1", Type: "crop.advisory", Source: "test", Severity: "info",
		State: domain.StateAccepted, IdempotencyKey: "idem-ob", Data: map[string]any{},
		OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
	}
	j := domain.Job{TenantID: "t1", ID: "job_ob", EventID: e.ID, Kind: "publish_event", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: "t1", EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
	if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
		t.Fatal(err)
	}
	claimed, err := s.ClaimOutbox(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) < 1 {
		t.Fatal("expected outbox row from CreateEvent")
	}
	if err := s.MarkOutboxPublished(ctx, claimed[0].TenantID, claimed[0].ID, now); err != nil {
		t.Fatal(err)
	}
	again, err := s.ClaimOutbox(ctx, now, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range again {
		if m.ID == claimed[0].ID {
			t.Fatal("published outbox should not be reclaimable as pending")
		}
	}
}

func TestDuplicateIncrementsCounter(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Now().UTC()
	e := domain.Event{
		ID: "evt_dup", TenantID: "t1", Type: "crop.advisory", Source: "test", Severity: "info",
		State: domain.StateAccepted, IdempotencyKey: "idem-dup", Data: map[string]any{},
		OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
	}
	j := domain.Job{TenantID: "t1", ID: "job_dup", EventID: e.ID, Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: "t1", EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
	if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
		t.Fatal(err)
	}
	if created, _, err := s.CreateEvent(ctx, e, j, a); err != nil || created {
		t.Fatalf("expected duplicate created=false err=%v", err)
	}
	d, err := s.Dashboard(ctx, "t1")
	if err != nil {
		t.Fatal(err)
	}
	if d.DuplicateSuppressed < 1 {
		t.Fatalf("duplicate counter=%d", d.DuplicateSuppressed)
	}
}

func TestClaimDueJobsLeaseReclaim(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	e := domain.Event{
		ID: "evt_test2", TenantID: "t1", Type: "crop.advisory", Source: "test", Severity: "info",
		State: domain.StateAccepted, IdempotencyKey: "idem-2", Data: map[string]any{},
		OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
	}
	j := domain.Job{TenantID: "t1", ID: "job_test2", EventID: e.ID, Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: "t1", EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
	if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
		t.Fatal(err)
	}

	claimed, err := s.ClaimDueJobs(ctx, now, nil, 10, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim: got %d jobs err=%v", len(claimed), err)
	}
	// Job is leased; another claim before lease expiry should not return it.
	again, err := s.ClaimDueJobs(ctx, now.Add(30*time.Second), nil, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("expected no reclaim before lease expiry, got %d", len(again))
	}
	// After lease expires the job should be reclaimable.
	reclaimed, err := s.ClaimDueJobs(ctx, now.Add(2*time.Minute), nil, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(reclaimed) != 1 || reclaimed[0].ID != j.ID {
		t.Fatalf("expected lease reclaim, got %+v", reclaimed)
	}
}

func TestAPIKeyLifecycle(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	exp := now.Add(24 * time.Hour)
	k := domain.APIKey{ID: "aaaa0001", TenantID: "t1", Name: "gw", Role: "operator", SecretHash: "hash", CreatedBy: "alice", CreatedAt: now, ExpiresAt: &exp}
	if err := s.CreateAPIKey(ctx, k); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateAPIKey(ctx, k); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate id: got %v, want ErrConflict", err)
	}
	got, err := s.GetAPIKey(ctx, "aaaa0001")
	if err != nil || got.SecretHash != "hash" || got.ExpiresAt == nil || !got.ExpiresAt.Equal(exp) || got.LastUsedAt != nil || got.RevokedAt != nil {
		t.Fatalf("get: %+v err=%v", got, err)
	}
	if _, err := s.GetAPIKey(ctx, "nope0000"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown id: got %v, want ErrNotFound", err)
	}

	if err := s.TouchAPIKey(ctx, "aaaa0001", now); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetAPIKey(ctx, "aaaa0001")
	if got.LastUsedAt == nil || !got.LastUsedAt.Equal(now) {
		t.Fatalf("last used: %v", got.LastUsedAt)
	}

	// Another tenant cannot revoke it; the owner can, and a second revoke keeps the first timestamp.
	if err := s.RevokeAPIKey(ctx, "t2", "aaaa0001", now); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-tenant revoke: got %v, want ErrNotFound", err)
	}
	if err := s.RevokeAPIKey(ctx, "t1", "aaaa0001", now); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeAPIKey(ctx, "t1", "aaaa0001", now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetAPIKey(ctx, "aaaa0001")
	if got.RevokedAt == nil || !got.RevokedAt.Equal(now) || got.Usable(now) {
		t.Fatalf("revoked state: %+v", got)
	}

	// Newest first, tenant-scoped, and removed by a tenant purge.
	_ = s.CreateAPIKey(ctx, domain.APIKey{ID: "aaaa0002", TenantID: "t1", Name: "newer", Role: "viewer", SecretHash: "h2", CreatedAt: now.Add(time.Minute)})
	_ = s.CreateAPIKey(ctx, domain.APIKey{ID: "bbbb0003", TenantID: "t2", Name: "other", Role: "viewer", SecretHash: "h3", CreatedAt: now})
	l, err := s.ListAPIKeys(ctx, "t1")
	if err != nil || len(l) != 2 || l[0].ID != "aaaa0002" {
		t.Fatalf("list: %+v err=%v", l, err)
	}
	if err := s.PurgeTenantData(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListAPIKeys(ctx, "t1"); len(l) != 0 {
		t.Fatalf("purge left keys: %+v", l)
	}
	if _, err := s.GetAPIKey(ctx, "bbbb0003"); err != nil {
		t.Fatal("purge must not touch other tenants' keys")
	}
}
