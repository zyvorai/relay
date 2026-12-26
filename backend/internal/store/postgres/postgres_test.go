// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build postgres

package postgres

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

func testURL(t *testing.T) string {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		url = "postgres://revati:revati@127.0.0.1:5432/revati?sslmode=disable"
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
	_, _ = s.pool.Exec(ctx, `TRUNCATE relay_audit, relay_acks, relay_notifications, relay_actions, relay_verifications, relay_jobs, relay_events, relay_policies, relay_counters, relay_outbox, relay_inbox, relay_categories, relay_tenants, relay_scenarios, relay_settings, relay_admin_audit, relay_revoked_tokens, relay_api_keys, relay_approvals, relay_webhooks, relay_webhook_deliveries, relay_oncall RESTART IDENTITY`)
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

func TestWebhooksAndDeliveries(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	w := domain.Webhook{ID: "wh1", TenantID: "t1", Name: "ops", URL: "https://x.example/h", Secret: "whsec_abc", Events: []string{"event.*", "action.failed"}, Enabled: true, CreatedBy: "alice", CreatedAt: now, UpdatedAt: now}
	if err := s.PutWebhook(ctx, w); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetWebhook(ctx, "t1", "wh1")
	if err != nil || got.Secret != "whsec_abc" || len(got.Events) != 2 || got.Events[1] != "action.failed" || !got.Enabled {
		t.Fatalf("get: %+v err=%v", got, err)
	}
	if _, err := s.GetWebhook(ctx, "t2", "wh1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-tenant get: %v", err)
	}
	// Upsert keeps created_at, replaces settings.
	w.Name, w.Enabled, w.Events, w.UpdatedAt, w.CreatedAt = "renamed", false, []string{"*"}, now.Add(time.Hour), now.Add(48*time.Hour)
	if err := s.PutWebhook(ctx, w); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetWebhook(ctx, "t1", "wh1")
	if got.Name != "renamed" || got.Enabled || len(got.Events) != 1 || !got.CreatedAt.Equal(now) {
		t.Fatalf("upsert: %+v", got)
	}

	d := domain.WebhookDelivery{ID: "msg1", TenantID: "t1", WebhookID: "wh1", EventID: "e1", Topic: "event.accepted", Status: "retrying", Attempts: 1, HTTPStatus: 500, Response: "boom", LastError: "endpoint answered 500", CreatedAt: now, UpdatedAt: now}
	if err := s.PutWebhookDelivery(ctx, d); err != nil {
		t.Fatal(err)
	}
	d.Status, d.Attempts, d.HTTPStatus, d.Response, d.LastError, d.UpdatedAt, d.CreatedAt = "delivered", 2, 200, "", "", now.Add(time.Minute), now.Add(time.Hour)
	if err := s.PutWebhookDelivery(ctx, d); err != nil {
		t.Fatal(err)
	}
	_ = s.PutWebhookDelivery(ctx, domain.WebhookDelivery{ID: "msg2", TenantID: "t1", WebhookID: "wh1", Topic: "event.failed", Status: "pending", CreatedAt: now.Add(2 * time.Minute), UpdatedAt: now})
	ds, err := s.ListWebhookDeliveries(ctx, "t1", "wh1", 10)
	if err != nil || len(ds) != 2 || ds[0].ID != "msg2" {
		t.Fatalf("list newest first: %+v err=%v", ds, err)
	}
	if ds[1].Status != "delivered" || ds[1].Attempts != 2 || ds[1].HTTPStatus != 200 || !ds[1].CreatedAt.Equal(now) {
		t.Fatalf("attempt update: %+v", ds[1])
	}
	if ds, _ = s.ListWebhookDeliveries(ctx, "t1", "wh1", 1); len(ds) != 1 {
		t.Fatalf("limit ignored: %d", len(ds))
	}
	if ds, _ = s.ListWebhookDeliveries(ctx, "t2", "wh1", 10); len(ds) != 0 {
		t.Fatal("deliveries leaked across tenants")
	}

	if err := s.DeleteWebhook(ctx, "t2", "wh1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-tenant delete: %v", err)
	}
	if err := s.DeleteWebhook(ctx, "t1", "wh1"); err != nil {
		t.Fatal(err)
	}
	if ds, _ = s.ListWebhookDeliveries(ctx, "t1", "wh1", 10); len(ds) != 0 {
		t.Fatalf("delete left deliveries: %+v", ds)
	}

	// A tenant purge removes webhooks and their logs.
	_ = s.PutWebhook(ctx, domain.Webhook{ID: "wh9", TenantID: "t1", Name: "x", URL: "https://x.example", Secret: "whsec_x", Events: []string{"*"}, Enabled: true, CreatedAt: now, UpdatedAt: now})
	_ = s.PutWebhookDelivery(ctx, domain.WebhookDelivery{ID: "m9", TenantID: "t1", WebhookID: "wh9", Topic: "event.accepted", Status: "pending", CreatedAt: now, UpdatedAt: now})
	if err := s.PurgeTenantData(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListWebhooks(ctx, "t1"); len(l) != 0 {
		t.Fatalf("purge left webhooks: %+v", l)
	}
	if ds, _ = s.ListWebhookDeliveries(ctx, "t1", "", 10); len(ds) != 0 {
		t.Fatalf("purge left deliveries: %+v", ds)
	}
}

func TestPolicyTargetsRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	p := domain.Policy{ID: "p1", TenantID: "t1", Name: "P", EventTypes: []string{"x"}, Severities: []string{}, InitialChannels: []string{"sms"}, Enabled: true,
		InitialTargets: []domain.Target{{Kind: "schedule", ID: "primary"}},
		Escalations:    []domain.EscalationStep{{AfterSeconds: 60, Channel: "sms", Targets: []domain.Target{{Kind: "team", ID: "ops"}, {Kind: "contact", ID: "boss"}}}},
		MaxAttempts:    3, CreatedAt: now, UpdatedAt: now}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	ps, err := s.ListPolicies(ctx, "t1")
	if err != nil || len(ps) != 1 {
		t.Fatalf("%v %v", ps, err)
	}
	got := ps[0]
	if len(got.InitialTargets) != 1 || got.InitialTargets[0].ID != "primary" {
		t.Fatalf("initial targets lost: %+v", got.InitialTargets)
	}
	if len(got.Escalations) != 1 || len(got.Escalations[0].Targets) != 2 || got.Escalations[0].Targets[0].Kind != "team" {
		t.Fatalf("escalation targets lost: %+v", got.Escalations)
	}
	// A policy saved without targets reads back with none.
	p.InitialTargets, p.Escalations = nil, nil
	_ = s.PutPolicy(ctx, p)
	ps, _ = s.ListPolicies(ctx, "t1")
	if len(ps[0].InitialTargets) != 0 {
		t.Fatalf("targets not cleared: %+v", ps[0].InitialTargets)
	}
}

func TestPolicyGroupingAndSuppressionDocsRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)
	p := domain.Policy{ID: "p1", TenantID: "t1", Name: "P", EventTypes: []string{"x"}, Severities: []string{}, InitialChannels: []string{"sms"}, Enabled: true,
		GroupBy: []string{"type", "tag.site"}, GroupWindowSeconds: 600, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	ps, err := s.ListPolicies(ctx, "t1")
	if err != nil || len(ps) != 1 || len(ps[0].GroupBy) != 2 || ps[0].GroupBy[1] != "tag.site" || ps[0].GroupWindowSeconds != 600 {
		t.Fatalf("group_by lost: %+v err=%v", ps, err)
	}
	p.GroupBy, p.GroupWindowSeconds = nil, 0
	_ = s.PutPolicy(ctx, p)
	ps, _ = s.ListPolicies(ctx, "t1")
	if len(ps[0].GroupBy) != 0 || ps[0].GroupWindowSeconds != 0 {
		t.Fatalf("grouping not cleared: %+v", ps[0])
	}
	// Silences and inhibition rules are documents of their own kinds.
	_ = s.PutOnCallDoc(ctx, store.OnCallSilence, "t1", "sil1", []byte(`{"id":"sil1"}`))
	_ = s.PutOnCallDoc(ctx, store.OnCallInhibit, "t1", "sil1", []byte(`{"id":"sil1","name":"rule"}`))
	if l, _ := s.ListOnCallDocs(ctx, store.OnCallSilence, "t1"); len(l) != 1 || strings.Contains(string(l[0]), "rule") {
		t.Fatalf("silence and inhibition docs must not mix: %s", l)
	}
}

