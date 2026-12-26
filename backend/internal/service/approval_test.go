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

type apprEnv struct {
	t    *testing.T
	ctx  context.Context
	s    *Service
	st   *memory.Store
	exec *action.Mock
	now  time.Time
	ev   domain.Event
}

// newApprovalEnv accepts one event under a policy whose approval fields the test sets. The event is
// published and notified (so it is awaiting an acknowledgement) but nobody has acted on it yet.
func newApprovalEnv(t *testing.T, severity string, mutate func(*domain.Policy), data map[string]any) *apprEnv {
	t.Helper()
	e := &apprEnv{t: t, ctx: context.Background(), st: memory.New(), exec: action.NewMock(), now: time.Date(2026, 11, 3, 12, 0, 0, 0, time.UTC)}
	e.s = New(e.st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, e.exec, "events")
	e.s.Now = func() time.Time { return e.now }
	p := domain.Policy{ID: "p1", TenantID: "t1", Name: "p", EventTypes: []string{"irrigation.required"}, InitialChannels: []string{"fcm"},
		AckRequired: true, AckTimeoutSeconds: 600, MaxAttempts: 3, Enabled: true, CreatedAt: e.now, UpdatedAt: e.now}
	mutate(&p)
	if err := e.st.PutPolicy(e.ctx, p); err != nil {
		t.Fatal(err)
	}
	d := map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}}}
	for k, v := range data {
		d[k] = v
	}
	out, _, err := e.s.AcceptEvent(e.ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Severity: severity, IdempotencyKey: "ap1", Data: d})
	if err != nil {
		t.Fatal(err)
	}
	e.ev = out
	return e
}

// run processes due jobs after letting two seconds pass, because non-critical events are queued slightly later than critical ones.
func (e *apprEnv) run() {
	e.now = e.now.Add(2 * time.Second)
	runDue(e.t, e.ctx, e.s, e.st, e.now)
}

func (e *apprEnv) approve(actor string) {
	e.t.Helper()
	e.now = e.now.Add(time.Second) // people do not approve in the same instant
	if _, _, err := e.s.Ack(e.ctx, "t1", e.ev.ID, actor, "approve", ""); err != nil {
		e.t.Fatal(err)
	}
}

func (e *apprEnv) actions() []domain.ActionIntent {
	all, _ := e.st.ListActions(e.ctx, "t1", 100)
	var out []domain.ActionIntent
	for _, a := range all {
		if a.EventID == e.ev.ID {
			out = append(out, a)
		}
	}
	return out
}

func (e *apprEnv) approvers() []string {
	l, _ := e.st.ListApprovals(e.ctx, "t1", e.ev.ID)
	var out []string
	for _, a := range l {
		out = append(out, a.Actor)
	}
	return out
}

func (e *apprEnv) state() string { cur, _ := e.st.GetEvent(e.ctx, "t1", e.ev.ID); return cur.State }

func (e *apprEnv) hasAudit(kind, state, contains string) bool {
	tl, _ := e.st.Timeline(e.ctx, "t1", e.ev.ID)
	for _, a := range tl {
		if a.Kind == kind && a.State == state && strings.Contains(a.Message, contains) {
			return true
		}
	}
	return false
}

func single(p *domain.Policy)   { p.Approval = ApprovalSingle }
func dual(p *domain.Policy)     { p.Approval = ApprovalDual }
func legacy(p *domain.Policy)   { p.RequireApproval = true } // no Approval set: the old flag
func noneTier(p *domain.Policy) { p.Approval = ApprovalNone; p.RequireApproval = true }

func TestApprovalModeKeepsTheLegacyMeaning(t *testing.T) {
	for _, c := range []struct {
		p    domain.Policy
		want string
	}{
		{domain.Policy{}, ApprovalNone},
		{domain.Policy{RequireApproval: true}, ApprovalSingle},
		{domain.Policy{Approval: "dual"}, ApprovalDual},
		{domain.Policy{Approval: " DUAL "}, ApprovalDual},
		{domain.Policy{Approval: "auto"}, ApprovalAuto},
		{domain.Policy{Approval: "none", RequireApproval: true}, ApprovalNone}, // an explicit tier wins over the flag
		{domain.Policy{Approval: "bogus", RequireApproval: true}, ApprovalSingle},
	} {
		if got := approvalMode(c.p); got != c.want {
			t.Errorf("%+v → %s, want %s", c.p, got, c.want)
		}
	}
	for mode, n := range map[string]int{ApprovalNone: 0, ApprovalAuto: 0, ApprovalSingle: 1, ApprovalDual: 2} {
		if approvalsNeeded(mode) != n {
			t.Errorf("approvalsNeeded(%s) = %d, want %d", mode, approvalsNeeded(mode), n)
		}
	}
}

