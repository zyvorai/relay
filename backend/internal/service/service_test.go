// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/forge"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func runDue(t *testing.T, ctx context.Context, s *Service, st *memory.Store, now time.Time) {
	t.Helper()
	jobs, err := st.ClaimDueJobs(ctx, now, nil, 50, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if err := s.ProcessJob(ctx, j); err != nil {
			t.Fatalf("job %s: %v", j.Kind, err)
		}
		if err := st.CompleteJob(ctx, j.TenantID, j.ID); err != nil {
			t.Fatal(err)
		}
	}
}
func TestCriticalEventToVerifiedAction(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	router := notify.NewRouter(notify.NewMock("fcm"), notify.NewMock("sms"), notify.NewMock("email"))
	exec := action.NewMock()
	s := New(st, router, bus.MockPublisher{}, exec, "events")
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	p := domain.Policy{ID: "p1", TenantID: "t1", Name: "critical", EventTypes: []string{"irrigation.required"}, Severities: []string{"critical"}, InitialChannels: []string{"fcm"}, AckRequired: true, AckTimeoutSeconds: 30, RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 30, MaxAttempts: 4, Enabled: true, CreatedAt: now, UpdatedAt: now}
	if err := st.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	e := domain.Event{TenantID: "t1", Type: "irrigation.required", Source: "farm", Severity: "critical", IdempotencyKey: "e1", Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}}, "verification_delay_seconds": 3}}
	out, created, err := s.AcceptEvent(ctx, e)
	if err != nil || !created {
		t.Fatalf("accept %v created=%v", err, created)
	}
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	cur, _ := st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateAwaitingAck {
		t.Fatalf("want awaiting_ack got %s", cur.State)
	}
	if _, created, err := s.Ack(ctx, "t1", out.ID, "operator", "approve", ""); err != nil || !created {
		t.Fatalf("ack %v", err)
	}
	runDue(t, ctx, s, st, now)
	cur, _ = st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateVerifying {
		t.Fatalf("want verifying got %s", cur.State)
	}
	now = now.Add(4 * time.Second)
	runDue(t, ctx, s, st, now)
	cur, _ = st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateVerified {
		t.Fatalf("want verified got %s", cur.State)
	}
	if len(exec.Seen) != 1 {
		t.Fatalf("expected exactly one controller side effect, got %d", len(exec.Seen))
	}
	tl, _ := st.Timeline(ctx, "t1", out.ID)
	if len(tl) < 6 {
		t.Fatalf("expected audit trail, got %d", len(tl))
	}
}
func TestEventIdempotency(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "all", EventTypes: []string{"*"}, Severities: []string{"*"}, InitialChannels: []string{"fcm"}, Enabled: true, CreatedAt: now, UpdatedAt: now})
	e := domain.Event{TenantID: "t", Type: "x", Severity: "info", IdempotencyKey: "same"}
	a, c1, err := s.AcceptEvent(ctx, e)
	if err != nil || !c1 {
		t.Fatal(err)
	}
	b, c2, err := s.AcceptEvent(ctx, e)
	if err != nil || c2 {
		t.Fatalf("duplicate result c2=%v err=%v", c2, err)
	}
	if a.ID != b.ID {
		t.Fatalf("duplicate created new event %s %s", a.ID, b.ID)
	}
	d, _ := st.Dashboard(ctx, "t")
	if d.DuplicateSuppressed != 1 {
		t.Fatalf("duplicate counter=%d", d.DuplicateSuppressed)
	}
}

func TestEscalationReachesEscalated(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm"), notify.NewMock("sms")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	p := domain.Policy{
		ID: "p1", TenantID: "t1", Name: "crit", EventTypes: []string{"irrigation.required"}, Severities: []string{"critical"},
		InitialChannels: []string{"fcm"}, AckRequired: true, AckTimeoutSeconds: 1,
		Escalations: []domain.EscalationStep{{AfterSeconds: 1, Channel: "sms", Template: "esc"}},
		Enabled:     true, CreatedAt: now, UpdatedAt: now,
	}
	_ = st.PutPolicy(ctx, p)
	out, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "esc1", Data: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now) // publish
	runDue(t, ctx, s, st, now) // notify → awaiting_ack + ack_timeout
	now = now.Add(2 * time.Second)
	s.Now = func() time.Time { return now }
	runDue(t, ctx, s, st, now) // ack_timeout → sms + escalated
	cur, _ := st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateEscalated {
		t.Fatalf("want escalated got %s", cur.State)
	}
}

