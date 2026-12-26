// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
)

const zoneSchemaJSON = `{"type":"object","required":["zone"],"additionalProperties":false,"properties":{"zone":{"type":"string","pattern":"^[A-Z][0-9]+$"},"moisture":{"type":"number","minimum":0,"maximum":100}}}`

func (e *keyEnv) putSchemaPolicy(schema string) (int, map[string]any) {
	e.t.Helper()
	body := `{"name":"Irrigation","event_types":["irrigation.required"],"severities":[],"initial_channels":["fcm"],"ack_required":true,"ack_timeout_seconds":60,"max_attempts":3,"enabled":true`
	if schema != "" {
		body += `,"payload_schema":` + schema
	}
	body += `}`
	var m map[string]any
	_ = json.Unmarshal([]byte(body), &m)
	return e.do("PUT", "/v1/policies/irrigation", e.admin, m)
}

func TestPolicyWithSchemaRejectsBadPayloadsAndAcceptsGoodOnes(t *testing.T) {
	e := newKeyEnv(t)
	if code, out := e.putSchemaPolicy(zoneSchemaJSON); code != 200 || out["payload_schema"] == nil {
		t.Fatalf("save policy = %d %v", code, out)
	}

	code, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "idempotency_key": "bad-1", "data": map[string]any{"zone": "north", "moisture": 140}})
	if code != 422 {
		t.Fatalf("invalid payload = %d %v, want 422", code, out)
	}
	if out["policy_id"] != "irrigation" {
		t.Fatalf("response should name the policy: %v", out)
	}
	violations, _ := out["violations"].([]any)
	if len(violations) != 2 {
		t.Fatalf("want 2 violations (zone pattern, moisture max), got %v", violations)
	}
	joined := ""
	for _, v := range violations {
		joined += v.(string) + "|"
	}
	if !strings.Contains(joined, "data.zone") || !strings.Contains(joined, "data.moisture") {
		t.Fatalf("violations should be located: %s", joined)
	}
	// Rejected events are not stored.
	if _, list := e.do("GET", "/v1/events", e.admin, nil); len(list["items"].([]any)) != 0 {
		t.Fatalf("a rejected event was stored: %v", list)
	}

	code, out = e.do("POST", "/v1/events", e.admin, map[string]any{"type": "irrigation.required", "idempotency_key": "ok-1", "data": map[string]any{"zone": "A4", "moisture": 31.5}})
	if code != 202 {
		t.Fatalf("valid payload = %d %v, want 202", code, out)
	}
}

func TestSavingAnUnsupportedOrBrokenSchemaIsRefused(t *testing.T) {
	e := newKeyEnv(t)
	for name, schema := range map[string]string{
		"$ref":            `{"$ref":"#/defs/x"}`,
		"oneOf":           `{"oneOf":[{"type":"string"}]}`,
		"bad pattern":     `{"properties":{"a":{"pattern":"("}}}`,
		"unknown type":    `{"type":"datetime"}`,
		"required string": `{"required":"zone"}`,
	} {
		code, out := e.putSchemaPolicy(schema)
		if code != 400 || !strings.Contains(out["error"].(string), "invalid payload_schema") {
			t.Errorf("%s: = %d %v, want 400 invalid payload_schema", name, code, out)
		}
	}
	if _, list := e.do("GET", "/v1/policies", e.admin, nil); len(list["items"].([]any)) != 0 {
		t.Fatal("a refused policy must not be saved")
	}
}

func TestRemovingTheSchemaStopsValidation(t *testing.T) {
	e := newKeyEnv(t)
	e.putSchemaPolicy(zoneSchemaJSON)
	bad := map[string]any{"type": "irrigation.required", "idempotency_key": "x1", "data": map[string]any{"zone": "north"}}
	if code, _ := e.do("POST", "/v1/events", e.admin, bad); code != 422 {
		t.Fatalf("expected 422 while the schema is set, got %d", code)
	}
	if code, out := e.putSchemaPolicy(""); code != 200 || out["payload_schema"] != nil {
		t.Fatalf("clear schema = %d %v", code, out)
	}
	if code, out := e.do("POST", "/v1/events", e.admin, bad); code != 202 {
		t.Fatalf("after clearing the schema = %d %v, want 202", code, out)
	}
}

func TestPubSubPushReportsASchemaViolationAsAClientError(t *testing.T) {
	e := newKeyEnv(t)
	e.putSchemaPolicy(zoneSchemaJSON)
	ev, _ := json.Marshal(map[string]any{"type": "irrigation.required", "idempotency_key": "ps-1", "data": map[string]any{"zone": 7}})
	body := map[string]any{"message": map[string]any{"data": base64.StdEncoding.EncodeToString(ev), "messageId": "m1"}}
	code, out := e.do("POST", "/v1/gcp/pubsub/push", e.admin, body)
	if code != 400 || out["violations"] == nil {
		t.Fatalf("pubsub push with a bad payload = %d %v, want 400 with violations", code, out)
	}
}
