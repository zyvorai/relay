// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

// compEnv drives one critical event through accept → ack → forward action, with a
// policy that may carry a compensation.
type compEnv struct {
	t     *testing.T
	ctx   context.Context
	s     *Service
	st    *memory.Store
	exec  *action.Mock
	now   time.Time
	event domain.Event
}

func newCompEnv(t *testing.T, comp *domain.Compensation, verifyAction bool, eventData map[string]any) *compEnv {
	t.Helper()
	return newCompEnvPolicy(t, comp, verifyAction, eventData, nil)
}

// newCompEnvPolicy is newCompEnv with a hook to adjust the policy before it is stored.
func newCompEnvPolicy(t *testing.T, comp *domain.Compensation, verifyAction bool, eventData map[string]any, mutate func(*domain.Policy)) *compEnv {
	t.Helper()
	e := &compEnv{t: t, ctx: context.Background(), st: memory.New(), exec: action.NewMock(), now: time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)}
	e.s = New(e.st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, e.exec, "events")
	e.s.Now = func() time.Time { return e.now }
	p := domain.Policy{ID: "p1", TenantID: "t1", Name: "irrigation", EventTypes: []string{"irrigation.required"}, Severities: []string{"critical"},
		InitialChannels: []string{"fcm"}, AckRequired: true, AckTimeoutSeconds: 30, RequireApproval: true, VerifyAction: verifyAction,
		MaxAttempts: 4, Enabled: true, Compensation: comp, CreatedAt: e.now, UpdatedAt: e.now}
	if mutate != nil {
		mutate(&p)
	}
	if err := e.st.PutPolicy(e.ctx, p); err != nil {
		t.Fatal(err)
	}
	data := map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}}}
	for k, v := range eventData {
		data[k] = v
	}
	out, _, err := e.s.AcceptEvent(e.ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Source: "farm", Severity: "critical", IdempotencyKey: "e1", Data: data})
	if err != nil {
		t.Fatal(err)
	}
	e.event = out
	runDue(t, e.ctx, e.s, e.st, e.now) // publish
	runDue(t, e.ctx, e.s, e.st, e.now) // notify
	if _, _, err := e.s.Ack(e.ctx, "t1", out.ID, "operator", "approve", ""); err != nil {
		t.Fatal(err)
	}
	runDue(t, e.ctx, e.s, e.st, e.now) // execute the forward action
	return e
}

func (e *compEnv) state() string {
	cur, _ := e.st.GetEvent(e.ctx, "t1", e.event.ID)
	return cur.State
}

// batch runs the real worker loop (retries, backoff, dead-lettering) after advancing the clock.
func (e *compEnv) batch(advance time.Duration) {
	e.now = e.now.Add(advance)
	e.s.processJobBatch(e.ctx, nil, 50, time.Minute)
}

func (e *compEnv) actions() (forward, comp []domain.ActionIntent) {
	all, _ := e.st.ListActions(e.ctx, "t1", 100)
	for _, a := range all {
		if a.EventID != e.event.ID {
			continue
		}
		if a.Kind == domain.ActionKindCompensation {
			comp = append(comp, a)
		} else {
			forward = append(forward, a)
		}
	}
	return
}

func (e *compEnv) auditHas(kind, state string) bool {
	tl, _ := e.st.Timeline(e.ctx, "t1", e.event.ID)
	for _, a := range tl {
		if a.Kind == kind && a.State == state {
			return true
		}
	}
	return false
}

var rollback = &domain.Compensation{Command: "irrigation.stop", Payload: map[string]any{"zone": "A4", "reason": "verification failed"}}