func TestRejectAckMarksFailed(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "c", EventTypes: []string{"*"}, Severities: []string{"*"}, InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, Enabled: true, CreatedAt: now, UpdatedAt: now})
	out, _, _ := s.AcceptEvent(ctx, domain.Event{TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "rej1", Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "x"}}})
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	if _, _, err := s.Ack(ctx, "t", out.ID, "op", "reject", "no"); err != nil {
		t.Fatal(err)
	}
	cur, _ := st.GetEvent(ctx, "t", out.ID)
	if cur.State != domain.StateFailed {
		t.Fatalf("want failed got %s", cur.State)
	}
	acts, _ := st.ListActions(ctx, "t", 10)
	if len(acts) != 0 {
		t.Fatalf("reject should not create actions, got %d", len(acts))
	}
}

func TestAdvisoryDoesNotBacklogAck(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "adv", EventTypes: []string{"crop.advisory"}, Severities: []string{"info"}, InitialChannels: []string{"fcm"}, AckRequired: false, Enabled: true, CreatedAt: now, UpdatedAt: now})
	out, _, _ := s.AcceptEvent(ctx, domain.Event{TenantID: "t", Type: "crop.advisory", Severity: "info", IdempotencyKey: "adv1"})
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	cur, _ := st.GetEvent(ctx, "t", out.ID)
	if cur.State == domain.StateAwaitingAck {
		t.Fatal("advisory must not sit in awaiting_ack")
	}
	d, _ := st.Dashboard(ctx, "t")
	if d.AwaitingAck != 0 {
		t.Fatalf("awaiting_ack backlog=%d", d.AwaitingAck)
	}
}

func TestOutboxDrainPublishes(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	pub := bus.MockPublisher{}
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), pub, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "all", EventTypes: []string{"*"}, Severities: []string{"*"}, InitialChannels: []string{"fcm"}, Enabled: true, CreatedAt: now, UpdatedAt: now})
	_, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "t", Type: "x", Severity: "info", IdempotencyKey: "ob1"})
	if err != nil {
		t.Fatal(err)
	}
	pending, _ := st.ClaimOutbox(ctx, now, 10)
	if len(pending) != 1 {
		t.Fatalf("want 1 outbox got %d", len(pending))
	}
	// Reset status so drain can claim again (ClaimOutbox marks claiming).
	_ = st.EnqueueOutbox(ctx, domain.OutboxMessage{TenantID: "t", ID: "obx_manual", EventID: "e", Topic: "events", Payload: []byte(`{}`), Status: "pending", CreatedAt: now})
	s.drainOutbox(ctx)
	again, _ := st.ClaimOutbox(ctx, now, 10)
	for _, m := range again {
		if m.ID == "obx_manual" && m.Status == "pending" {
			t.Fatal("outbox not drained")
		}
	}
}

func TestAcceptAutoCorrelation(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "all", EventTypes: []string{"*"}, Severities: []string{"*"}, InitialChannels: []string{"fcm"}, Enabled: true, CreatedAt: now, UpdatedAt: now})
	out, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "t", Type: "x", Severity: "info", IdempotencyKey: "corr1"})
	if err != nil {
		t.Fatal(err)
	}
	if out.CorrelationID == "" {
		t.Fatal("expected auto correlation_id")
	}
	with, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "t", Type: "x", Severity: "info", IdempotencyKey: "corr2", CorrelationID: "client-corr"})
	if err != nil {
		t.Fatal(err)
	}
	if with.CorrelationID != "client-corr" {
		t.Fatalf("want client-corr got %s", with.CorrelationID)
	}
}

type failPub struct{ n int }

func (f *failPub) Publish(_ context.Context, _ string, _ bus.Message) (string, error) {
	f.n++
	return "", errors.New("bus down")
}
func (f *failPub) Health(_ context.Context) domain.ProviderHealth {
	return domain.ProviderHealth{ID: "fail", Type: "event_bus", State: "down", CheckedAt: time.Now().UTC()}
}

