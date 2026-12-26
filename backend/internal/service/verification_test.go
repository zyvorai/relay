// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// signalServer answers {"state": <current>} and lets a test flip the value.
type signalServer struct {
	*httptest.Server
	state atomic.Value
}

func newSignal(t *testing.T, initial string) *signalServer {
	t.Helper()
	s := &signalServer{}
	s.state.Store(initial)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"state": s.state.Load()})
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *signalServer) set(v string) { s.state.Store(v) }

func probeList(servers ...*signalServer) []any {
	out := []any{}
	for _, s := range servers {
		out = append(out, map[string]any{"url": s.URL, "json_path": "$.state", "expect": "open"})
	}
	return out
}

func verificationsOf(e *compEnv) []domain.Verification {
	vs, _ := e.st.ListVerifications(e.ctx, "t1", e.event.ID)
	return vs
}

func TestMajorityOfSignalsVerifiesWithAllTheEvidence(t *testing.T) {
	a, b, c := newSignal(t, "open"), newSignal(t, "open"), newSignal(t, "closed")
	e := newCompEnv(t, rollback, true, map[string]any{"verification_probes": probeList(a, b, c), "verification_quorum": "majority", "verification_delay_seconds": 1})
	e.batch(2 * time.Second)
	if e.state() != domain.StateVerified {
		t.Fatalf("2 of 3 agreeing should verify, got %s", e.state())
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || vs[0].State != "verified" {
		t.Fatalf("verifications: %+v", vs)
	}
	if vs[0].Evidence["passed"] != 2 || vs[0].Evidence["quorum"] != 2 || vs[0].Evidence["total"] != 3 {
		t.Fatalf("evidence should record the counts: %+v", vs[0].Evidence)
	}
	if _, comp := e.actions(); len(comp) != 0 {
		t.Fatal("a verified outcome must not be rolled back")
	}
}

func TestSignalsThatNeverAgreeEndInARollbackWithEverySignalOnRecord(t *testing.T) {
	a, b := newSignal(t, "open"), newSignal(t, "closed")
	e := newCompEnv(t, rollback, true, map[string]any{"verification_probes": probeList(a, b), "verification_delay_seconds": 1}) // quorum: all
	for i := 0; i < 8 && e.state() == domain.StateVerifying; i++ {
		e.batch(2 * time.Minute)
	}
	for i := 0; i < 3 && e.state() != domain.StateCompensated; i++ {
		e.batch(time.Minute)
	}
	if e.state() != domain.StateCompensated {
		t.Fatalf("disagreeing signals must end in a rollback, got %s", e.state())
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || vs[0].State != "failed" || vs[0].Verifier != "revati-auto-verify" {
		t.Fatalf("verifications: %+v", vs)
	}
	if errText, _ := vs[0].Evidence["error"].(string); !strings.Contains(errText, "1 of 2 signals agree, 2 needed") || !strings.Contains(errText, b.URL) {
		t.Fatalf("the failure should say which signal dissented: %q", errText)
	}
}

func TestStabilityWindowDelaysVerificationUntilTheSignalHolds(t *testing.T) {
	a := newSignal(t, "open")
	e := newCompEnv(t, rollback, true, map[string]any{"verification_probes": probeList(a), "verification_stable_seconds": 30, "verification_delay_seconds": 1})
	e.batch(2 * time.Second) // first agreement
	if e.state() != domain.StateVerifying {
		t.Fatalf("one good reading must not verify when a stability window is asked for, got %s", e.state())
	}
	if !e.auditHas("verification", "pending_stable") {
		t.Fatal("the audit trail should say it is waiting for the signal to hold")
	}
	e.batch(10 * time.Second) // window not over
	if e.state() != domain.StateVerifying || len(verificationsOf(e)) != 0 {
		t.Fatalf("still inside the window: state=%s verifications=%d", e.state(), len(verificationsOf(e)))
	}
	e.batch(25 * time.Second) // window over, signal still open
	if e.state() != domain.StateVerified {
		t.Fatalf("a signal that held for the window verifies, got %s", e.state())
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || vs[0].State != "verified" || vs[0].Evidence["stable_for_seconds"] == nil || vs[0].Evidence["stable_since"] == nil {
		t.Fatalf("evidence should record how long it held: %+v", vs)
	}
}

func TestASignalThatFlapsInsideTheWindowIsAFailedVerificationAndRollsBack(t *testing.T) {
	a := newSignal(t, "open")
	e := newCompEnv(t, rollback, true, map[string]any{"verification_probes": probeList(a), "verification_stable_seconds": 30, "verification_delay_seconds": 1})
	e.batch(2 * time.Second) // agrees once
	a.set("closed")          // the valve drifts back
	e.batch(40 * time.Second)
	if st := e.state(); st != domain.StateCompensating && st != domain.StateCompensated {
		t.Fatalf("an outcome that did not hold must roll back, got %s", st)
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || vs[0].State != "failed" || vs[0].Evidence["stable_since"] == nil {
		t.Fatalf("the flap should be recorded with when it first agreed: %+v", vs)
	}
	// No retries: the first batch after the window decided it.
	if dlq, _ := e.st.ListDeadLetterJobs(e.ctx, "t1", 10); len(dlq) != 0 {
		t.Fatalf("a flap is a verdict, not a retryable error: %+v", dlq)
	}
}

func TestTooManyProbesIsAVisibleFailureNotAnIgnoredField(t *testing.T) {
	var many []any
	for i := 0; i < 6; i++ {
		many = append(many, map[string]any{"url": "http://127.0.0.1:1/x"})
	}
	e := newCompEnv(t, nil, true, map[string]any{"verification_probes": many, "verification_delay_seconds": 1})
	for i := 0; i < 8 && e.state() == domain.StateVerifying; i++ {
		e.batch(2 * time.Minute)
	}
	if e.state() != domain.StateFailed {
		t.Fatalf("got %s", e.state())
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || !strings.Contains(vs[0].Evidence["error"].(string), "at most 5") {
		t.Fatalf("the evidence should explain: %+v", vs)
	}
}

func TestSingleProbeEvidenceKeepsItsOriginalShape(t *testing.T) {
	a := newSignal(t, "open")
	e := newCompEnv(t, nil, true, map[string]any{"verification_probe": map[string]any{"url": a.URL, "json_path": "$.state", "expect": "open"}, "verification_delay_seconds": 1})
	e.batch(2 * time.Second)
	vs := verificationsOf(e)
	if e.state() != domain.StateVerified || len(vs) != 1 {
		t.Fatalf("state=%s verifications=%d", e.state(), len(vs))
	}
	ev := vs[0].Evidence
	if ev["probe_url"] != a.URL || ev["matched_path"] != "$.state" || ev["matched_value"] != "open" || ev["status_code"] != 200 {
		t.Fatalf("existing consumers read these keys: %+v", ev)
	}
}

// ---- verification deadline ----

func withDeadline(secs int) func(*domain.Policy) {
	return func(p *domain.Policy) { p.VerifyDeadlineSeconds = secs }
}

func TestOutcomeStillUnverifiedPastTheDeadlineRollsBack(t *testing.T) {
	// Manual verification only (no auto verify): without a deadline this event would sit in action_executed forever.
	e := newCompEnvPolicy(t, rollback, false, nil, withDeadline(60))
	if e.state() != domain.StateActionExecuted {
		t.Fatalf("setup: %s", e.state())
	}
	e.batch(30 * time.Second)
	if e.state() != domain.StateActionExecuted {
		t.Fatalf("before the deadline nothing happens, got %s", e.state())
	}
	e.batch(40 * time.Second) // 70s after execution
	for i := 0; i < 3 && e.state() != domain.StateCompensated; i++ {
		e.batch(time.Minute)
	}
	if e.state() != domain.StateCompensated {
		t.Fatalf("an outcome unverified past its deadline must roll back, got %s", e.state())
	}
	vs := verificationsOf(e)
	if len(vs) != 1 || vs[0].State != "failed" || vs[0].Verifier != "revati-deadline" || vs[0].Evidence["deadline_seconds"] != 60 {
		t.Fatalf("deadline failure should be on record: %+v", vs)
	}
}

func TestDeadlineWithoutARollbackFailsTheEvent(t *testing.T) {
	e := newCompEnvPolicy(t, nil, false, nil, withDeadline(60))
	e.batch(2 * time.Minute)
	if e.state() != domain.StateFailed {
		t.Fatalf("got %s", e.state())
	}
}

func TestVerifiedInTimeMeansTheDeadlineDoesNothing(t *testing.T) {
	e := newCompEnvPolicy(t, rollback, false, nil, withDeadline(60))
	fwd, _ := e.actions()
	e.batch(20 * time.Second)
	if _, err := e.s.Verify(e.ctx, domain.Verification{TenantID: "t1", EventID: e.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "verified"}); err != nil {
		t.Fatal(err)
	}
	e.batch(5 * time.Minute) // deadline job fires and finds nothing to do
	if e.state() != domain.StateVerified {
		t.Fatalf("got %s", e.state())
	}
	if _, comp := e.actions(); len(comp) != 0 || len(verificationsOf(e)) != 1 {
		t.Fatalf("a verified event must be left alone: comp=%d verifications=%d", len(comp), len(verificationsOf(e)))
	}
}

func TestAutoVerifySucceedingBeforeTheDeadlineWins(t *testing.T) {
	a := newSignal(t, "open")
	e := newCompEnvPolicy(t, rollback, true, map[string]any{"verification_probe": map[string]any{"url": a.URL, "json_path": "$.state", "expect": "open"}, "verification_delay_seconds": 1}, withDeadline(120))
	e.batch(2 * time.Second)
	if e.state() != domain.StateVerified {
		t.Fatalf("got %s", e.state())
	}
	e.batch(5 * time.Minute)
	if e.state() != domain.StateVerified {
		t.Fatalf("the later deadline must not undo it, got %s", e.state())
	}
}

func TestDeadlineIsNotScheduledForRollbacksOrWhenUnset(t *testing.T) {
	e := newCompEnv(t, rollback, false, nil) // no deadline
	jobs, _ := e.st.ClaimDueJobs(e.ctx, e.now.Add(24*time.Hour), []string{"verify_deadline"}, 10, time.Minute)
	if len(jobs) != 0 {
		t.Fatalf("no deadline configured, yet %d verify_deadline jobs exist", len(jobs))
	}
	e2 := newCompEnvPolicy(t, rollback, false, nil, withDeadline(60))
	fwd, _ := e2.actions()
	_, _ = e2.s.Verify(e2.ctx, domain.Verification{TenantID: "t1", EventID: e2.event.ID, ActionID: fwd[0].ID, Verifier: "alice", State: "failed"})
	runDue(t, e2.ctx, e2.s, e2.st, e2.now) // the rollback executes
	jobs, _ = e2.st.ClaimDueJobs(e2.ctx, e2.now.Add(24*time.Hour), []string{"verify_deadline"}, 10, time.Minute)
	if len(jobs) != 1 {
		t.Fatalf("exactly one deadline (for the forward action), got %d", len(jobs))
	}
}