func TestFailedVerificationTriggersRollbackExactlyOnce(t *testing.T) {
	e := newCompEnv(t, rollback, false, nil)
	fwd, comp := e.actions()
	if len(fwd) != 1 || len(comp) != 0 || fwd[0].State != "executed" || e.state() != domain.StateActionExecuted {
		t.Fatalf("setup: forward=%+v comp=%d state=%s", fwd, len(comp), e.state())
	}

	if _, err := e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"}); err != nil {
		t.Fatal(err)
	}
	if e.state() != domain.StateCompensating {
		t.Fatalf("want compensating, got %s", e.state())
	}
	_, comp = e.actions()
	if len(comp) != 1 {
		t.Fatalf("want one compensation action, got %d", len(comp))
	}
	c := comp[0]
	if c.Command != "irrigation.stop" || c.Target != "farm-controller" || c.CompensatesActionID != fwd[0].ID || c.IdempotencyKey != "comp/"+fwd[0].ID || c.State != "pending" {
		t.Fatalf("compensation action wrong: %+v", c)
	}
	if c.Payload["zone"] != "A4" {
		t.Fatalf("payload lost: %+v", c.Payload)
	}
	if len(e.exec.Seen) != 1 {
		t.Fatalf("the rollback must not run before its job: %d side effects", len(e.exec.Seen))
	}

	runDue(t, e.ctx, e.s, e.st, e.now)
	if e.state() != domain.StateCompensated {
		t.Fatalf("want compensated, got %s", e.state())
	}
	if len(e.exec.Seen) != 2 {
		t.Fatalf("want forward + rollback = 2 side effects, got %d", len(e.exec.Seen))
	}
	if _, ok := e.exec.Seen["comp/"+fwd[0].ID]; !ok {
		t.Fatalf("gateway never saw the rollback key; saw %v", e.exec.Seen)
	}
	_, comp = e.actions()
	if comp[0].State != "executed" || comp[0].ProviderID == "" {
		t.Fatalf("compensation not recorded as executed: %+v", comp[0])
	}
	if !e.auditHas("compensation", "requested") || !e.auditHas("compensation", "executed") {
		t.Fatal("audit trail is missing the compensation steps")
	}

	// Recording the same failure again must not roll back twice.
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	runDue(t, e.ctx, e.s, e.st, e.now)
	if _, comp = e.actions(); len(comp) != 1 || len(e.exec.Seen) != 2 {
		t.Fatalf("a repeated failure created a second rollback: comp=%d side effects=%d", len(comp), len(e.exec.Seen))
	}

	// A late "verified" cannot undo the rollback.
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "bob", State: "verified"})
	if e.state() != domain.StateCompensated {
		t.Fatalf("a late verified flipped %s", e.state())
	}
}

func TestAutomaticVerificationExhaustionRollsBack(t *testing.T) {
	e := newCompEnv(t, rollback, true, map[string]any{"verification_fail": true, "verification_delay_seconds": 1})
	if e.state() != domain.StateVerifying {
		t.Fatalf("want verifying, got %s", e.state())
	}
	for i := 0; i < 8 && e.state() == domain.StateVerifying; i++ {
		e.batch(2 * time.Minute)
	}
	if st := e.state(); st != domain.StateCompensating && st != domain.StateCompensated {
		t.Fatalf("exhausted verification must roll back, got %s", st)
	}
	for i := 0; i < 3 && e.state() != domain.StateCompensated; i++ {
		e.batch(time.Minute)
	}
	if e.state() != domain.StateCompensated {
		t.Fatalf("want compensated, got %s", e.state())
	}
	vs, _ := e.st.ListVerifications(e.ctx, "t1", e.event.ID)
	if len(vs) != 1 || vs[0].State != "failed" || vs[0].Verifier != "revati-auto-verify" {
		t.Fatalf("a failed verification must be recorded as evidence: %+v", vs)
	}
	if _, comp := e.actions(); len(comp) != 1 || len(e.exec.Seen) != 2 {
		t.Fatalf("want exactly one rollback, got comp=%d side effects=%d", len(comp), len(e.exec.Seen))
	}
}

func TestWithoutCompensationAFailedVerificationStillFails(t *testing.T) {
	e := newCompEnv(t, nil, true, map[string]any{"verification_fail": true, "verification_delay_seconds": 1})
	for i := 0; i < 8 && e.state() == domain.StateVerifying; i++ {
		e.batch(2 * time.Minute)
	}
	if e.state() != domain.StateFailed {
		t.Fatalf("want failed (unchanged behaviour), got %s", e.state())
	}
	if _, comp := e.actions(); len(comp) != 0 || len(e.exec.Seen) != 1 {
		t.Fatalf("no policy rollback means no rollback: comp=%d side effects=%d", len(comp), len(e.exec.Seen))
	}
	if vs, _ := e.st.ListVerifications(e.ctx, "t1", e.event.ID); len(vs) != 1 || vs[0].State != "failed" {
		t.Fatalf("the failed verification should still be recorded: %+v", vs)
	}
}

func TestRollbackThatCannotRunFailsLoudly(t *testing.T) {
	e := newCompEnv(t, rollback, false, nil)
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	e.exec.Fail = true // the gateway can no longer reach the controller
	for i := 0; i < 12 && e.state() == domain.StateCompensating; i++ {
		e.batch(2 * time.Minute)
	}
	if e.state() != domain.StateFailed {
		t.Fatalf("a rollback that never runs must leave the event failed, got %s", e.state())
	}
	if _, comp := e.actions(); len(comp) != 1 || comp[0].State != "failed" || comp[0].Error == "" {
		t.Fatalf("compensation action should be marked failed with the error: %+v", comp)
	}
	if !e.auditHas("compensation", "failed") {
		t.Fatal("audit must say manual intervention is required")
	}
	if dlq, _ := e.st.ListDeadLetterJobs(e.ctx, "t1", 10); len(dlq) != 1 || dlq[0].Kind != "compensate_action" {
		t.Fatalf("the exhausted rollback job should be in the DLQ: %+v", dlq)
	}
}

