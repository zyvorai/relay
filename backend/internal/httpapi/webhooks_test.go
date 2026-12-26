// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func goodHook() map[string]any {
	return map[string]any{"name": "ops", "url": "https://hooks.example.com/revati", "events": []string{"verification.*", "event.failed"}}
}

func TestWebhookLifecycleAndSecretVisibility(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("POST", "/v1/webhooks", e.admin, goodHook())
	if code != 201 {
		t.Fatalf("create = %d %v", code, out)
	}
	id, secret := out["id"].(string), out["secret"].(string)
	if len(secret) < 20 || secret[:6] != "whsec_" {
		t.Fatalf("secret not returned once: %q", secret)
	}

	code, list := e.do("GET", "/v1/webhooks", e.admin, nil)
	hooks := list["webhooks"].([]any)
	if code != 200 || len(hooks) != 1 {
		t.Fatalf("list = %d %v", code, list)
	}
	if _, has := hooks[0].(map[string]any)["secret"]; has {
		t.Fatal("list must never return the secret")
	}
	if len(list["topics"].([]any)) == 0 {
		t.Fatal("list should include the subscribable topics")
	}

	// Update changes the settings but keeps the secret working.
	upd := goodHook()
	upd["name"], upd["enabled"] = "renamed", false
	code, out = e.do("PUT", "/v1/webhooks/"+id, e.admin, upd)
	if code != 200 || out["name"] != "renamed" || out["enabled"] != false || out["secret"] != nil {
		t.Fatalf("update = %d %v", code, out)
	}
	stored, _ := e.st.GetWebhook(t.Context(), "t1", id)
	if stored.Secret != secret {
		t.Fatal("update must not change the secret")
	}

	code, out = e.do("POST", "/v1/webhooks/"+id+"/rotate-secret", e.admin, nil)
	if code != 200 || out["secret"] == secret || out["secret"] == nil {
		t.Fatalf("rotate = %d %v", code, out)
	}
	if stored, _ = e.st.GetWebhook(t.Context(), "t1", id); stored.Secret == secret {
		t.Fatal("old secret still stored after rotation")
	}

	if code, _ = e.do("DELETE", "/v1/webhooks/"+id, e.admin, nil); code != 200 {
		t.Fatalf("delete = %d", code)
	}
	if code, _ = e.do("DELETE", "/v1/webhooks/"+id, e.admin, nil); code != 404 {
		t.Fatalf("second delete = %d", code)
	}
}

