// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package reliability

import (
	"context"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func runDue(t *testing.T, ctx context.Context, s *service.Service, st *memory.Store, now time.Time) {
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

func TestIdempotency100x(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	s := service.New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p", TenantID: "t", Name: "all", EventTypes: []string{"*"}, Severities: []string{"*"}, InitialChannels: []string{"fcm"}, Enabled: true, CreatedAt: now, UpdatedAt: now})
	e := domain.Event{TenantID: "t", Type: "crop.advisory", Source: "matrix", Severity: "info", IdempotencyKey: "matrix-100", Data: map[string]any{"recipient": "x"}}
	first, created, err := s.AcceptEvent(ctx, e)
	if err != nil || !created {
		t.Fatalf("first accept: %v created=%v", err, created)
	}
	for i := 0; i < 100; i++ {
		out, dupCreated, err := s.AcceptEvent(ctx, e)
		if err != nil {
			t.Fatal(err)
		}
		if dupCreated {
			t.Fatalf("duplicate attempt %d returned created=true", i)
		}
		if out.ID != first.ID {
			t.Fatalf("duplicate attempt %d changed id", i)
		}
	}
}

func TestLeaseReclaim(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	j := domain.Job{TenantID: "t", ID: "j1", EventID: "e1", Kind: "notify", RunAt: now, Max: 5, Status: "pending", CreatedAt: now, UpdatedAt: now}
	if err := st.ScheduleJob(ctx, j); err != nil {
		t.Fatal(err)
	}
	claimed, err := st.ClaimDueJobs(ctx, now, nil, 10, time.Minute)
	if err != nil || len(claimed) != 1 {
		t.Fatalf("claim: %d jobs err=%v", len(claimed), err)
	}
	again, err := st.ClaimDueJobs(ctx, now.Add(30*time.Second), nil, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(again) != 0 {
		t.Fatalf("expected leased job to be hidden, got %d", len(again))
	}
	reclaimed, err := st.ClaimDueJobs(ctx, now.Add(2*time.Minute), nil, 10, time.Minute)
	if err != nil || len(reclaimed) != 1 {
		t.Fatalf("expected reclaim after lease expiry, got %d err=%v", len(reclaimed), err)
	}
}

func TestVerificationFailureNeverVerified(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	router := notify.NewRouter(notify.NewMock("fcm"))
	exec := action.NewMock()
	s := service.New(st, router, bus.MockPublisher{}, exec, "events")
	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	_ = st.PutPolicy(ctx, domain.Policy{ID: "p1", TenantID: "t1", Name: "critical", EventTypes: []string{"irrigation.required"}, Severities: []string{"critical"}, InitialChannels: []string{"fcm"}, AckRequired: true, RequireApproval: true, VerifyAction: true, VerificationTTLSeconds: 30, Enabled: true, CreatedAt: now, UpdatedAt: now})
	e := domain.Event{TenantID: "t1", Type: "irrigation.required", Source: "matrix", Severity: "critical", IdempotencyKey: "vf1", Data: map[string]any{
		"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}},
		"verification_fail":  true,
	}}
	out, _, err := s.AcceptEvent(ctx, e)
	if err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now)
	runDue(t, ctx, s, st, now)
	if _, _, err := s.Ack(ctx, "t1", out.ID, "operator", "approve", ""); err != nil {
		t.Fatal(err)
	}
	runDue(t, ctx, s, st, now)
	cur, _ := st.GetEvent(ctx, "t1", out.ID)
	if cur.State != domain.StateVerifying {
		t.Fatalf("want verifying got %s", cur.State)
	}
	jobs, err := st.ClaimDueJobs(ctx, now.Add(10*time.Second), nil, 50, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range jobs {
		if j.Kind != "auto_verify" {
			continue
		}
		if err := s.ProcessJob(ctx, j); err == nil {
			t.Fatal("expected verification failure error")
		}
	}
	cur, _ = st.GetEvent(ctx, "t1", out.ID)
	if cur.State == domain.StateVerified {
		t.Fatal("verification_fail must not reach verified")
	}
}

func TestActionIdempotencyOnRetry(t *testing.T) {
	ctx := context.Background()
	st := memory.New()
	exec := action.NewIdempotent(action.NewMock())
	s := service.New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, exec, "events")
	now := time.Now().UTC()
	s.Now = func() time.Time { return now }
	a := domain.ActionIntent{TenantID: "t", EventID: "e1", Target: "farm-controller", Command: "irrigation.start", IdempotencyKey: "act-1", Payload: map[string]any{"zone": "A4"}}
	first, created, err := s.CreateAction(ctx, a)
	if err != nil || !created {
		t.Fatalf("create: %v created=%v", err, created)
	}
	second, created2, err := s.CreateAction(ctx, a)
	if err != nil || created2 {
		t.Fatalf("duplicate action: %v created=%v", err, created2)
	}
	if second.ID != first.ID {
		t.Fatalf("action id changed on retry")
	}
}
