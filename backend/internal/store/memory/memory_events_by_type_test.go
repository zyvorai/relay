// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

func TestDeleteEventsByType(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()

	mk := func(tenant, id, typ, idem string) domain.Event {
		return domain.Event{
			ID: id, TenantID: tenant, Type: typ, State: domain.StateAccepted,
			IdempotencyKey: idem, OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
		}
	}
	create := func(e domain.Event) {
		if _, _, err := st.CreateEvent(ctx, e, domain.Job{ID: "job-" + e.ID, TenantID: e.TenantID, EventID: e.ID, Kind: "notify", RunAt: now, CreatedAt: now, UpdatedAt: now}, domain.AuditEntry{TenantID: e.TenantID, EventID: e.ID, At: now, Kind: "accepted", State: "accepted"}); err != nil {
			t.Fatal(err)
		}
	}

	create(mk("acme", "e1", "irrigation.required", "idem-1"))
	create(mk("acme", "e2", "irrigation.required", "idem-2"))
	create(mk("acme", "e3", "disease.risk.critical", "idem-3"))
	create(mk("beta", "e4", "irrigation.required", "idem-4"))

	if _, err := st.CreateAck(ctx, domain.Ack{ID: "ack1", TenantID: "acme", EventID: "e1", Actor: "op", Decision: "approve", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateNotification(ctx, domain.NotificationAttempt{ID: "n1", TenantID: "acme", EventID: "e1", Channel: "fcm", IdempotencyKey: "notif-1", State: "accepted", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.CreateAction(ctx, domain.ActionIntent{ID: "a1", TenantID: "acme", EventID: "e1", Target: "x", Command: "y", IdempotencyKey: "act-1", State: "pending", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateVerification(ctx, domain.Verification{ID: "v1", TenantID: "acme", EventID: "e1", ActionID: "a1", Verifier: "http", State: "verified", ObservedAt: now}); err != nil {
		t.Fatal(err)
	}

	n, err := st.DeleteEventsByType(ctx, "acme", []string{"irrigation.required"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("want 2 events deleted, got %d", n)
	}

	if _, err := st.GetEvent(ctx, "acme", "e1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("e1 must be gone, got %v", err)
	}
	if _, err := st.GetEvent(ctx, "acme", "e2"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("e2 must be gone, got %v", err)
	}
	if _, err := st.GetEvent(ctx, "acme", "e3"); err != nil {
		t.Fatalf("e3 (different type) must survive, got %v", err)
	}
	if _, err := st.GetEvent(ctx, "beta", "e4"); err != nil {
		t.Fatalf("beta's e4 must survive acme's purge, got %v", err)
	}

	if _, _, err := st.HasAck(ctx, "acme", "e1"); err != nil {
		t.Fatal(err)
	} else if ok, _, _ := st.HasAck(ctx, "acme", "e1"); ok {
		t.Fatal("ack for e1 must be gone")
	}
	if notes, err := st.ListNotifications(ctx, "acme", "e1"); err != nil || len(notes) != 0 {
		t.Fatalf("notifications for e1 must be gone, got %v %v", notes, err)
	}
	if _, err := st.GetAction(ctx, "acme", "a1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("action for e1 must be gone, got %v", err)
	}
	if vs, err := st.ListVerifications(ctx, "acme", "e1"); err != nil || len(vs) != 0 {
		t.Fatalf("verifications for e1 must be gone, got %v %v", vs, err)
	}
	if tl, err := st.Timeline(ctx, "acme", "e1"); err != nil || len(tl) != 0 {
		t.Fatalf("audit trail for e1 must be gone, got %v %v", tl, err)
	}

	// Re-submitting the same idempotency key must not resurrect a stale
	// index entry pointing at a deleted event.
	if created, out, err := st.CreateEvent(ctx, mk("acme", "e1b", "irrigation.required", "idem-1"), domain.Job{ID: "job-e1b", TenantID: "acme", EventID: "e1b", Kind: "notify", RunAt: now, CreatedAt: now, UpdatedAt: now}, domain.AuditEntry{TenantID: "acme", EventID: "e1b", At: now, Kind: "accepted", State: "accepted"}); err != nil || !created || out.ID != "e1b" {
		t.Fatalf("want fresh create after purge, got created=%v out=%+v err=%v", created, out, err)
	}
}
