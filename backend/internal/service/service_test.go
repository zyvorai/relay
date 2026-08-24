package service

import (
	"context"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/action"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/bus"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/domain"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/notify"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store/memory"
	"testing"
	"time"
)

func runDue(t *testing.T, ctx context.Context, s *Service, st *memory.Store, now time.Time) {
	t.Helper()
	jobs, err := st.ClaimDueJobs(ctx, now, 50, time.Minute)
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
