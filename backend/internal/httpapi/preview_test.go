// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func previewFixture(t *testing.T) (*keyEnv, string) {
	e := newKeyEnv(t)
	if code, out := e.putPolicyBody(map[string]any{"compensation": map[string]any{"command": "irrigation.stop"}}); code != 200 {
		t.Fatalf("policy: %d %v", code, out)
	}
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "severity": "high", "idempotency_key": "pv-1",
		"data": map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"zone": "A4"}}}})
	if code != 202 {
		t.Fatalf("event: %d %v", code, out)
	}
	return e, out["event"].(map[string]any)["id"].(string)
}

func TestDryRunEndpointPreviewsWithoutChangingAnything(t *testing.T) {
	e, id := previewFixture(t)
	_, before := e.do("GET", "/v1/actions", e.admin, nil)

	code, out := e.do("POST", "/v1/events/"+id+"/dry-run", e.admin, nil)
	if code != 200 {
		t.Fatalf("dry-run = %d %v", code, out)
	}
	action := out["action"].(map[string]any)
	if action["command"] != "irrigation.start" || action["source"] != "recommended_action" {
		t.Fatalf("action: %v", action)
	}
	if rb := out["rollback"].(map[string]any); rb["available"] != true || rb["command"] != "irrigation.stop" || rb["source"] != "policy" {
		t.Fatalf("rollback: %v", rb)
	}
	if ap := out["approval"].(map[string]any); ap["mode"] != "single" || ap["required"] != true {
		t.Fatalf("approval: %v", ap)
	}
	if gw := out["gateway"].(map[string]any); gw["supported"] != true || gw["would_execute"] != true {
		t.Fatalf("gateway: %v", gw)
	}
	if out["warnings"] == nil {
		t.Fatal("warnings must be a list, never null")
	}

	_, after := e.do("GET", "/v1/actions", e.admin, nil)
	if len(after["items"].([]any)) != len(before["items"].([]any)) {
		t.Fatal("a dry run created an action")
	}
	_, detail := e.do("GET", "/v1/events/"+id, e.admin, nil)
	if st := detail["event"].(map[string]any)["state"]; st != domain.StateAccepted {
		t.Fatalf("event state changed to %v", st)
	}
}

func TestDryRunEndpointPermissionsAndErrors(t *testing.T) {
	e, id := previewFixture(t)
	viewer, _ := e.mint("watcher", "viewer", 0)
	if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", viewer, nil); code != 403 {
		t.Fatalf("a viewer must not preview (it calls out to gateways): %d", code)
	}
	op, _ := e.mint("operator-key", "operator", 0)
	if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", op, nil); code != 200 {
		t.Fatalf("an operator key may preview: %d", code)
	}
	if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", "", nil); code != 401 {
		t.Fatalf("unauthenticated: %d", code)
	}
	if code, out := e.do("POST", "/v1/events/evt_missing/dry-run", e.admin, nil); code != 404 {
		t.Fatalf("unknown event = %d %v", code, out)
	}
	// Another tenant cannot preview this event.
	other, _ := e.srv.Auth.Issue("bob", "t2", "admin", time.Hour)
	if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", other, nil); code != 404 {
		t.Fatalf("cross-tenant preview = %d, want 404", code)
	}
}

func TestDryRunEndpointIsRateLimited(t *testing.T) {
	e, id := previewFixture(t)
	for i := 0; i < 30; i++ {
		if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", e.admin, nil); code != 200 {
			t.Fatalf("preview %d = %d", i, code)
		}
	}
	if code, _ := e.do("POST", "/v1/events/"+id+"/dry-run", e.admin, nil); code != 429 {
		t.Fatalf("31st preview in a minute = %d, want 429", code)
	}
}