func TestOutboxRetryOnPublishFailure(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	pub := &failPub{}
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), pub, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.EnqueueOutbox(ctx, domain.OutboxMessage{TenantID: "t", ID: "obx1", EventID: "e", Topic: "events", Payload: []byte(`{}`), Status: "pending", CreatedAt: now})
	s.drainOutbox(ctx)
	o, _ := st.ClaimOutbox(ctx, now, 10)
	// should be pending with next_attempt_at in future — claim with now should skip
	if len(o) != 0 {
		t.Fatalf("expected backoff gate, got %d", len(o))
	}
	later := now.Add(5 * time.Second)
	claimed, _ := st.ClaimOutbox(ctx, later, 10)
	if len(claimed) != 1 || claimed[0].Attempts < 1 {
		t.Fatalf("want retried outbox with attempts>=1 got %+v", claimed)
	}
}

func TestDLQReplayResolve(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	j := domain.Job{ID: "job_dlq", TenantID: "t", EventID: "e", Kind: "notify_initial", RunAt: now, Max: 1, Status: "pending", CreatedAt: now, UpdatedAt: now}
	_ = st.ScheduleJob(ctx, j)
	_ = st.DeadLetterJob(ctx, "t", "job_dlq", "boom")
	items, err := s.ListDLQ(ctx, "t", 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("dlq list: %v %+v", err, items)
	}
	if err := s.ResolveDLQ(ctx, "t", "job_dlq"); err != nil {
		t.Fatal(err)
	}
	items, _ = s.ListDLQ(ctx, "t", 10)
	if len(items) != 0 {
		t.Fatal("resolved should leave dlq")
	}
	_ = st.DeadLetterJob(ctx, "t", "job_dlq", "boom2")
	// DeadLetter on resolved job - need to re-dlq. Status was resolved; DeadLetterJob still sets dlq.
	if err := s.ReplayDLQ(ctx, "t", "job_dlq"); err != nil {
		t.Fatal(err)
	}
}

func TestForgeDecisionApprovedThenAct(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewMock()
	mock := forge.NewMock()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	s.SetDecisionsForTenant("t1", mock)
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	p := domain.Policy{
		ID: "p1", TenantID: "t1", Name: "critical", EventTypes: []string{"irrigation.required"}, Severities: []string{"critical"},
		InitialChannels: []string{"fcm"}, AckRequired: true, AckTimeoutSeconds: 30, RequireApproval: true,
		DecisionBackend: domain.DecisionBackendForge, VerifyAction: true, VerificationTTLSeconds: 30, MaxAttempts: 4, Enabled: true,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	out, _, err := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t1", Type: "irrigation.required", Source: "farm", Severity: "critical", IdempotencyKey: "forge1",
		Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}}, "verification_delay_seconds": 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	if _, _, err := s.Ack(ctx, "t1", out.ID, "operator", "approve", ""); err != nil {
		t.Fatal(err)
	}
	cur, _ := st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateAwaitingDecision {
		t.Fatalf("want awaiting_decision got %s", cur.State)
	}
	if cur.ForgeDecisionID() == "" {
		t.Fatal("expected forge_decision_record_id")
	}
	if len(exec.Seen) != 0 {
		t.Fatalf("must not act before freeze, got %d", len(exec.Seen))
	}
	// Idempotent create key
	key := "revati/t1/" + out.ID + "/approve"
	if len(mock.Creates) != 1 || mock.Creates[0].ClientRequestID != key {
		t.Fatalf("create request %+v", mock.Creates)
	}
	mock.Freeze(cur.ForgeDecisionID(), "Approved")
	now = now.Add(3 * time.Second)
	s.Now = func() time.Time { return now }
	runDue(t, ctx, s, st, now) // poll → create action
	runDue(t, ctx, s, st, now) // execute
	if len(exec.Seen) != 1 {
		t.Fatalf("want one act after Approved, got %d", len(exec.Seen))
	}
}

