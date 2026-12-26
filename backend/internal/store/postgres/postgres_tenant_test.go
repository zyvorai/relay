// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build postgres

package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

func TestPostgresTenantRegistryAndPurge(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 8, 29, 0, 0, 0, 0, time.UTC)

	if _, err := s.GetTenant(ctx, "acme"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
	if err := s.PutTenant(ctx, domain.Tenant{ID: "acme", Name: "Acme", Status: "active", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.PutTenant(ctx, domain.Tenant{ID: "beta", Name: "Beta", Status: "active", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListTenants(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "acme" || list[1].ID != "beta" {
		t.Fatalf("got %#v", list)
	}

	e := domain.Event{
		ID: "evt-acme-1", TenantID: "acme", Type: "irrigation.required", Source: "test", Severity: "critical",
		State: domain.StateAccepted, IdempotencyKey: "idem-acme-1", OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
	}
	j := domain.Job{TenantID: "acme", ID: "job-acme-1", EventID: e.ID, Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	a := domain.AuditEntry{TenantID: "acme", EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
	if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
		t.Fatal(err)
	}
	if err := s.PutTenantSettings(ctx, domain.TenantSettings{TenantID: "acme", Demo: true, DemoUser: "demo", DemoPassword: "secret"}); err != nil {
		t.Fatal(err)
	}

	if err := s.PurgeTenantData(ctx, "acme"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetEvent(ctx, "acme", "evt-acme-1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want event purged, got %v", err)
	}
	if _, err := s.GetTenantSettings(ctx, "acme"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("want settings purged")
	}
	if _, err := s.GetTenant(ctx, "acme"); err != nil {
		t.Fatalf("registry row must survive purge, got %v", err)
	}

	if err := s.DeleteTenant(ctx, "beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetTenant(ctx, "beta"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("want beta registry row gone after delete")
	}
	if _, err := s.GetTenant(ctx, "acme"); err != nil {
		t.Fatalf("acme registry row must survive beta's delete, got %v", err)
	}
}

func TestPostgresDeleteEventsByType(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 8, 29, 0, 0, 0, 0, time.UTC)

	mk := func(tenant, id, typ, idem string) domain.Event {
		return domain.Event{
			ID: id, TenantID: tenant, Type: typ, Source: "test", Severity: "critical",
			State: domain.StateAccepted, IdempotencyKey: idem, OccurredAt: now, AcceptedAt: now, UpdatedAt: now,
		}
	}
	create := func(e domain.Event) {
		j := domain.Job{TenantID: e.TenantID, ID: "job-" + e.ID, EventID: e.ID, Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
		a := domain.AuditEntry{TenantID: e.TenantID, EventID: e.ID, At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
		if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
			t.Fatal(err)
		}
	}
	create(mk("acme", "e1", "irrigation.required", "idem-e1"))
	create(mk("acme", "e2", "disease.risk.critical", "idem-e2"))
	create(mk("beta", "e3", "irrigation.required", "idem-e3"))

	if _, err := s.CreateAck(ctx, domain.Ack{ID: "ack1", TenantID: "acme", EventID: "e1", Actor: "op", Decision: "approve", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNotification(ctx, domain.NotificationAttempt{ID: "n1", TenantID: "acme", EventID: "e1", Channel: "fcm", IdempotencyKey: "notif-e1", State: "accepted", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}

	n, err := s.DeleteEventsByType(ctx, "acme", []string{"irrigation.required"})
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("want 1 event deleted, got %d", n)
	}
	if _, err := s.GetEvent(ctx, "acme", "e1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("e1 must be gone, got %v", err)
	}
	if _, err := s.GetEvent(ctx, "acme", "e2"); err != nil {
		t.Fatalf("e2 (different type) must survive, got %v", err)
	}
	if _, err := s.GetEvent(ctx, "beta", "e3"); err != nil {
		t.Fatalf("beta's e3 must survive acme's purge, got %v", err)
	}
	if notes, err := s.ListNotifications(ctx, "acme", "e1"); err != nil || len(notes) != 0 {
		t.Fatalf("notifications for e1 must be gone, got %v %v", notes, err)
	}

	// Re-submitting the same idempotency key must succeed (UNIQUE constraint
	// freed by the delete), not collide with a ghost row.
	e1b := mk("acme", "e1b", "irrigation.required", "idem-e1")
	create(e1b)
	if _, err := s.GetEvent(ctx, "acme", "e1b"); err != nil {
		t.Fatalf("want fresh create after purge, got %v", err)
	}
}

func TestPostgresAdminAudit(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 8, 29, 0, 0, 0, 0, time.UTC)

	if err := s.AppendAdminAudit(ctx, domain.AdminAuditEntry{TenantID: "acme", Actor: "root", Action: "tenant.purge", Target: "acme", At: now, Details: map[string]any{"note": "test"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendAdminAudit(ctx, domain.AdminAuditEntry{TenantID: "beta", Actor: "root", Action: "tenant.delete", Target: "beta", At: now.Add(time.Second)}); err != nil {
		t.Fatal(err)
	}

	all, err := s.ListAdminAudit(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("want 2 entries, got %#v", all)
	}
	if all[0].Action != "tenant.delete" {
		t.Fatalf("want newest first, got %#v", all)
	}

	acmeOnly, err := s.ListAdminAudit(ctx, "acme", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(acmeOnly) != 1 || acmeOnly[0].Action != "tenant.purge" || acmeOnly[0].Details["note"] != "test" {
		t.Fatalf("got %#v", acmeOnly)
	}
}

func TestPostgresTokenRevocation(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	revoked, err := s.IsTokenRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	if revoked {
		t.Fatal("unknown jti must not be revoked")
	}

	if err := s.RevokeToken(ctx, "jti-1", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	revoked, err = s.IsTokenRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	if !revoked {
		t.Fatal("want revoked")
	}

	if err := s.RevokeToken(ctx, "jti-2", time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	revoked, err = s.IsTokenRevoked(ctx, "jti-2")
	if err != nil {
		t.Fatal(err)
	}
	if revoked {
		t.Fatal("expired revocation entry must not count as revoked")
	}
}
