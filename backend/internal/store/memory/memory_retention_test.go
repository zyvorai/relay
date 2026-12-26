// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

var finished = []string{domain.StateVerified, domain.StateFailed, domain.StateEscalated}

// seed creates an event whose accepted_at and updated_at are both `at`.
func seed(t *testing.T, st *Store, tenant, id, typ, sev, state, idem string, at time.Time) {
	t.Helper()
	ctx := context.Background()
	e := domain.Event{ID: id, TenantID: tenant, Type: typ, Severity: sev, State: domain.StateAccepted, IdempotencyKey: idem, OccurredAt: at, AcceptedAt: at, UpdatedAt: at}
	if _, _, err := st.CreateEvent(ctx, e, domain.Job{ID: "job-" + id, TenantID: tenant, EventID: id, Kind: "notify", RunAt: at, CreatedAt: at, UpdatedAt: at},
		domain.AuditEntry{TenantID: tenant, EventID: id, At: at, Kind: "accepted", State: "accepted"}); err != nil {
		t.Fatal(err)
	}
	if state != domain.StateAccepted {
		if err := st.UpdateEventState(ctx, tenant, id, state, at); err != nil {
			t.Fatal(err)
		}
	}
}

func ids(evs []domain.Event) []string {
	out := []string{}
	for _, e := range evs {
		out = append(out, e.ID)
	}
	return out
}

func TestListEventsFiltered(t *testing.T) {
	st := New()
	ctx := context.Background()
	base := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	seed(t, st, "acme", "e1", "irrigation.required", "high", domain.StateVerified, "i1", base)
	seed(t, st, "acme", "e2", "irrigation.required", "info", domain.StateAccepted, "i2", base.Add(24*time.Hour))
	seed(t, st, "acme", "e3", "disease.risk", "high", domain.StateFailed, "i3", base.Add(48*time.Hour))
	seed(t, st, "beta", "e4", "irrigation.required", "high", domain.StateVerified, "i4", base)

	got := func(f store.EventFilter, limit int) []string {
		evs, err := st.ListEventsFiltered(ctx, "acme", f, limit)
		if err != nil {
			t.Fatal(err)
		}
		return ids(evs)
	}
	eq := func(name string, have, want []string) {
		t.Helper()
		if len(have) != len(want) {
			t.Fatalf("%s: got %v, want %v", name, have, want)
		}
		for i := range want {
			if have[i] != want[i] {
				t.Fatalf("%s: got %v, want %v", name, have, want)
			}
		}
	}
	eq("no filter, newest first, tenant-scoped", got(store.EventFilter{}, 10), []string{"e3", "e2", "e1"})
	eq("limit", got(store.EventFilter{}, 2), []string{"e3", "e2"})
	eq("type", got(store.EventFilter{Type: "irrigation.required"}, 10), []string{"e2", "e1"})
	eq("severity", got(store.EventFilter{Severity: "high"}, 10), []string{"e3", "e1"})
	eq("state", got(store.EventFilter{State: domain.StateFailed}, 10), []string{"e3"})
	eq("from is inclusive", got(store.EventFilter{From: base.Add(24 * time.Hour)}, 10), []string{"e3", "e2"})
	eq("to is exclusive", got(store.EventFilter{To: base.Add(24 * time.Hour)}, 10), []string{"e1"})
	eq("combined", got(store.EventFilter{Type: "irrigation.required", Severity: "high", From: base, To: base.Add(time.Hour)}, 10), []string{"e1"})
	eq("no match", got(store.EventFilter{Type: "nope"}, 10), []string{})
}