func TestSingleApprovalRunsTheAction(t *testing.T) {
	for name, mutate := range map[string]func(*domain.Policy){"explicit single": single, "legacy require_approval": legacy} {
		e := newApprovalEnv(t, "critical", mutate, nil)
		e.run()
		e.approve("alice")
		if len(e.actions()) != 1 || e.state() != domain.StateActionPending {
			t.Fatalf("%s: actions=%d state=%s", name, len(e.actions()), e.state())
		}
		e.approve("bob") // a second person approving changes nothing
		if len(e.actions()) != 1 {
			t.Fatalf("%s: a second approval created another action", name)
		}
		e.run()
		if len(e.exec.Seen) != 1 {
			t.Fatalf("%s: the action should run exactly once, ran %d times", name, len(e.exec.Seen))
		}
	}
}

func TestAcknowledgingFirstDoesNotSwallowALaterApproval(t *testing.T) {
	// Before approvals were tracked separately, "Acknowledge" followed by "Approve" was treated as
	// a replay and the approval was lost.
	e := newApprovalEnv(t, "critical", single, nil)
	e.run()
	if _, _, err := e.s.Ack(e.ctx, "t1", e.ev.ID, "alice", "acknowledge", ""); err != nil {
		t.Fatal(err)
	}
	if len(e.actions()) != 0 {
		t.Fatal("acknowledging must not run the action")
	}
	e.approve("alice")
	if len(e.actions()) != 1 {
		t.Fatalf("the later approval must run the action, got %d actions", len(e.actions()))
	}
}

func TestNoApprovalTierNeverRunsTheActionFromAnAck(t *testing.T) {
	e := newApprovalEnv(t, "critical", noneTier, nil)
	e.run()
	e.approve("alice")
	if len(e.actions()) != 0 || len(e.approvers()) != 0 {
		t.Fatalf("tier none: actions=%d approvers=%v", len(e.actions()), e.approvers())
	}
}

func TestDualApprovalNeedsTwoDifferentPeople(t *testing.T) {
	e := newApprovalEnv(t, "critical", dual, nil)
	e.run()

	e.approve("alice")
	if len(e.actions()) != 0 {
		t.Fatal("one approval must not run a dual-approval action")
	}
	if !e.hasAudit("approval", "approved", "Approval 1 of 2") {
		t.Fatal("the audit trail should say 1 of 2")
	}
	if e.state() != domain.StateAcknowledged {
		t.Fatalf("state %s", e.state())
	}

	e.approve("alice") // the same person again
	if len(e.actions()) != 0 || len(e.approvers()) != 1 {
		t.Fatalf("approving twice must not count twice: actions=%d approvers=%v", len(e.actions()), e.approvers())
	}

	e.approve("bob")
	if len(e.actions()) != 1 || e.state() != domain.StateActionPending {
		t.Fatalf("the second person unlocks it: actions=%d state=%s", len(e.actions()), e.state())
	}
	if got := e.approvers(); len(got) != 2 || got[0] != "alice" || got[1] != "bob" {
		t.Fatalf("approvers: %v", got)
	}
	if !e.hasAudit("approval", "approved", "Approval 2 of 2") {
		t.Fatal("the audit trail should say 2 of 2")
	}
	e.approve("carol") // a third is harmless
	e.run()
	if len(e.actions()) != 1 || len(e.exec.Seen) != 1 {
		t.Fatalf("exactly one execution: actions=%d side effects=%d", len(e.actions()), len(e.exec.Seen))
	}
}

func TestARejectionEndsADualApprovalForGood(t *testing.T) {
	e := newApprovalEnv(t, "critical", dual, nil)
	e.run()
	e.approve("alice")
	if _, _, err := e.s.Ack(e.ctx, "t1", e.ev.ID, "bob", "reject", "wrong zone"); err != nil {
		t.Fatal(err)
	}
	if e.state() != domain.StateFailed {
		t.Fatalf("state %s", e.state())
	}
	e.approve("carol") // too late
	if len(e.actions()) != 0 {
		t.Fatal("an approval after a rejection must not run the action")
	}
}

func TestAutoApprovalRunsLowRiskActionsAfterNotifying(t *testing.T) {
	e := newApprovalEnv(t, "medium", func(p *domain.Policy) { p.Approval = ApprovalAuto; p.Severities = []string{"medium", "info"} }, nil)
	if len(e.actions()) != 0 {
		t.Fatal("nothing runs before the notification is sent")
	}
	e.run() // publish
	e.run() // notify → auto approve
	if len(e.actions()) != 1 {
		t.Fatalf("auto tier should have created the action, got %d", len(e.actions()))
	}
	if got := e.approvers(); len(got) != 1 || got[0] != "policy:auto" {
		t.Fatalf("the audit must say no human approved: %v", got)
	}
	if !e.hasAudit("approval", "auto", "Approved automatically by policy") {
		t.Fatal("audit entry for the automatic approval is missing")
	}
	e.run()
	if len(e.exec.Seen) != 1 {
		t.Fatalf("the action should run once, ran %d times", len(e.exec.Seen))
	}
}