func TestForgeDecisionRejectedNoAct(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewMock()
	mock := forge.NewMock()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	s.SetDecisionsForTenant("t", mock)
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{
		ID: "p", TenantID: "t", Name: "c", EventTypes: []string{"*"}, Severities: []string{"*"},
		InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, DecisionBackend: domain.DecisionBackendForge,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	})
	out, _, _ := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "forge-rej",
		Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "x"}},
	})
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	if _, _, err := s.Ack(ctx, "t", out.ID, "op", "approve", ""); err != nil {
		t.Fatal(err)
	}
	cur, _ := st.GetEvent(ctx, "t", out.ID)
	mock.Freeze(cur.ForgeDecisionID(), "Rejected")
	now = now.Add(3 * time.Second)
	s.Now = func() time.Time { return now }
	runDue(t, ctx, s, st, now)
	cur, _ = st.GetEvent(ctx, "t", out.ID)
	if cur.State != domain.StateFailed {
		t.Fatalf("want failed got %s", cur.State)
	}
	if len(exec.Seen) != 0 {
		t.Fatalf("reject must not act, got %d", len(exec.Seen))
	}
}

func TestForgeDecisionFailClosedWhenUnconfigured(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewMock()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	// Decisions intentionally nil
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{
		ID: "p", TenantID: "t", Name: "c", EventTypes: []string{"*"}, Severities: []string{"*"},
		InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, DecisionBackend: domain.DecisionBackendForge,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	})
	out, _, _ := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "forge-down",
		Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "x"}},
	})
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	_, _, err := s.Ack(ctx, "t", out.ID, "op", "approve", "")
	if err == nil {
		t.Fatal("expected fail-closed error when Forge unset")
	}
	if len(exec.Seen) != 0 {
		t.Fatal("must not act when Forge unconfigured")
	}
	cur, _ := st.GetEvent(ctx, "t", out.ID)
	if cur.State != domain.StateFailed {
		t.Fatalf("want failed after forge misconfig, got %s", cur.State)
	}
}

func TestForgeCreateErrorNoAct(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewMock()
	mock := forge.NewMock()
	mock.FailCreate = errors.New("forge down")
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	s.SetDecisionsForTenant("t", mock)
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{
		ID: "p", TenantID: "t", Name: "c", EventTypes: []string{"*"}, Severities: []string{"*"},
		InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, DecisionBackend: domain.DecisionBackendForge,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	})
	out, _, _ := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "forge-err",
		Data: map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "x"}},
	})
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	_, _, err := s.Ack(ctx, "t", out.ID, "op", "approve", "")
	if err == nil {
		t.Fatal("expected create error")
	}
	if len(exec.Seen) != 0 {
		t.Fatal("must not act when Forge create fails")
	}
}

func TestAutoVerifyProbeOK(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"state": "irrigating", "zone": "A4"})
	}))
	t.Cleanup(srv.Close)
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	s.VerifyHTTP = srv.Client()
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{
		ID: "p", TenantID: "t", Name: "c", EventTypes: []string{"*"}, Severities: []string{"*"},
		InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, VerifyAction: true,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	})
	out, _, err := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "probe-ok",
		Data: map[string]any{
			"recommended_action":         map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}},
			"verification_delay_seconds": 1,
			"verification_probe": map[string]any{
				"url": srv.URL, "json_path": "$.state", "expect": "irrigating",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	if _, _, err := s.Ack(ctx, "t", out.ID, "op", "approve", ""); err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now)
	now = now.Add(2 * time.Second)
	runDue(t, ctx, s, st, now)
	cur, _ := st.GetEvent(ctx, "t", out.ID)
	if cur.State != domain.StateVerified {
		t.Fatalf("want verified got %s", cur.State)
	}
}

