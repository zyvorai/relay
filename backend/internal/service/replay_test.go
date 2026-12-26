// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func replaySetup(t *testing.T) (*Service, *memory.Store, domain.Event) {
	t.Helper()
	s, st := newPayloadSvc(t)
	putSchemaPolicy(t, st, nil, time.Now())
	e, _, err := s.AcceptEvent(context.Background(), ev("orig", map[string]any{"zone": "A4"}))
	if err != nil {
		t.Fatal(err)
	}
	return s, st, e
}

func pendingNotifyJobs(st *memory.Store, s *Service) []domain.Job {
	jobs, _ := st.ClaimDueJobs(context.Background(), s.Now().Add(time.Hour), []string{"notify_initial"}, 50, time.Minute)
	return jobs
}

func TestReplayNeedsReasonAndKnownStage(t *testing.T) {
	s, _, e := replaySetup(t)
	for _, c := range []struct{ stage, reason string }{{"notify", ""}, {"notify", "   "}, {"bogus", "x"}, {"act", "x"}} {
		if _, err := s.ReplayEvent(context.Background(), "acme", e.ID, c.stage, c.reason, "alice"); !errors.Is(err, ErrReplayRefused) {
			t.Errorf("%+v: %v", c, err)
		}
	}
	long := make([]byte, 501)
	for i := range long {
		long[i] = 'x'
	}
	if _, err := s.ReplayEvent(context.Background(), "acme", e.ID, "notify", string(long), "a"); !errors.Is(err, ErrReplayRefused) {
		t.Fatal("overlong reason accepted")
	}
	if _, err := s.ReplayEvent(context.Background(), "acme", "nope", "notify", "x", "a"); err == nil || errors.Is(err, ErrReplayRefused) {
		t.Fatalf("unknown event should be not-found, got %v", err)
	}
}

func TestReplayNotifySendsAgainWithoutTouchingState(t *testing.T) {
	s, st, e := replaySetup(t)
	ctx := context.Background()
	// Run the original publish so the original notification exists and the event is waiting for an ack.
	jobs, _ := st.ClaimDueJobs(ctx, s.Now().Add(time.Hour), []string{"publish_event"}, 10, time.Minute)
	for _, j := range jobs {
		if err := s.ProcessJob(ctx, j); err != nil {
			t.Fatal(err)
		}
		_ = st.CompleteJob(ctx, j.TenantID, j.ID)
	}
	for _, j := range pendingNotifyJobs(st, s) {
		if err := s.ProcessJob(ctx, j); err != nil {
			t.Fatal(err)
		}
		_ = st.CompleteJob(ctx, j.TenantID, j.ID)
	}
	before, _ := st.GetEvent(ctx, "acme", e.ID)
	ns1, _ := st.ListNotifications(ctx, "acme", e.ID)

	res, err := s.ReplayEvent(ctx, "acme", e.ID, ReplayNotify, "operator never got the page", "alice")
	if err != nil || len(res.Notified) == 0 {
		t.Fatalf("%v %+v", err, res)
	}
	replay := pendingNotifyJobs(st, s)
	if len(replay) != len(res.Notified) {
		t.Fatalf("want %d replay jobs, got %d", len(res.Notified), len(replay))
	}
	for _, j := range replay {
		if err := s.ProcessJob(ctx, j); err != nil {
			t.Fatal(err)
		}
	}
	ns2, _ := st.ListNotifications(ctx, "acme", e.ID)
	if len(ns2) != len(ns1)+len(replay) {
		t.Fatalf("replay must send a new notification, not be deduped: %d -> %d", len(ns1), len(ns2))
	}
	after, _ := st.GetEvent(ctx, "acme", e.ID)
	if after.State != before.State {
		t.Fatalf("state changed %s -> %s", before.State, after.State)
	}
	// No second ack timer was queued by the replay.
	timers, _ := st.ClaimDueJobs(ctx, s.Now().Add(24*time.Hour), []string{"ack_timeout"}, 10, time.Minute)
	if len(timers) > 1 {
		t.Fatalf("replay queued an extra ack_timeout: %d", len(timers))
	}
	tl, _ := st.Timeline(ctx, "acme", e.ID)
	found := false
	for _, a := range tl {
		if a.Kind == "replay" && a.State == "notify" && a.Actor == "alice" {
			found = true
		}
	}
	if !found {
		t.Fatal("replay is not in the audit trail with its actor")
	}
}

func TestRestartRefusedWhileInFlightAllowedOnceFinished(t *testing.T) {
	s, st, e := replaySetup(t)
	ctx := context.Background()
	if _, err := s.ReplayEvent(ctx, "acme", e.ID, ReplayRestart, "again", "alice"); !errors.Is(err, ErrReplayRefused) {
		t.Fatalf("in-flight restart must be refused: %v", err)
	}
	_ = st.UpdateEventState(ctx, "acme", e.ID, domain.StateFailed, s.Now())
	s.Now = func() time.Time { return time.Now().UTC().Add(5 * time.Second) } // distinct idempotency second
	res, err := s.ReplayEvent(ctx, "acme", e.ID, ReplayRestart, "fixed the controller", "alice")
	if err != nil || res.NewEvent == nil {
		t.Fatalf("%v %+v", err, res)
	}
	n := res.NewEvent
	if n.ID == e.ID || n.State != domain.StateAccepted || n.CorrelationID != e.CorrelationID {
		t.Fatalf("new event wrong: %+v", n)
	}
	if n.Data["replayed_from"] != e.ID || n.Data["replay_reason"] != "fixed the controller" || n.Data["zone"] != "A4" || n.Tags["replayed_from"] != e.ID {
		t.Fatalf("lineage/data not carried: %+v %+v", n.Data, n.Tags)
	}
	orig, _ := st.GetEvent(ctx, "acme", e.ID)
	if orig.State != domain.StateFailed {
		t.Fatal("restart must not change the original")
	}
	// The same restart in the same second is the same event, not a second incident.
	again, err := s.ReplayEvent(ctx, "acme", e.ID, ReplayRestart, "fixed the controller", "alice")
	if err != nil || again.NewEvent == nil || again.NewEvent.ID != n.ID || !again.Duplicate {
		t.Fatalf("double submit created a second event: %v %+v", err, again)
	}
}

func TestRestartIsGatedByThePayloadSchema(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	putSchemaPolicy(t, st, zoneSchema, time.Now())
	e, _, err := s.AcceptEvent(ctx, ev("ok", map[string]any{"zone": "A4"}))
	if err != nil {
		t.Fatal(err)
	}
	_ = st.UpdateEventState(ctx, "acme", e.ID, domain.StateVerified, s.Now())
	// The policy got stricter after the original ran.
	putSchemaPolicy(t, st, map[string]any{"type": "object", "required": []any{"zone", "operator_badge"}}, time.Now())
	if _, err := s.ReplayEvent(ctx, "acme", e.ID, ReplayRestart, "retry", "alice"); err == nil || errors.Is(err, ErrReplayRefused) {
		t.Fatalf("a restart must be validated like any event, got %v", err)
	}
}