func TestWebhookValidation(t *testing.T) {
	e := newKeyEnv(t)
	for name, mut := range map[string]func(m map[string]any){
		"no name":     func(m map[string]any) { m["name"] = " " },
		"bad scheme":  func(m map[string]any) { m["url"] = "ftp://x/y" },
		"credentials": func(m map[string]any) { m["url"] = "https://u:p@x.example/h" },
		"no events":   func(m map[string]any) { m["events"] = []string{} },
		"bad topic":   func(m map[string]any) { m["events"] = []string{"nope.*"} },
	} {
		b := goodHook()
		mut(b)
		if code, out := e.do("POST", "/v1/webhooks", e.admin, b); code != 400 {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
}

func TestWebhooksAreAdminOnlyInteractiveOnlyAndTenantScoped(t *testing.T) {
	e := newKeyEnv(t)
	operator, _ := e.srv.Auth.Issue("op", "t1", "operator", 3600e9)
	if code, _ := e.do("GET", "/v1/webhooks", operator, nil); code != 403 {
		t.Fatalf("operator = %d", code)
	}
	if code, _ := e.do("GET", "/v1/webhooks", "", nil); code != 401 {
		t.Fatalf("anonymous = %d", code)
	}
	// Even an admin-role API key cannot manage webhooks: a leaked key must not be able to
	// point the event stream at an attacker.
	adminKey, _ := e.mint("ci", "admin", 30)
	if code, _ := e.do("POST", "/v1/webhooks", adminKey, goodHook()); code != 403 {
		t.Fatalf("api key = %d", code)
	}
	_, out := e.do("POST", "/v1/webhooks", e.admin, goodHook())
	id := out["id"].(string)
	other, _ := e.srv.Auth.Issue("root", "t2", "admin", 3600e9)
	if code, _ := e.do("DELETE", "/v1/webhooks/"+id, other, nil); code != 404 {
		t.Fatalf("cross-tenant delete = %d", code)
	}
	if code, _ := e.do("GET", "/v1/webhooks/"+id+"/deliveries", other, nil); code != 404 {
		t.Fatalf("cross-tenant deliveries = %d", code)
	}
}

func TestWebhookTestQueuesAMessage(t *testing.T) {
	e := newKeyEnv(t)
	_, out := e.do("POST", "/v1/webhooks", e.admin, goodHook())
	id := out["id"].(string)
	code, out := e.do("POST", "/v1/webhooks/"+id+"/test", e.admin, nil)
	if code != 202 || out["message_id"] == nil {
		t.Fatalf("test = %d %v", code, out)
	}
	code, out = e.do("GET", "/v1/webhooks/"+id+"/deliveries", e.admin, nil)
	ds := out["deliveries"].([]any)
	if code != 200 || len(ds) != 1 || ds[0].(map[string]any)["topic"] != "webhook.test" {
		t.Fatalf("deliveries = %d %v", code, out)
	}
	if code, _ = e.do("POST", "/v1/webhooks/nope/test", e.admin, nil); code != 404 {
		t.Fatalf("unknown = %d", code)
	}
}

func TestReplayEndpoint(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "x", "idempotency_key": "r1", "data": map[string]any{}})
	if code != 202 {
		t.Fatalf("seed = %d %v", code, out)
	}
	id := out["event"].(map[string]any)["id"].(string)

	if code, _ = e.do("POST", "/v1/events/"+id+"/replay", e.admin, map[string]any{"stage": "notify"}); code != 409 {
		t.Fatalf("missing reason = %d", code)
	}
	if code, _ = e.do("POST", "/v1/events/nope/replay", e.admin, map[string]any{"stage": "notify", "reason": "x"}); code != 404 {
		t.Fatalf("unknown event = %d", code)
	}
	if code, out = e.do("POST", "/v1/events/"+id+"/replay", e.admin, map[string]any{"stage": "restart", "reason": "x"}); code != 409 {
		t.Fatalf("in-flight restart = %d %v", code, out)
	}
	viewer, _ := e.srv.Auth.Issue("v", "t1", "viewer", 3600e9)
	if code, _ = e.do("POST", "/v1/events/"+id+"/replay", viewer, map[string]any{"stage": "notify", "reason": "x"}); code != 403 {
		t.Fatalf("viewer = %d", code)
	}
	other, _ := e.srv.Auth.Issue("o", "t2", "admin", 3600e9)
	if code, _ = e.do("POST", "/v1/events/"+id+"/replay", other, map[string]any{"stage": "notify", "reason": "x"}); code != 404 {
		t.Fatalf("cross-tenant = %d", code)
	}
}