func TestAutoVerifyProbeFailRetries(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	s.VerifyHTTP = srv.Client()
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	e := domain.Event{
		ID: "e1", TenantID: "t", Type: "x", Severity: "critical", State: domain.StateVerifying,
		IdempotencyKey: "pf", Data: map[string]any{"verification_probe": map[string]any{"url": srv.URL}},
		UpdatedAt: now, AcceptedAt: now, OccurredAt: now,
	}
	j0 := domain.Job{ID: "seed", TenantID: "t", EventID: "e1", Kind: "noop", Status: "done", CreatedAt: now, UpdatedAt: now}
	if _, _, err := st.CreateEvent(ctx, e, j0, domain.AuditEntry{TenantID: "t", EventID: "e1", At: now, Kind: "event", State: string(domain.StateVerifying)}); err != nil {
		t.Fatal(err)
	}
	j := domain.Job{
		ID: "job1", TenantID: "t", EventID: "e1", Kind: "auto_verify", Status: "pending",
		Payload: map[string]any{"action_id": "a1"}, Max: 3, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.ProcessJob(ctx, j); err == nil {
		t.Fatal("expected probe failure")
	}
	cur, _ := st.GetEvent(ctx, "t", "e1")
	if cur.State == domain.StateVerified {
		t.Fatal("must not verify on probe failure")
	}
}

func TestPerChannelNotifyIsolatesFailure(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	router := notify.NewRouter(notify.NewMock("fcm"), notify.NewMock("sms"))
	s := New(st, router, bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{
		ID: "p", TenantID: "t", Name: "multi", EventTypes: []string{"*"}, Severities: []string{"*"},
		InitialChannels: []string{"fcm", "sms"}, AckRequired: true, AckTimeoutSeconds: 30,
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	})
	out, _, err := s.AcceptEvent(ctx, domain.Event{
		TenantID: "t", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "ch-iso",
		Data: map[string]any{"force_sms_failure": true, "recipient": "demo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now) // publish_event → schedules per-channel notify + ack_timeout
	// Process jobs individually so fcm can succeed even if sms fails in another claim.
	jobs, err := st.ClaimDueJobs(ctx, now, []string{"notify_initial"}, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	var fcmOK, smsFail bool
	for _, j := range jobs {
		err := s.ProcessJob(ctx, j)
		ch := ""
		if j.Payload != nil {
			if v, ok := j.Payload["channel"].(string); ok {
				ch = v
			}
		}
		if ch == "fcm" {
			if err != nil {
				t.Fatalf("fcm should succeed: %v", err)
			}
			_ = st.CompleteJob(ctx, j.TenantID, j.ID)
			fcmOK = true
		}
		if ch == "sms" {
			if err == nil {
				t.Fatal("sms expected to fail")
			}
			_ = st.RetryJob(ctx, j.TenantID, j.ID, now.Add(time.Second), err.Error())
			smsFail = true
		}
	}
	if !fcmOK || !smsFail {
		t.Fatalf("fcmOK=%v smsFail=%v jobs=%d", fcmOK, smsFail, len(jobs))
	}
	notifs, _ := st.ListNotifications(ctx, "t", out.ID)
	var fcmAccepted bool
	for _, n := range notifs {
		if n.Channel == "fcm" && n.State != "failed" {
			fcmAccepted = true
		}
	}
	if !fcmAccepted {
		t.Fatalf("expected fcm notification accepted, got %#v", notifs)
	}
}

func TestNotifyPriorityCriticalBeforeBulk(t *testing.T) {
	crit := notifyRunAt(time.Unix(0, 0).UTC(), "critical")
	bulk := notifyRunAt(time.Unix(0, 0).UTC(), "info")
	if !crit.Before(bulk) {
		t.Fatalf("critical run_at %s should be before bulk %s", crit, bulk)
	}
}

func TestAutoVerifyDemoWhenProbeUnset(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	e := domain.Event{
		ID: "e1", TenantID: "t", Type: "x", Severity: "critical", State: domain.StateVerifying,
		IdempotencyKey: "demo", Data: map[string]any{}, UpdatedAt: now, AcceptedAt: now, OccurredAt: now,
	}
	j0 := domain.Job{ID: "seed", TenantID: "t", EventID: "e1", Kind: "noop", Status: "done", CreatedAt: now, UpdatedAt: now}
	if _, _, err := st.CreateEvent(ctx, e, j0, domain.AuditEntry{TenantID: "t", EventID: "e1", At: now, Kind: "event", State: string(domain.StateVerifying)}); err != nil {
		t.Fatal(err)
	}
	j := domain.Job{ID: "j", TenantID: "t", EventID: "e1", Kind: "auto_verify", Payload: map[string]any{"action_id": "a"}, Status: "pending"}
	if err := s.ProcessJob(ctx, j); err != nil {
		t.Fatal(err)
	}
	cur, _ := st.GetEvent(ctx, "t", "e1")
	if cur.State != domain.StateVerified {
		t.Fatalf("want verified got %s", cur.State)
	}
}
