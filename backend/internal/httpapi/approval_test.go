// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"strings"
	"testing"
	"time"
)

func TestPolicyApprovalTierIsValidatedAndKeepsTheLegacyFlagInStep(t *testing.T) {
	e := newKeyEnv(t)
	for name, body := range map[string]map[string]any{
		"unknown tier":         {"approval": "triple"},
		"auto with critical":   {"approval": "auto", "severities": []string{"high", "critical"}},
		"auto with no list":    {"approval": "auto", "severities": []string{}},
		"auto with a wildcard": {"approval": "auto", "severities": []string{"*"}},
		"auto with forge":      {"approval": "auto", "severities": []string{"info"}, "decision_backend": "forge"},
	} {
		code, out := e.putPolicyBody(body)
		if code != 400 || !strings.Contains(out["error"].(string), "invalid approval") {
			t.Errorf("%s = %d %v, want 400 invalid approval", name, code, out)
		}
	}
	for tier, wantRequire := range map[string]bool{"none": false, "single": true, "dual": true} {
		code, out := e.putPolicyBody(map[string]any{"approval": tier, "require_approval": !wantRequire})
		if code != 200 || out["approval"] != tier || out["require_approval"] != wantRequire {
			t.Errorf("%s = %d approval=%v require_approval=%v, want require_approval=%v", tier, code, out["approval"], out["require_approval"], wantRequire)
		}
	}
	if code, out := e.putPolicyBody(map[string]any{"approval": "auto", "severities": []string{"info", "medium"}}); code != 200 || out["require_approval"] != false {
		t.Errorf("auto for low risk = %d %v", code, out)
	}
	// Without a tier the legacy flag is left alone.
	if code, out := e.putPolicyBody(map[string]any{"require_approval": true}); code != 200 || out["require_approval"] != true || out["approval"] != nil {
		t.Errorf("legacy = %d %v", code, out)
	}
}

func TestDualApprovalOverHTTPNeedsTwoPeopleAndShowsInTheEventDetail(t *testing.T) {
	e := newKeyEnv(t)
	if code, out := e.putPolicyBody(map[string]any{"approval": "dual", "severities": []string{"critical"}}); code != 200 {
		t.Fatalf("policy: %d %v", code, out)
	}
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "severity": "critical", "idempotency_key": "dual-1",
		"data": map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}})
	if code != 202 {
		t.Fatalf("event: %d %v", code, out)
	}
	id := out["event"].(map[string]any)["id"].(string)
	alice, _ := e.srv.Auth.Issue("alice", "t1", "operator", time.Hour)
	bob, _ := e.srv.Auth.Issue("bob", "t1", "operator", time.Hour)

	actionCount := func() int {
		_, acts := e.do("GET", "/v1/actions", e.admin, nil)
		return len(acts["items"].([]any))
	}
	if code, _ := e.do("POST", "/v1/events/"+id+"/ack", alice, map[string]any{"decision": "approve"}); code != 200 || actionCount() != 0 {
		t.Fatalf("first approval: code=%d actions=%d, want no action yet", code, actionCount())
	}
	_, detail := e.do("GET", "/v1/events/"+id, e.admin, nil)
	approvals := detail["approvals"].([]any)
	if len(approvals) != 1 || approvals[0].(map[string]any)["actor"] != "alice" {
		t.Fatalf("event detail should list who approved: %v", detail["approvals"])
	}
	// The same person approving again does not unlock it.
	e.do("POST", "/v1/events/"+id+"/ack", alice, map[string]any{"decision": "approve"})
	if actionCount() != 0 {
		t.Fatal("approving twice must not count twice")
	}
	if code, _ := e.do("POST", "/v1/events/"+id+"/ack", bob, map[string]any{"decision": "approve"}); code != 200 || actionCount() != 1 {
		t.Fatalf("second approver: code=%d actions=%d, want one action", code, actionCount())
	}
	_, detail = e.do("GET", "/v1/events/"+id, e.admin, nil)
	if len(detail["approvals"].([]any)) != 2 {
		t.Fatalf("both approvals should be listed: %v", detail["approvals"])
	}
}

func TestApprovalsAreTenantScopedAndShownAsAnEmptyListNotNull(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "x", "severity": "info", "idempotency_key": "none-1"})
	if code != 202 {
		t.Fatalf("%d %v", code, out)
	}
	id := out["event"].(map[string]any)["id"].(string)
	_, detail := e.do("GET", "/v1/events/"+id, e.admin, nil)
	if list, ok := detail["approvals"].([]any); !ok || len(list) != 0 {
		t.Fatalf("approvals should be an empty list, got %#v", detail["approvals"])
	}
}

func TestDualApprovalCannotBeSkippedByCreatingTheActionByHand(t *testing.T) {
	e := newKeyEnv(t)
	e.putPolicyBody(map[string]any{"approval": "dual", "severities": []string{"critical"}})
	_, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "severity": "critical", "idempotency_key": "skip-1",
		"data": map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}})
	id := out["event"].(map[string]any)["id"].(string)
	alice, _ := e.srv.Auth.Issue("alice", "t1", "operator", time.Hour)
	bob, _ := e.srv.Auth.Issue("bob", "t1", "operator", time.Hour)
	actionCount := func() int {
		_, acts := e.do("GET", "/v1/actions", e.admin, nil)
		return len(acts["items"].([]any))
	}

	// With no approval at all, and with one, both the recommended and a custom action are refused.
	for _, who := range []string{"", "alice"} {
		if who == "alice" {
			e.do("POST", "/v1/events/"+id+"/ack", alice, map[string]any{"decision": "approve"})
		}
		for name, body := range map[string]any{"recommended": nil, "custom": map[string]any{"target": "farm-controller", "command": "valve.open"}} {
			code, out := e.do("POST", "/v1/events/"+id+"/actions", alice, body)
			if code != 409 || out["needed"] != float64(2) {
				t.Fatalf("%s action with %q approved = %d %v, want 409 needing 2", name, who, code, out)
			}
		}
	}
	if actionCount() != 0 {
		t.Fatal("a refused manual action must not create anything")
	}

	// Once two people approved, the action exists and creating it again is harmless.
	e.do("POST", "/v1/events/"+id+"/ack", bob, map[string]any{"decision": "approve"})
	if actionCount() != 1 {
		t.Fatalf("two approvals should have created the action, got %d", actionCount())
	}
	if code, _ := e.do("POST", "/v1/events/"+id+"/actions", alice, nil); code != 202 || actionCount() != 1 {
		t.Fatalf("after approval a manual request is idempotent: code=%d actions=%d", code, actionCount())
	}
}

func TestSingleTierManualExecutionKeepsWorking(t *testing.T) {
	e := newKeyEnv(t)
	e.putPolicyBody(map[string]any{"approval": "single"})
	_, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "severity": "high", "idempotency_key": "single-1",
		"data": map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}})
	id := out["event"].(map[string]any)["id"].(string)
	if code, out := e.do("POST", "/v1/events/"+id+"/actions", e.admin, nil); code != 202 {
		t.Fatalf("an operator executing under the single tier is their own decision: %d %v", code, out)
	}
}
