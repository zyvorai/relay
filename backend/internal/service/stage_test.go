// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

// A notification that completes after the operator has already approved (and the action
// has run) must not drag the event back to awaiting_ack.
func TestLateNotificationDoesNotMoveAnEventBackwards(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewMock()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	now := time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t1", Name: "p", EventTypes: []string{"irrigation.required"}, InitialChannels: []string{"fcm"},
		AckRequired: true, AckTimeoutSeconds: 600, RequireApproval: true, MaxAttempts: 3, Enabled: true, CreatedAt: now, UpdatedAt: now})
	out, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "late",
		Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}})
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now) // publish → schedules the notify job, which has not run yet

	// The operator approves before the notification job gets to run.
	if _, _, err := s.Ack(ctx, "t1", out.ID, "operator", "approve", ""); err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now) // notify_initial and execute_action are both due now

	cur, _ := st.GetEvent(ctx, "t1", out.ID)
	switch cur.State {
	case domain.StateAwaitingAck, domain.StateNotifying, domain.StateAccepted:
		t.Fatalf("event went back to %s after it had been approved and acted on", cur.State)
	}
	if len(exec.Seen) != 1 {
		t.Fatalf("the approved action should have run once, ran %d times", len(exec.Seen))
	}
}

func TestNotifyStageMovesNeverGoBackwards(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	for _, to := range []string{domain.StateNotifying, domain.StateAwaitingAck} {
		for state, want := range map[string]string{
			domain.StateAccepted: to, domain.StateNotifying: to, domain.StateAwaitingAck: to,
			domain.StateAcknowledged: domain.StateAcknowledged, domain.StateActionPending: domain.StateActionPending,
			domain.StateActionExecuted: domain.StateActionExecuted, domain.StateVerifying: domain.StateVerifying,
			domain.StateEscalated: domain.StateEscalated, domain.StateCompensating: domain.StateCompensating,
			domain.StateVerified: domain.StateVerified, domain.StateFailed: domain.StateFailed,
		} {
			id := "e-" + to + "-" + state
			e := domain.Event{ID: id, TenantID: "t1", Type: "x", State: domain.StateAccepted, IdempotencyKey: id, OccurredAt: now, AcceptedAt: now, UpdatedAt: now}
			_, _, _ = st.CreateEvent(ctx, e, domain.Job{ID: "j-" + id, TenantID: "t1", EventID: id, Kind: "publish_event", RunAt: now, CreatedAt: now, UpdatedAt: now},
				domain.AuditEntry{TenantID: "t1", EventID: id, At: now, Kind: "accepted", State: "accepted"})
			_ = st.UpdateEventState(ctx, "t1", id, state, now)
			s.moveWithinNotifyStage(ctx, "t1", id, to)
			if got, _ := st.GetEvent(ctx, "t1", id); got.State != want {
				t.Errorf("%s from %s: got %s, want %s", to, state, got.State, want)
			}
		}
	}
}

func TestEnterAwaitingAckOnlyMovesEventsStillInTheNotificationStage(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	for state, want := range map[string]string{
		domain.StateAccepted:       domain.StateAwaitingAck,
		domain.StateNotifying:      domain.StateAwaitingAck,
		domain.StateAwaitingAck:    domain.StateAwaitingAck,
		domain.StateAcknowledged:   domain.StateAcknowledged,
		domain.StateActionExecuted: domain.StateActionExecuted,
		domain.StateVerifying:      domain.StateVerifying,
		domain.StateEscalated:      domain.StateEscalated,
		domain.StateCompensating:   domain.StateCompensating,
	} {
		id := "e-" + state
		e := domain.Event{ID: id, TenantID: "t1", Type: "x", State: domain.StateAccepted, IdempotencyKey: id, OccurredAt: now, AcceptedAt: now, UpdatedAt: now}
		_, _, _ = st.CreateEvent(ctx, e, domain.Job{ID: "j-" + id, TenantID: "t1", EventID: id, Kind: "publish_event", RunAt: now, CreatedAt: now, UpdatedAt: now},
			domain.AuditEntry{TenantID: "t1", EventID: id, At: now, Kind: "accepted", State: "accepted"})
		_ = st.UpdateEventState(ctx, "t1", id, state, now)
		s.enterAwaitingAck(ctx, "t1", id)
		if got, _ := st.GetEvent(ctx, "t1", id); got.State != want {
			t.Errorf("from %s: got %s, want %s", state, got.State, want)
		}
	}
}
