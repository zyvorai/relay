// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// previewExec lets a test control what the gateway says about a dry run.
type previewExec struct {
	*action.Mock
	res action.DryRunResult
	err error
}

func (p *previewExec) DryRun(context.Context, domain.ActionIntent) (action.DryRunResult, error) {
	return p.res, p.err
}

// bareExec has no DryRun at all (an executor older than the feature).
type bareExec struct{ *action.Mock }

func (bareExec) DryRun() {} // wrong signature on purpose: it must NOT satisfy DryRunner

func has(list []string, sub string) bool {
	for _, s := range list {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func TestPreviewAssemblesEverythingAnApproverNeeds(t *testing.T) {
	a, b := newSignal(t, "open"), newSignal(t, "open")
	e := newCompEnvPolicy(t, nil, false, map[string]any{
		"verification_probes": probeList(a, b), "verification_quorum": "majority", "verification_stable_seconds": 20,
		"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"},
			"compensation": map[string]any{"command": "irrigation.stop"}},
	}, withDeadline(120))
	// Rewind: a fresh event whose action has not been created yet.
	out, _, err := e.s.AcceptEvent(e.ctx, domain.Event{TenantID: "t1", Type: "irrigation.required", Severity: "critical", IdempotencyKey: "preview-1",
		Data: map[string]any{"verification_probes": probeList(a, b), "verification_quorum": "majority", "verification_stable_seconds": 20,
			"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"},
				"compensation": map[string]any{"command": "irrigation.stop"}}}})
	if err != nil {
		t.Fatal(err)
	}
	before, _ := e.st.ListActions(e.ctx, "t1", 100)
	seenBefore := len(e.exec.Seen)

	pv, err := e.s.PreviewAction(e.ctx, "t1", out.ID, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if pv.Action == nil || pv.Action.Command != "irrigation.start" || pv.Action.Target != "farm-controller" || pv.Action.Source != "recommended_action" || pv.Action.Payload["zone"] != "A4" {
		t.Fatalf("action: %+v", pv.Action)
	}
	if !pv.Approval.Required || pv.Approval.Mode != "single" {
		t.Fatalf("approval: %+v", pv.Approval)
	}
	if !pv.Rollback.Available || pv.Rollback.Command != "irrigation.stop" || pv.Rollback.Source != "event" || pv.Rollback.Target != "farm-controller" {
		t.Fatalf("rollback: %+v", pv.Rollback)
	}
	if v := pv.Verification; v.Mode != "probe" || v.Signals != 2 || v.Quorum != 2 || v.StableSeconds != 20 || v.DeadlineSeconds != 120 || v.Error != "" {
		t.Fatalf("verification: %+v", v)
	}
	if !pv.Gateway.Supported || !pv.Gateway.WouldExecute || pv.Gateway.Summary == "" || len(pv.Gateway.Affected) != 1 {
		t.Fatalf("gateway (mock): %+v", pv.Gateway)
	}
	if len(pv.Warnings) != 0 {
		t.Fatalf("a well-configured action should have no warnings: %v", pv.Warnings)
	}

	// Nothing changed: no action row, no side effect, same event state.
	after, _ := e.st.ListActions(e.ctx, "t1", 100)
	if len(after) != len(before) || len(e.exec.Seen) != seenBefore {
		t.Fatalf("a preview must be read-only: actions %d→%d, side effects %d→%d", len(before), len(after), seenBefore, len(e.exec.Seen))
	}
	if cur, _ := e.st.GetEvent(e.ctx, "t1", out.ID); cur.State != out.State {
		t.Fatalf("state moved from %s to %s", out.State, cur.State)
	}
	if tl, _ := e.st.Timeline(e.ctx, "t1", out.ID); !has(func() []string {
		var m []string
		for _, x := range tl {
			m = append(m, x.Kind+"/"+x.State+"/"+x.Actor)
		}
		return m
	}(), "action/previewed/alice") {
		t.Fatalf("the preview should be audited with who asked: %+v", tl)
	}
}