func TestAutoApprovalDoesNotDuplicateAcrossChannels(t *testing.T) {
	e := newApprovalEnv(t, "medium", func(p *domain.Policy) {
		p.Approval = ApprovalAuto
		p.Severities = []string{"medium"}
		p.InitialChannels = []string{"fcm", "fcm2", "fcm3"}
	}, nil)
	e.s.Notify = notify.NewRouter(notify.NewMock("fcm"), notify.NewMock("fcm2"), notify.NewMock("fcm3"))
	for i := 0; i < 4; i++ {
		e.run()
	}
	if len(e.actions()) != 1 || len(e.exec.Seen) != 1 {
		t.Fatalf("three notifications must produce one action: actions=%d side effects=%d", len(e.actions()), len(e.exec.Seen))
	}
}

func TestAutoApprovalSkipsEventsWithNothingToRunOrAlreadyRejected(t *testing.T) {
	auto := func(p *domain.Policy) { p.Approval = ApprovalAuto; p.Severities = []string{"medium"} }
	none := newApprovalEnv(t, "medium", auto, nil)
	none.ev.Data = nil
	plain, _, _ := none.s.AcceptEvent(none.ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Severity: "medium", IdempotencyKey: "plain", Data: map[string]any{}})
	none.run()
	none.run()
	acts, _ := none.st.ListActions(none.ctx, "t1", 100)
	for _, a := range acts {
		if a.EventID == plain.ID {
			t.Fatal("an event with no recommended action has nothing to auto-run")
		}
	}

	rejected := newApprovalEnv(t, "medium", auto, nil)
	rejected.run() // publish
	if _, _, err := rejected.s.Ack(rejected.ctx, "t1", rejected.ev.ID, "alice", "reject", ""); err != nil {
		t.Fatal(err)
	}
	rejected.run() // the notification still goes out...
	if len(rejected.actions()) != 0 {
		t.Fatal("...but a rejected event must not be auto-approved")
	}
}

func TestValidateApprovalRules(t *testing.T) {
	type c struct {
		name string
		p    domain.Policy
		ok   bool
		want string
	}
	for _, tc := range []c{
		{"legacy single", domain.Policy{RequireApproval: true}, true, ApprovalSingle},
		{"legacy none", domain.Policy{}, true, ApprovalNone},
		{"single", domain.Policy{Approval: "single"}, true, ApprovalSingle},
		{"dual on critical is the point", domain.Policy{Approval: "dual", Severities: []string{"critical"}}, true, ApprovalDual},
		{"auto for low risk", domain.Policy{Approval: "auto", Severities: []string{"info", "medium"}}, true, ApprovalAuto},
		{"auto is refused for critical", domain.Policy{Approval: "auto", Severities: []string{"high", "CRITICAL"}}, false, ""},
		{"auto is refused with no severities listed", domain.Policy{Approval: "auto"}, false, ""},
		{"auto is refused with a wildcard", domain.Policy{Approval: "auto", Severities: []string{"*"}}, false, ""},
		{"auto cannot use forge", domain.Policy{Approval: "auto", Severities: []string{"info"}, DecisionBackend: "forge"}, false, ""},
		{"unknown tier", domain.Policy{Approval: "triple"}, false, ""},
	} {
		mode, err := ValidateApproval(tc.p)
		if (err == nil) != tc.ok || (tc.ok && mode != tc.want) {
			t.Errorf("%s: mode=%q err=%v", tc.name, mode, err)
		}
	}
}

func TestPreviewShowsTheTierAndWhoHasApproved(t *testing.T) {
	e := newApprovalEnv(t, "critical", dual, nil)
	e.run()
	pv, _ := e.s.PreviewAction(e.ctx, "t1", e.ev.ID, "carol")
	if pv.Approval.Mode != ApprovalDual || !pv.Approval.Required || pv.Approval.Needed != 2 || len(pv.Approval.Approvers) != 0 {
		t.Fatalf("before any approval: %+v", pv.Approval)
	}
	e.approve("alice")
	pv, _ = e.s.PreviewAction(e.ctx, "t1", e.ev.ID, "carol")
	if len(pv.Approval.Approvers) != 1 || pv.Approval.Approvers[0] != "alice" {
		t.Fatalf("after one approval: %+v", pv.Approval)
	}

	auto := newApprovalEnv(t, "medium", func(p *domain.Policy) { p.Approval = ApprovalAuto; p.Severities = []string{"medium"} }, nil)
	pv, _ = auto.s.PreviewAction(auto.ctx, "t1", auto.ev.ID, "carol")
	if pv.Approval.Required || pv.Approval.Mode != ApprovalAuto || !has(pv.Warnings, "approves automatically") {
		t.Fatalf("auto tier preview: %+v %v", pv.Approval, pv.Warnings)
	}
}
