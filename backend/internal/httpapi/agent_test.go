// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import "testing"

func TestAgentCanProposeAndReadButNothingElse(t *testing.T) {
	e := newKeyEnv(t)
	agent, _ := e.mint("planner", "agent", 30)

	code, out := e.do("POST", "/v1/events", agent, map[string]any{"type": "x", "severity": "warning", "idempotency_key": "ag-1",
		"tags": map[string]string{"origin": "human", "proposed_by": "someone-else"},
		"data": map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}})
	if code != 202 {
		t.Fatalf("an agent must be able to propose: %d %v", code, out)
	}
	ev := out["event"].(map[string]any)
	tags := ev["tags"].(map[string]any)
	if tags["origin"] != "agent" || tags["proposed_by"] != "key:planner" {
		t.Fatalf("origin must come from the authenticated role, not the body: %v", tags)
	}
	id := ev["id"].(string)

	for name, c := range map[string]struct{ method, path string }{
		"list events":   {"GET", "/v1/events"},
		"read event":    {"GET", "/v1/events/" + id},
		"read policies": {"GET", "/v1/policies"},
		"insights":      {"GET", "/v1/insights"},
	} {
		if code, _ := e.do(c.method, c.path, agent, nil); code != 200 {
			t.Errorf("%s: an agent should be able to read, got %d", name, code)
		}
	}

	forbidden := map[string]struct {
		method, path string
		body         any
	}{
		"acknowledge":     {"POST", "/v1/events/" + id + "/ack", map[string]any{"decision": "acknowledge"}},
		"approve":         {"POST", "/v1/events/" + id + "/ack", map[string]any{"decision": "approve"}},
		"run an action":   {"POST", "/v1/events/" + id + "/actions", map[string]any{"target": "farm-controller", "command": "irrigation.start"}},
		"verify":          {"POST", "/v1/actions/act_1/verify", map[string]any{}},
		"replay":          {"POST", "/v1/events/" + id + "/replay", map[string]any{"stage": "notify", "reason": "x"}},
		"preview":         {"POST", "/v1/events/" + id + "/dry-run", nil},
		"write a policy":  {"PUT", "/v1/policies/p", map[string]any{"name": "p"}},
		"dlq replay":      {"POST", "/v1/dlq/j1/replay", nil},
		"manage webhooks": {"GET", "/v1/webhooks", nil},
		"manage keys":     {"GET", "/v1/api-keys", nil},
		"simulate":        {"POST", "/v1/simulate/irrigation-critical", nil},
		"export":          {"GET", "/v1/settings/env", nil},
	}
	for name, c := range forbidden {
		if code, _ := e.do(c.method, c.path, agent, c.body); code != 403 {
			t.Errorf("%s: an agent must get 403, got %d", name, code)
		}
	}
	// And nothing ran.
	if code, out := e.do("GET", "/v1/actions", e.admin, nil); code != 200 || len(out["items"].([]any)) != 0 {
		t.Fatalf("an agent proposal must not create actions: %d %v", code, out)
	}
}

func TestAgentTagCannotBeForgedOrEscapedByHumans(t *testing.T) {
	e := newKeyEnv(t)
	op, _ := e.mint("gw", "operator", 30)
	_, out := e.do("POST", "/v1/events", op, map[string]any{"type": "x", "idempotency_key": "h-1", "tags": map[string]string{"origin": "agent"}})
	if tags, _ := out["event"].(map[string]any)["tags"].(map[string]any); tags["origin"] == "agent" {
		t.Fatalf("a human's event must not carry a client-set agent mark: %v", tags)
	}
}

func TestAgentKeyRoleIsAccepted(t *testing.T) {
	e := newKeyEnv(t)
	if code, out := e.do("POST", "/v1/api-keys", e.admin, map[string]any{"name": "a", "role": "agent"}); code != 201 {
		t.Fatalf("%d %v", code, out)
	}
	if code, _ := e.do("POST", "/v1/api-keys", e.admin, map[string]any{"name": "b", "role": "root"}); code != 400 {
		t.Fatalf("unknown role = %d", code)
	}
}