func TestInsightsEndpoint(t *testing.T) {
	e := newKeyEnv(t)
	pol := map[string]any{"name": "P", "event_types": []string{"x"}, "severities": []string{}, "initial_channels": []string{"fcm"},
		"ack_required": true, "ack_timeout_seconds": 60, "max_attempts": 3, "enabled": true}
	if code, out := e.do("PUT", "/v1/policies/p", e.admin, pol); code != 200 {
		t.Fatalf("policy %d %v", code, out)
	}
	for _, k := range []string{"a", "b"} {
		if code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "x", "severity": "high", "idempotency_key": k}); code != 202 {
			t.Fatalf("seed %d %v", code, out)
		}
	}
	_, out := e.do("GET", "/v1/events", e.admin, nil)
	id := out["items"].([]any)[0].(map[string]any)["id"].(string)
	if code, _ := e.do("POST", "/v1/events/"+id+"/ack", e.admin, map[string]any{"decision": "acknowledge"}); code != 200 {
		t.Fatalf("ack %d", code)
	}

	code, rep := e.do("GET", "/v1/insights?days=7", e.admin, nil)
	if code != 200 || rep["events"].(float64) != 2 {
		t.Fatalf("insights %d %v", code, rep)
	}
	if rate, _ := rep["ack_rate"].(float64); rate != 0.5 {
		t.Fatalf("ack_rate = %v, want 0.5 (1 of 2)", rep["ack_rate"])
	}
	if rep["verify_rate"] != nil {
		t.Fatalf("nothing finished, verify_rate must be null: %v", rep["verify_rate"])
	}
	if rep["mtta"].(map[string]any)["n"].(float64) != 1 {
		t.Fatalf("mtta %v", rep["mtta"])
	}
	other, _ := e.srv.Auth.Issue("o", "t2", "viewer", 3600e9)
	if _, rep = e.do("GET", "/v1/insights", other, nil); rep["events"].(float64) != 0 {
		t.Fatal("insights leaked across tenants")
	}
	if code, _ = e.do("GET", "/v1/insights", "", nil); code != 401 {
		t.Fatalf("anonymous %d", code)
	}
}

func TestTraceContextIsStampedAndEchoed(t *testing.T) {
	e := newKeyEnv(t)
	post := func(header string, key string, body map[string]any) (int, string, map[string]any) {
		b, _ := json.Marshal(body)
		req := httptest.NewRequest("POST", "/v1/events", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer "+e.admin)
		req.Header.Set("Content-Type", "application/json")
		if header != "" {
			req.Header.Set("traceparent", header)
		}
		rec := httptest.NewRecorder()
		e.handler.ServeHTTP(rec, req)
		out := map[string]any{}
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		return rec.Code, rec.Header().Get("traceparent"), out
	}
	const tp = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	code, echoed, out := post(tp, "t1", map[string]any{"type": "x", "idempotency_key": "t1"})
	if code != 202 || echoed != tp {
		t.Fatalf("caller's trace must be kept and echoed: %d %q", code, echoed)
	}
	tags := out["event"].(map[string]any)["tags"].(map[string]any)
	if tags["traceparent"] != tp {
		t.Fatalf("not stored on the event: %v", tags)
	}
	// No header: a fresh, valid trace is started.
	_, echoed, _ = post("", "t2", map[string]any{"type": "x", "idempotency_key": "t2"})
	if len(echoed) != 55 || echoed[:3] != "00-" {
		t.Fatalf("a new trace should be generated: %q", echoed)
	}
	// Garbage in the header or in the body's tag is replaced, never stored.
	_, echoed, out = post("not-a-trace", "t3", map[string]any{"type": "x", "idempotency_key": "t3", "tags": map[string]string{"traceparent": "junk"}})
	if len(echoed) != 55 || out["event"].(map[string]any)["tags"].(map[string]any)["traceparent"] != echoed {
		t.Fatalf("invalid trace must be replaced: %q %v", echoed, out)
	}
}

// A client must not be able to choose server-owned fields. In particular an event posted as
// "verified" would be proof Revati never gathered.
func TestClientCannotSetServerOwnedEventFields(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{
		"type": "x", "idempotency_key": "forge-1", "state": "verified", "id": "evt_chosen", "policy_id": "nope",
		"forge_decision_record_id": "rec_1",
	})
	if code != 202 {
		t.Fatalf("%d %v", code, out)
	}
	ev := out["event"].(map[string]any)
	if ev["state"] != "accepted" {
		t.Fatalf("a client-chosen state was honoured: %v", ev["state"])
	}
	if ev["id"] == "evt_chosen" {
		t.Fatal("a client-chosen id was honoured")
	}
	if ev["forge_decision_record_id"] != nil && ev["forge_decision_record_id"] != "" {
		t.Fatalf("client-set forge decision id kept: %v", ev["forge_decision_record_id"])
	}
}