func TestPreviewWarnsAboutMissingRollbackAndVerification(t *testing.T) {
	e := newCompEnv(t, nil, false, nil) // no rollback, manual verification, no deadline
	pv, err := e.s.PreviewAction(e.ctx, "t1", e.event.ID, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if pv.Rollback.Available {
		t.Fatal("no rollback is configured")
	}
	if !has(pv.Warnings, "No rollback is defined") || !has(pv.Warnings, "no deadline") {
		t.Fatalf("warnings should call out both gaps: %v", pv.Warnings)
	}
	if pv.Verification.Mode != "operator" {
		t.Fatalf("verification: %+v", pv.Verification)
	}
	// The action already exists for this event: the preview says so.
	if pv.Action == nil || pv.Action.Source != "existing" {
		t.Fatalf("action: %+v", pv.Action)
	}
}

func TestPreviewVerificationModes(t *testing.T) {
	demo := newCompEnv(t, rollback, true, nil)
	if pv, _ := demo.s.PreviewAction(demo.ctx, "t1", demo.event.ID, "a"); pv.Verification.Mode != "demo" || !has(pv.Warnings, "synthetic") {
		t.Fatalf("demo: %+v %v", pv.Verification, pv.Warnings)
	}
	bad := newCompEnv(t, rollback, true, map[string]any{"verification_probes": []any{"http://a", "http://b"}, "verification_quorum": 5})
	pv, _ := bad.s.PreviewAction(bad.ctx, "t1", bad.event.ID, "a")
	if pv.Verification.Error == "" || !has(pv.Warnings, "can never succeed") {
		t.Fatalf("an impossible plan must be flagged before approval: %+v %v", pv.Verification, pv.Warnings)
	}
}

func TestPreviewForAnEventWithNothingToRun(t *testing.T) {
	e := newCompEnv(t, nil, false, nil)
	out, _, _ := e.s.AcceptEvent(e.ctx, domain.Event{TenantID: "t1", Type: "weather.report", Severity: "info", IdempotencyKey: "plain", Data: map[string]any{}})
	pv, err := e.s.PreviewAction(e.ctx, "t1", out.ID, "alice")
	if err != nil {
		t.Fatal(err)
	}
	if pv.Action != nil || !has(pv.Warnings, "no recommended action") {
		t.Fatalf("got %+v %v", pv.Action, pv.Warnings)
	}
	if pv.Gateway.Supported || pv.Gateway.Message != "" {
		t.Fatalf("no action means no gateway question: %+v", pv.Gateway)
	}
}

func TestPreviewReportsGatewayLimitsHonestly(t *testing.T) {
	cases := map[string]struct {
		exec       *previewExec
		supported  bool
		msgContain string
	}{
		"unsupported": {&previewExec{err: action.ErrDryRunUnsupported}, false, "no dry-run endpoint"},
		"failed":      {&previewExec{err: errors.New("connection refused")}, true, "could not preview"},
		"answers":     {&previewExec{res: action.DryRunResult{DryRun: true, WouldExecute: true, Summary: "would open A4", Affected: []action.Affected{{Kind: "valve", ID: "A4", Change: "closed→open"}}, Warnings: []string{"shares a line"}}}, true, ""},
	}
	for name, c := range cases {
		e := newCompEnv(t, rollback, false, nil)
		c.exec.Mock = e.exec
		e.s.Action = c.exec
		pv, err := e.s.PreviewAction(e.ctx, "t1", e.event.ID, "a")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if pv.Gateway.Supported != c.supported || !strings.Contains(pv.Gateway.Message, c.msgContain) {
			t.Errorf("%s: %+v", name, pv.Gateway)
		}
		if name == "answers" && (pv.Gateway.Summary != "would open A4" || pv.Gateway.Affected[0].ID != "A4" || pv.Gateway.Warnings[0] != "shares a line") {
			t.Errorf("gateway answer not passed through: %+v", pv.Gateway)
		}
	}
	// An executor with no dry-run capability at all.
	e := newCompEnv(t, rollback, false, nil)
	e.s.Action = bareExec{e.exec}
	pv, _ := e.s.PreviewAction(e.ctx, "t1", e.event.ID, "a")
	if pv.Gateway.Supported || !strings.Contains(pv.Gateway.Message, "cannot preview") {
		t.Fatalf("bare executor: %+v", pv.Gateway)
	}
}

func TestPreviewUnknownEvent(t *testing.T) {
	e := newCompEnv(t, nil, false, nil)
	if _, err := e.s.PreviewAction(e.ctx, "t1", "evt_nope", "a"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
	// Another tenant's event is not visible either.
	if _, err := e.s.PreviewAction(e.ctx, "other", e.event.ID, "a"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("cross-tenant preview: %v", err)
	}
}