func TestRollbackTargetCanBeOverridden(t *testing.T) {
	e := newCompEnv(t, &domain.Compensation{Command: "valve.close", Target: "backup-controller"}, false, nil)
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	if _, comp := e.actions(); len(comp) != 1 || comp[0].Target != "backup-controller" || comp[0].Command != "valve.close" {
		t.Fatalf("target override ignored: %+v", comp)
	}
}

func TestNothingToRollBackJustFails(t *testing.T) {
	e := newCompEnv(t, rollback, false, nil)
	fwd, _ := e.actions()
	// Pretend the forward action never actually ran.
	a := fwd[0]
	a.State = "failed"
	_ = e.st.UpdateAction(e.ctx, a)
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: a.ID, Verifier: "alice", State: "failed"})
	if e.state() != domain.StateFailed {
		t.Fatalf("want failed, got %s", e.state())
	}
	if _, comp := e.actions(); len(comp) != 0 {
		t.Fatal("an action that never executed has nothing to roll back")
	}
	tl, _ := e.st.Timeline(e.ctx, "t1", e.event.ID)
	said := false
	for _, a := range tl {
		if strings.Contains(a.Message, "no executed action to roll back") {
			said = true
		}
	}
	if !said {
		t.Fatal("audit should explain why there was no rollback")
	}
}

func TestVerifiedEventIsNotRolledBackByALateFailure(t *testing.T) {
	e := newCompEnv(t, rollback, false, nil)
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "verified"})
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "bob", State: "failed"})
	if e.state() != domain.StateVerified {
		t.Fatalf("a verified outcome stands, got %s", e.state())
	}
	if _, comp := e.actions(); len(comp) != 0 {
		t.Fatal("no rollback after a verified outcome")
	}
}

// withRecommendedCompensation returns event data whose recommended action carries its own inverse.
func withRecommendedCompensation(c map[string]any) map[string]any {
	return map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}, "compensation": c}}
}

func TestEventCarriedRollbackWorksWithoutAPolicyRollback(t *testing.T) {
	e := newCompEnv(t, nil, false, withRecommendedCompensation(map[string]any{"command": "valve.close", "payload": map[string]any{"zone": "A4"}}))
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	if e.state() != domain.StateCompensating {
		t.Fatalf("want compensating, got %s", e.state())
	}
	_, comp := e.actions()
	if len(comp) != 1 || comp[0].Command != "valve.close" || comp[0].Target != "farm-controller" || comp[0].Payload["zone"] != "A4" {
		t.Fatalf("event-carried rollback not used: %+v", comp)
	}
	runDue(t, e.ctx, e.s, e.st, e.now)
	if e.state() != domain.StateCompensated {
		t.Fatalf("want compensated, got %s", e.state())
	}
}

func TestEventCarriedRollbackOverridesThePolicysAndMayChooseItsTarget(t *testing.T) {
	e := newCompEnv(t, rollback, false, withRecommendedCompensation(map[string]any{"command": "valve.close", "target": "backup-controller"}))
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	if _, comp := e.actions(); len(comp) != 1 || comp[0].Command != "valve.close" || comp[0].Target != "backup-controller" {
		t.Fatalf("the event's own inverse must win over the policy default: %+v", comp)
	}
}

func TestBlankEventRollbackFallsBackToThePolicy(t *testing.T) {
	for name, c := range map[string]map[string]any{
		"blank command": {"command": "   "},
		"no command":    {"target": "x"},
		"too long":      {"command": strings.Repeat("c", 201)},
	} {
		e := newCompEnv(t, rollback, false, withRecommendedCompensation(c))
		fwd, _ := e.actions()
		_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
		if _, comp := e.actions(); len(comp) != 1 || comp[0].Command != "irrigation.stop" {
			t.Errorf("%s: expected the policy's rollback, got %+v", name, comp)
		}
	}
	// And with neither, the event just fails.
	e := newCompEnv(t, nil, false, withRecommendedCompensation(map[string]any{"command": ""}))
	fwd, _ := e.actions()
	_, _ = e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	if e.state() != domain.StateFailed {
		t.Fatalf("no usable rollback anywhere should fail the event, got %s", e.state())
	}
}
