// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func (e *keyEnv) putPolicyBody(body map[string]any) (int, map[string]any) {
	e.t.Helper()
	base := map[string]any{"name": "Irrigation", "event_types": []string{"irrigation.required"}, "severities": []string{}, "initial_channels": []string{"fcm"},
		"ack_required": true, "ack_timeout_seconds": 60, "max_attempts": 3, "enabled": true, "verify_action": true, "require_approval": true}
	for k, v := range body {
		base[k] = v
	}
	return e.do("PUT", "/v1/policies/irrigation", e.admin, base)
}

func TestPolicyCompensationRoundTripsAndCanBeCleared(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.putPolicyBody(map[string]any{"compensation": map[string]any{"command": "  irrigation.stop ", "target": "farm-controller", "payload": map[string]any{"zone": "A4"}}})
	if code != 200 {
		t.Fatalf("save = %d %v", code, out)
	}
	comp, _ := out["compensation"].(map[string]any)
	if comp["command"] != "irrigation.stop" || comp["target"] != "farm-controller" {
		t.Fatalf("compensation not saved/trimmed: %v", out["compensation"])
	}
	_, list := e.do("GET", "/v1/policies", e.admin, nil)
	items := list["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["compensation"] == nil {
		t.Fatalf("list lost the compensation: %v", list)
	}
	// Saving without it removes it.
	if code, out := e.putPolicyBody(nil); code != 200 || out["compensation"] != nil {
		t.Fatalf("clear = %d %v", code, out)
	}
}

func TestPolicyCompensationIsValidated(t *testing.T) {
	e := newKeyEnv(t)
	for name, comp := range map[string]any{
		"empty object":    map[string]any{},
		"blank command":   map[string]any{"command": "   "},
		"long command":    map[string]any{"command": strings.Repeat("x", 201)},
		"long target":     map[string]any{"command": "x", "target": strings.Repeat("t", 201)},
		"missing command": map[string]any{"target": "farm-controller"},
	} {
		code, out := e.putPolicyBody(map[string]any{"compensation": comp})
		if code != 400 || !strings.Contains(out["error"].(string), "compensation") {
			t.Errorf("%s = %d %v, want 400 invalid compensation", name, code, out)
		}
	}
	if _, list := e.do("GET", "/v1/policies", e.admin, nil); len(list["items"].([]any)) != 0 {
		t.Fatal("a refused policy must not be saved")
	}
}

func TestRecordingAFailedVerificationOverHTTPStartsTheRollback(t *testing.T) {
	e := newKeyEnv(t)
	if code, out := e.putPolicyBody(map[string]any{"compensation": map[string]any{"command": "irrigation.stop"}}); code != 200 {
		t.Fatalf("policy = %d %v", code, out)
	}
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "severity": "high", "idempotency_key": "comp-1"})
	if code != 202 {
		t.Fatalf("event = %d %v", code, out)
	}
	eventID := out["event"].(map[string]any)["id"].(string)
	now := time.Now().UTC()
	fwd := domain.ActionIntent{ID: "act_forward", TenantID: "t1", EventID: eventID, Target: "farm-controller", Command: "irrigation.start", IdempotencyKey: "action/" + eventID + "/start",
		State: "executed", CreatedAt: now, UpdatedAt: now}
	if _, _, err := e.st.CreateAction(t.Context(), fwd); err != nil {
		t.Fatal(err)
	}

	code, out = e.do("POST", "/v1/actions/act_forward/verify", e.admin, map[string]any{"state": "failed", "evidence": map[string]any{"observed": "valve still closed"}})
	if code != 200 || out["state"] != "failed" {
		t.Fatalf("verify = %d %v", code, out)
	}

	_, detail := e.do("GET", "/v1/events/"+eventID, e.admin, nil)
	if st := detail["event"].(map[string]any)["state"]; st != domain.StateCompensating {
		t.Fatalf("event state = %v, want compensating", st)
	}
	_, acts := e.do("GET", "/v1/actions", e.admin, nil)
	var rb map[string]any
	for _, a := range acts["items"].([]any) {
		if m := a.(map[string]any); m["kind"] == domain.ActionKindCompensation {
			rb = m
		}
	}
	if rb == nil || rb["compensates_action_id"] != "act_forward" || rb["command"] != "irrigation.stop" || rb["target"] != "farm-controller" || rb["state"] != "pending" {
		t.Fatalf("rollback action missing or wrong in /v1/actions: %v", acts)
	}
}

func TestPolicyVerifyDeadlineIsValidatedAndRoundTrips(t *testing.T) {
	e := newKeyEnv(t)
	for _, bad := range []int{-1, 1, 4, 604801} {
		code, out := e.putPolicyBody(map[string]any{"verify_deadline_seconds": bad})
		if code != 400 || !strings.Contains(out["error"].(string), "verify_deadline_seconds") {
			t.Errorf("deadline %d = %d %v, want 400", bad, code, out)
		}
	}
	for _, ok := range []int{0, 5, 90, 604800} {
		if code, out := e.putPolicyBody(map[string]any{"verify_deadline_seconds": ok}); code != 200 {
			t.Errorf("deadline %d = %d %v, want 200", ok, code, out)
		}
	}
	e.putPolicyBody(map[string]any{"verify_deadline_seconds": 90})
	_, list := e.do("GET", "/v1/policies", e.admin, nil)
	if got := list["items"].([]any)[0].(map[string]any)["verify_deadline_seconds"]; got != float64(90) {
		t.Fatalf("deadline lost on the way back: %v", got)
	}
}