func TestOnCallDocs(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()

	if err := s.PutOnCallDoc(ctx, store.OnCallContact, "t1", "c2", []byte(`{"id":"c2","name":"Bo"}`)); err != nil {
		t.Fatal(err)
	}
	_ = s.PutOnCallDoc(ctx, store.OnCallContact, "t1", "c1", []byte(`{"id":"c1","name":"Al"}`))
	_ = s.PutOnCallDoc(ctx, store.OnCallContact, "t2", "c1", []byte(`{"id":"c1","name":"Other tenant"}`))
	_ = s.PutOnCallDoc(ctx, store.OnCallTeam, "t1", "c1", []byte(`{"id":"c1","name":"A team with the same id"}`))

	docs, err := s.ListOnCallDocs(ctx, store.OnCallContact, "t1")
	if err != nil || len(docs) != 2 || !strings.Contains(string(docs[0]), "Al") || !strings.Contains(string(docs[1]), "Bo") {
		t.Fatalf("list must be tenant+kind scoped and ordered by id: %s err=%v", docs, err)
	}
	// Put replaces.
	_ = s.PutOnCallDoc(ctx, store.OnCallContact, "t1", "c1", []byte(`{"id":"c1","name":"Alice"}`))
	d, err := s.GetOnCallDoc(ctx, store.OnCallContact, "t1", "c1")
	if err != nil || !strings.Contains(string(d), "Alice") {
		t.Fatalf("get after replace: %s %v", d, err)
	}
	if _, err := s.GetOnCallDoc(ctx, store.OnCallContact, "t1", "nope"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing get: %v", err)
	}
	if err := s.DeleteOnCallDoc(ctx, store.OnCallContact, "t2", "zzz"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("missing delete: %v", err)
	}
	if err := s.DeleteOnCallDoc(ctx, store.OnCallContact, "t1", "c1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListOnCallDocs(ctx, store.OnCallTeam, "t1"); len(l) != 1 {
		t.Fatal("deleting a contact must not delete a team with the same id")
	}
	if err := s.PurgeTenantData(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if l, _ := s.ListOnCallDocs(ctx, store.OnCallTeam, "t1"); len(l) != 0 {
		t.Fatalf("purge left on-call docs: %d", len(l))
	}
	if l, _ := s.ListOnCallDocs(ctx, store.OnCallContact, "t2"); len(l) != 1 {
		t.Fatal("purge touched another tenant")
	}
}

func seedPG(t *testing.T, s *Store, tenant, id, typ, sev, state, idem string, at time.Time) {
	t.Helper()
	ctx := context.Background()
	e := domain.Event{ID: id, TenantID: tenant, Type: typ, Source: "test", Severity: sev, State: domain.StateAccepted, IdempotencyKey: idem, Data: map[string]any{}, OccurredAt: at, AcceptedAt: at, UpdatedAt: at}
	j := domain.Job{TenantID: tenant, ID: "job-" + id, EventID: id, Kind: "notify", RunAt: at, Max: 5, Status: "pending", CreatedAt: at, UpdatedAt: at}
	a := domain.AuditEntry{TenantID: tenant, EventID: id, At: at, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test", Message: "accepted"}
	if _, _, err := s.CreateEvent(ctx, e, j, a); err != nil {
		t.Fatal(err)
	}
	if state != domain.StateAccepted {
		if err := s.UpdateEventState(ctx, tenant, id, state, at); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListEventsFiltered(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	seedPG(t, s, "acme", "e1", "irrigation.required", "high", domain.StateVerified, "i1", base)
	seedPG(t, s, "acme", "e2", "irrigation.required", "info", domain.StateAccepted, "i2", base.Add(24*time.Hour))
	seedPG(t, s, "acme", "e3", "disease.risk", "high", domain.StateFailed, "i3", base.Add(48*time.Hour))
	seedPG(t, s, "beta", "e4", "irrigation.required", "high", domain.StateVerified, "i4", base)

	ids := func(f store.EventFilter, limit int) string {
		evs, err := s.ListEventsFiltered(ctx, "acme", f, limit)
		if err != nil {
			t.Fatal(err)
		}
		out := ""
		for _, e := range evs {
			out += e.ID + ","
		}
		return out
	}
	for name, tc := range map[string]struct {
		f     store.EventFilter
		limit int
		want  string
	}{
		"all newest first": {store.EventFilter{}, 10, "e3,e2,e1,"},
		"limit":            {store.EventFilter{}, 2, "e3,e2,"},
		"type":             {store.EventFilter{Type: "irrigation.required"}, 10, "e2,e1,"},
		"severity":         {store.EventFilter{Severity: "high"}, 10, "e3,e1,"},
		"state":            {store.EventFilter{State: domain.StateFailed}, 10, "e3,"},
		"from inclusive":   {store.EventFilter{From: base.Add(24 * time.Hour)}, 10, "e3,e2,"},
		"to exclusive":     {store.EventFilter{To: base.Add(24 * time.Hour)}, 10, "e1,"},
		"combined":         {store.EventFilter{Type: "irrigation.required", Severity: "high", From: base, To: base.Add(time.Hour)}, 10, "e1,"},
		"no match":         {store.EventFilter{Type: "nope"}, 10, ""},
	} {
		if got := ids(tc.f, tc.limit); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestDeleteFinishedEventsBefore(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	old := now.Add(-40 * 24 * time.Hour)
	cutoff := now.Add(-30 * 24 * time.Hour)
	finished := []string{domain.StateVerified, domain.StateFailed, domain.StateEscalated}

	seedPG(t, s, "acme", "old-verified", "t", "info", domain.StateVerified, "k1", old)
	seedPG(t, s, "acme", "old-failed", "t", "info", domain.StateFailed, "k2", old.Add(time.Hour))
	seedPG(t, s, "beta", "old-verified-b", "t", "info", domain.StateVerified, "k3", old)
	seedPG(t, s, "acme", "recent-verified", "t", "info", domain.StateVerified, "k4", now.Add(-24*time.Hour))
	seedPG(t, s, "acme", "old-awaiting", "t", "info", domain.StateAwaitingAck, "k5", old)
	seedPG(t, s, "acme", "old-accepted", "t", "info", domain.StateAccepted, "k6", old)

	n, err := s.DeleteFinishedEventsBefore(ctx, cutoff, finished, 100)
	if err != nil || n != 3 {
		t.Fatalf("deleted %d err=%v, want 3", n, err)
	}
	left, _ := s.ListEvents(ctx, "acme", 100)
	got := map[string]bool{}
	for _, e := range left {
		got[e.ID] = true
	}
	if len(left) != 3 || !got["recent-verified"] || !got["old-awaiting"] || !got["old-accepted"] {
		t.Fatalf("survivors wrong: %v", got)
	}
	if b, _ := s.ListEvents(ctx, "beta", 100); len(b) != 0 {
		t.Fatal("beta's old verified event must be deleted")
	}
	if tl, _ := s.Timeline(ctx, "acme", "old-verified"); len(tl) != 0 {
		t.Fatal("timeline must be deleted with the event")
	}
	var jobs int
	_ = s.pool.QueryRow(ctx, `SELECT count(*) FROM relay_jobs WHERE event_id IN ('old-verified','old-failed','old-verified-b')`).Scan(&jobs)
	if jobs != 0 {
		t.Fatalf("jobs of deleted events survived: %d", jobs)
	}
	// The idempotency key of a deleted event is free again.
	e := domain.Event{ID: "again", TenantID: "acme", Type: "t", State: domain.StateAccepted, IdempotencyKey: "k1", Data: map[string]any{}, OccurredAt: now, AcceptedAt: now, UpdatedAt: now}
	created, _, err := s.CreateEvent(ctx, e, domain.Job{TenantID: "acme", ID: "job-again", EventID: "again", Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now},
		domain.AuditEntry{TenantID: "acme", EventID: "again", At: now, Kind: "event.accepted", State: domain.StateAccepted, Actor: "test"})
	if err != nil || !created {
		t.Fatalf("key reuse after retention: created=%v err=%v", created, err)
	}
	if n, _ := s.DeleteFinishedEventsBefore(ctx, cutoff, finished, 100); n != 0 {
		t.Fatalf("second sweep deleted %d", n)
	}
	if n, _ := s.DeleteFinishedEventsBefore(ctx, now, nil, 10); n != 0 {
		t.Fatal("empty state list must delete nothing")
	}
}

func TestPolicyPayloadSchemaRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	p := domain.Policy{
		ID: "irrigation", TenantID: "acme", Name: "Irrigation", EventTypes: []string{"irrigation.required"}, Severities: []string{"high"},
		InitialChannels: []string{"fcm"}, Enabled: true, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now,
		PayloadSchema: map[string]any{"type": "object", "required": []any{"zone"}, "properties": map[string]any{"zone": map[string]any{"type": "string"}}},
	}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListPolicies(ctx, "acme")
	if err != nil || len(list) != 1 || list[0].PayloadSchema["type"] != "object" {
		t.Fatalf("list: %+v err=%v", list, err)
	}
	if req, _ := list[0].PayloadSchema["required"].([]any); len(req) != 1 || req[0] != "zone" {
		t.Fatalf("nested schema lost: %+v", list[0].PayloadSchema)
	}
	m, err := s.MatchPolicy(ctx, "acme", "irrigation.required", "high")
	if err != nil || m.PayloadSchema == nil {
		t.Fatalf("match should carry the schema: %+v err=%v", m, err)
	}

	// Saving without a schema clears it (NULL), and a policy that never had one reads back as nil.
	p.PayloadSchema = nil
	p.UpdatedAt = now.Add(time.Minute)
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	list, _ = s.ListPolicies(ctx, "acme")
	if len(list) != 1 || list[0].PayloadSchema != nil {
		t.Fatalf("schema should be cleared: %+v", list[0].PayloadSchema)
	}
}

func TestPolicyCompensationAndActionKindRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

	p := domain.Policy{ID: "irrigation", TenantID: "acme", Name: "Irrigation", EventTypes: []string{"irrigation.required"}, InitialChannels: []string{"fcm"}, Enabled: true, MaxAttempts: 3, CreatedAt: now, UpdatedAt: now,
		Compensation: &domain.Compensation{Command: "irrigation.stop", Target: "farm-controller", Payload: map[string]any{"zone": "A4"}}}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	list, err := s.ListPolicies(ctx, "acme")
	if err != nil || len(list) != 1 || list[0].Compensation == nil || list[0].Compensation.Command != "irrigation.stop" || list[0].Compensation.Payload["zone"] != "A4" {
		t.Fatalf("compensation lost: %+v err=%v", list, err)
	}
	p.Compensation = nil
	p.UpdatedAt = now.Add(time.Minute)
	_ = s.PutPolicy(ctx, p)
	if list, _ = s.ListPolicies(ctx, "acme"); list[0].Compensation != nil {
		t.Fatalf("compensation should be cleared: %+v", list[0].Compensation)
	}

	fwd := domain.ActionIntent{ID: "act_f", TenantID: "acme", EventID: "e1", Target: "x", Command: "start", IdempotencyKey: "action/e1/start", Payload: map[string]any{}, State: "executed", CreatedAt: now, UpdatedAt: now}
	comp := domain.ActionIntent{ID: "act_c", TenantID: "acme", EventID: "e1", Target: "x", Command: "stop", IdempotencyKey: "comp/act_f", Payload: map[string]any{"zone": "A4"}, State: "pending",
		Kind: domain.ActionKindCompensation, CompensatesActionID: "act_f", CreatedAt: now.Add(time.Second), UpdatedAt: now.Add(time.Second)}
	for _, a := range []domain.ActionIntent{fwd, comp} {
		if created, _, err := s.CreateAction(ctx, a); err != nil || !created {
			t.Fatalf("create %s: %v %v", a.ID, created, err)
		}
	}
	got, err := s.GetAction(ctx, "acme", "act_c")
	if err != nil || got.Kind != domain.ActionKindCompensation || got.CompensatesActionID != "act_f" {
		t.Fatalf("kind/link lost: %+v err=%v", got, err)
	}
	// A repeat with the same idempotency key creates nothing and returns the original.
	dup := comp
	dup.ID = "act_dup"
	created, orig, _ := s.CreateAction(ctx, dup)
	if created || orig.ID != "act_c" || orig.Kind != domain.ActionKindCompensation {
		t.Fatalf("idempotent create: created=%v %+v", created, orig)
	}
	all, _ := s.ListActions(ctx, "acme", 10)
	if len(all) != 2 || all[0].ID != "act_c" || all[1].Kind != "" {
		t.Fatalf("list: %+v", all)
	}
}

func TestCompensatedIsTerminalInPostgres(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	seedPG(t, s, "acme", "e1", "t", "info", domain.StateCompensating, "k1", now)
	if err := s.UpdateEventState(ctx, "acme", "e1", domain.StateCompensated, now); err != nil {
		t.Fatal(err)
	}
	for _, back := range []string{domain.StateVerifying, domain.StateCompensating, domain.StateActionExecuted} {
		if err := s.UpdateEventState(ctx, "acme", "e1", back, now.Add(time.Minute)); err != nil {
			t.Fatalf("a refused regression must not be an error: %v", err)
		}
	}
	if e, _ := s.GetEvent(ctx, "acme", "e1"); e.State != domain.StateCompensated {
		t.Fatalf("compensated regressed to %s", e.State)
	}
	seedPG(t, s, "acme", "e2", "t", "info", domain.StateAwaitingAck, "k2", now)
	if d, _ := s.Dashboard(ctx, "acme"); d.AcceptedEvents != 2 || d.ActiveEvents != 1 {
		t.Fatalf("dashboard should count only e2 as active: %+v", d)
	}
}

func TestPolicyVerifyDeadlineRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	p := domain.Policy{ID: "p", TenantID: "acme", Name: "P", EventTypes: []string{"x"}, InitialChannels: []string{"fcm"}, Enabled: true, MaxAttempts: 3, VerifyDeadlineSeconds: 90, CreatedAt: now, UpdatedAt: now}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListPolicies(ctx, "acme"); len(list) != 1 || list[0].VerifyDeadlineSeconds != 90 {
		t.Fatalf("deadline lost: %+v", list)
	}
	p.VerifyDeadlineSeconds = 0
	p.UpdatedAt = now.Add(time.Minute)
	_ = s.PutPolicy(ctx, p)
	if list, _ := s.ListPolicies(ctx, "acme"); list[0].VerifyDeadlineSeconds != 0 {
		t.Fatalf("deadline should clear: %+v", list)
	}
}

func TestApprovalsAndPolicyApprovalTierInPostgres(t *testing.T) {
	ctx := context.Background()
	s, closeFn := openTestStore(t)
	defer closeFn()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)

	p := domain.Policy{ID: "p", TenantID: "acme", Name: "P", EventTypes: []string{"x"}, InitialChannels: []string{"fcm"}, Enabled: true, MaxAttempts: 3, Approval: "dual", CreatedAt: now, UpdatedAt: now}
	if err := s.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListPolicies(ctx, "acme"); len(list) != 1 || list[0].Approval != "dual" {
		t.Fatalf("approval tier lost: %+v", list)
	}

	seedPG(t, s, "acme", "e1", "t", "info", domain.StateAwaitingAck, "k1", now)
	seedPG(t, s, "beta", "e1", "t", "info", domain.StateAwaitingAck, "k2", now)
	add := func(tenant, actor string, at time.Time) bool {
		ok, err := s.AddApproval(ctx, domain.Approval{TenantID: tenant, EventID: "e1", Actor: actor, Note: "n", CreatedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !add("acme", "bob", now.Add(time.Second)) || !add("acme", "alice", now) || add("acme", "bob", now.Add(time.Hour)) || !add("beta", "zed", now) {
		t.Fatal("unique-per-actor semantics broken")
	}
	got, _ := s.ListApprovals(ctx, "acme", "e1")
	if len(got) != 2 || got[0].Actor != "alice" || got[1].Actor != "bob" || got[1].Note != "n" {
		t.Fatalf("list: %+v", got)
	}
	if other, _ := s.ListApprovals(ctx, "beta", "e1"); len(other) != 1 {
		t.Fatalf("tenant scoping: %+v", other)
	}
	if n, _ := s.DeleteEventsByType(ctx, "acme", []string{"t"}); n != 1 {
		t.Fatalf("deleted %d", n)
	}
	if left, _ := s.ListApprovals(ctx, "acme", "e1"); len(left) != 0 {
		t.Fatalf("approvals must go with their event: %+v", left)
	}
	if err := s.PurgeTenantData(ctx, "beta"); err != nil {
		t.Fatal(err)
	}
	if left, _ := s.ListApprovals(ctx, "beta", "e1"); len(left) != 0 {
		t.Fatalf("a tenant purge must remove approvals: %+v", left)
	}
}