func TestDeleteFinishedEventsBefore(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	old := now.Add(-40 * 24 * time.Hour)
	recent := now.Add(-2 * 24 * time.Hour)
	cutoff := now.Add(-30 * 24 * time.Hour)

	seed(t, st, "acme", "old-verified", "t", "info", domain.StateVerified, "k1", old)
	seed(t, st, "acme", "old-failed", "t", "info", domain.StateFailed, "k2", old.Add(time.Hour))
	seed(t, st, "acme", "old-escalated", "t", "info", domain.StateEscalated, "k3", old.Add(2*time.Hour))
	seed(t, st, "beta", "old-verified-b", "t", "info", domain.StateVerified, "k4", old)
	seed(t, st, "acme", "recent-verified", "t", "info", domain.StateVerified, "k5", recent)
	// Old but still in flight: must never be deleted, however old.
	seed(t, st, "acme", "old-awaiting", "t", "info", domain.StateAwaitingAck, "k6", old)
	seed(t, st, "acme", "old-notifying", "t", "info", domain.StateNotifying, "k7", old)
	seed(t, st, "acme", "old-accepted", "t", "info", domain.StateAccepted, "k8", old)
	if _, err := st.CreateAck(ctx, domain.Ack{ID: "ack1", TenantID: "acme", EventID: "old-verified", Actor: "op", Decision: "approve", CreatedAt: old}); err != nil {
		t.Fatal(err)
	}

	n, err := st.DeleteFinishedEventsBefore(ctx, cutoff, finished, 100)
	if err != nil || n != 4 {
		t.Fatalf("deleted %d err=%v, want 4", n, err)
	}
	left, _ := st.ListEvents(ctx, "acme", 100)
	want := map[string]bool{"recent-verified": true, "old-awaiting": true, "old-notifying": true, "old-accepted": true}
	if len(left) != len(want) {
		t.Fatalf("acme left %v", ids(left))
	}
	for _, e := range left {
		if !want[e.ID] {
			t.Fatalf("unexpected survivor %s", e.ID)
		}
	}
	if b, _ := st.ListEvents(ctx, "beta", 100); len(b) != 0 {
		t.Fatalf("beta old verified event should be gone: %v", ids(b))
	}

	// Related rows are gone too: the timeline, and the idempotency index (a key can be accepted anew).
	if tl, _ := st.Timeline(ctx, "acme", "old-verified"); len(tl) != 0 {
		t.Fatalf("timeline survived deletion: %+v", tl)
	}
	if has, _, _ := st.HasAck(ctx, "acme", "old-verified"); has {
		t.Fatal("ack survived deletion")
	}
	created, _, err := st.CreateEvent(ctx, domain.Event{ID: "again", TenantID: "acme", Type: "t", State: domain.StateAccepted, IdempotencyKey: "k1", OccurredAt: now, AcceptedAt: now, UpdatedAt: now},
		domain.Job{ID: "job-again", TenantID: "acme", EventID: "again", Kind: "notify", RunAt: now, CreatedAt: now, UpdatedAt: now}, domain.AuditEntry{TenantID: "acme", EventID: "again", At: now, Kind: "accepted", State: "accepted"})
	if err != nil || !created {
		t.Fatalf("idempotency key of a deleted event should be reusable: created=%v err=%v", created, err)
	}

	// Nothing left to delete.
	if n, _ := st.DeleteFinishedEventsBefore(ctx, cutoff, finished, 100); n != 0 {
		t.Fatalf("second sweep deleted %d", n)
	}
}

func TestDeleteFinishedEventsBeforeHonoursLimitOldestFirst(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	for i, id := range []string{"a", "b", "c"} {
		seed(t, st, "acme", id, "t", "info", domain.StateVerified, "k-"+id, now.Add(-time.Duration(100-i)*24*time.Hour))
	}
	n, err := st.DeleteFinishedEventsBefore(ctx, now, finished, 2)
	if err != nil || n != 2 {
		t.Fatalf("deleted %d err=%v, want 2", n, err)
	}
	left, _ := st.ListEvents(ctx, "acme", 10)
	if len(left) != 1 || left[0].ID != "c" {
		t.Fatalf("the newest must survive a limited sweep, got %v", ids(left))
	}
	if n, _ := st.DeleteFinishedEventsBefore(ctx, now, nil, 10); n != 0 {
		t.Fatal("an empty state list must delete nothing")
	}
}

func TestCompensatedEventsAreTerminal(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)
	seed(t, st, "acme", "e1", "t", "info", domain.StateCompensating, "k1", now)
	if err := st.UpdateEventState(ctx, "acme", "e1", domain.StateCompensated, now); err != nil {
		t.Fatal(err)
	}
	// A late worker must not drag it back in flight.
	_ = st.UpdateEventState(ctx, "acme", "e1", domain.StateVerifying, now)
	_ = st.UpdateEventState(ctx, "acme", "e1", domain.StateCompensating, now)
	if e, _ := st.GetEvent(ctx, "acme", "e1"); e.State != domain.StateCompensated {
		t.Fatalf("compensated regressed to %s", e.State)
	}
	// It no longer counts as active on the dashboard...
	if d, _ := st.Dashboard(ctx, "acme"); d.ActiveEvents != 0 || d.AcceptedEvents != 1 {
		t.Fatalf("dashboard: %+v", d)
	}
	// ...and retention may delete it once old enough.
	if n, _ := st.DeleteFinishedEventsBefore(ctx, now.Add(time.Hour), finished, 10); n != 0 {
		t.Fatalf("test helper list should not include compensated: %d", n)
	}
	if n, _ := st.DeleteFinishedEventsBefore(ctx, now.Add(time.Hour), append(finished, domain.StateCompensated), 10); n != 1 {
		t.Fatalf("compensated events must be deletable by retention, deleted %d", n)
	}
}

func TestActionKindAndCompensationLinkSurviveTheStore(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	a := domain.ActionIntent{ID: "act_c", TenantID: "acme", EventID: "e1", Target: "x", Command: "stop", IdempotencyKey: "comp/act_f", State: "pending",
		Kind: domain.ActionKindCompensation, CompensatesActionID: "act_f", CreatedAt: now, UpdatedAt: now}
	if created, _, err := st.CreateAction(ctx, a); err != nil || !created {
		t.Fatalf("create: %v %v", created, err)
	}
	// Same idempotency key: not created again, and the original comes back intact.
	again := a
	again.ID = "act_other"
	created, got, _ := st.CreateAction(ctx, again)
	if created || got.ID != "act_c" || got.Kind != domain.ActionKindCompensation || got.CompensatesActionID != "act_f" {
		t.Fatalf("idempotent create returned %+v created=%v", got, created)
	}
}

func TestApprovalsAreUniquePerActorOrderedAndPurged(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	seed(t, st, "acme", "e1", "t", "info", domain.StateAwaitingAck, "k1", now)
	seed(t, st, "acme", "e2", "t", "info", domain.StateAwaitingAck, "k2", now)
	seed(t, st, "beta", "e1", "t", "info", domain.StateAwaitingAck, "k3", now)

	add := func(tenant, event, actor string, at time.Time) bool {
		ok, err := st.AddApproval(ctx, domain.Approval{TenantID: tenant, EventID: event, Actor: actor, CreatedAt: at})
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !add("acme", "e1", "bob", now.Add(time.Second)) || !add("acme", "e1", "alice", now) {
		t.Fatal("first approvals must be recorded")
	}
	if add("acme", "e1", "bob", now.Add(time.Hour)) {
		t.Fatal("the same actor approving again must not be recorded twice")
	}
	add("acme", "e2", "carol", now)
	add("beta", "e1", "zed", now)

	got, _ := st.ListApprovals(ctx, "acme", "e1")
	if len(got) != 2 || got[0].Actor != "alice" || got[1].Actor != "bob" {
		t.Fatalf("oldest first, scoped to the event: %+v", got)
	}
	if other, _ := st.ListApprovals(ctx, "beta", "e1"); len(other) != 1 || other[0].Actor != "zed" {
		t.Fatalf("tenants must not see each other's approvals: %+v", other)
	}

	// Deleting events removes their approvals (retention / category purge), and only theirs.
	if n, _ := st.DeleteEventsByType(ctx, "acme", []string{"t"}); n != 2 {
		t.Fatalf("deleted %d events", n)
	}
	if left, _ := st.ListApprovals(ctx, "acme", "e1"); len(left) != 0 {
		t.Fatalf("approvals survived the event: %+v", left)
	}
	if kept, _ := st.ListApprovals(ctx, "beta", "e1"); len(kept) != 1 {
		t.Fatal("another tenant's approvals must survive")
	}
	if err := st.PurgeTenantData(ctx, "beta"); err != nil {
		t.Fatal(err)
	}
	if left, _ := st.ListApprovals(ctx, "beta", "e1"); len(left) != 0 {
		t.Fatalf("a tenant purge must remove approvals: %+v", left)
	}
}
