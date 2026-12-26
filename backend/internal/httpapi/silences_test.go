// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"strings"
	"testing"
	"time"
)

func silenceBody(reason string) map[string]any {
	return map[string]any{
		"name": "Pump swap", "reason": reason, "to": time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
		"matchers": []map[string]string{{"key": "tag.site", "op": "=", "value": "north"}},
	}
}

func TestSilencePermissionsAndLifecycle(t *testing.T) {
	e := newKeyEnv(t)
	op, _ := e.mint("op", "operator", 30)

	// An operator can silence; the answer says it is active.
	code, out := e.do("POST", "/v1/silences", op, silenceBody("replacing pump P7"))
	if code != 201 || out["active"] != true || out["created_by"] != "key:op" {
		t.Fatalf("create = %d %v", code, out)
	}
	id := out["id"].(string)

	// Viewers can read the list but not create or expire; agents cannot mute anything.
	viewer, _ := e.mint("v", "viewer", 30)
	agent, _ := e.mint("a", "agent", 30)
	if code, list := e.do("GET", "/v1/silences", viewer, nil); code != 200 || len(list["items"].([]any)) != 1 {
		t.Fatalf("viewer list = %d %v", code, list)
	}
	for name, tok := range map[string]string{"viewer": viewer, "agent": agent} {
		if code, _ := e.do("POST", "/v1/silences", tok, silenceBody("x")); code != 403 {
			t.Errorf("%s create = %d", name, code)
		}
		if code, _ := e.do("POST", "/v1/silences/"+id+"/expire", tok, nil); code != 403 {
			t.Errorf("%s expire = %d", name, code)
		}
		if code, _ := e.do("POST", "/v1/silences/preview", tok, map[string]any{"matchers": silenceBody("x")["matchers"]}); code != 403 {
			t.Errorf("%s preview = %d", name, code)
		}
	}

	// Expire ends it and keeps the record.
	code, out = e.do("POST", "/v1/silences/"+id+"/expire", op, nil)
	if code != 200 || out["active"] != false {
		t.Fatalf("expire = %d %v", code, out)
	}
	_, list := e.do("GET", "/v1/silences", op, nil)
	if items := list["items"].([]any); len(items) != 1 || items[0].(map[string]any)["active"] != false {
		t.Fatalf("an expired silence must stay listed as inactive: %v", list)
	}
	if code, _ := e.do("POST", "/v1/silences/nope/expire", op, nil); code != 404 {
		t.Fatalf("expire unknown = %d", code)
	}
	other, _ := e.srv.Auth.Issue("o", "t2", "admin", 3600e9)
	if code, _ := e.do("POST", "/v1/silences/"+id+"/expire", other, nil); code != 404 {
		t.Fatalf("cross-tenant expire = %d", code)
	}
}

func TestSilenceValidation(t *testing.T) {
	e := newKeyEnv(t)
	bad := map[string]func(m map[string]any){
		"no reason":   func(m map[string]any) { m["reason"] = "  " },
		"no matchers": func(m map[string]any) { m["matchers"] = []map[string]string{} },
		"bad key":     func(m map[string]any) { m["matchers"] = []map[string]string{{"key": "state", "op": "=", "value": "x"}} },
		"bad op": func(m map[string]any) {
			m["matchers"] = []map[string]string{{"key": "type", "op": "like", "value": "x"}}
		},
		"no end":   func(m map[string]any) { delete(m, "to") },
		"too long": func(m map[string]any) { m["to"] = time.Now().Add(40 * 24 * time.Hour).UTC().Format(time.RFC3339) },
		"bad window": func(m map[string]any) {
			m["recurring"] = map[string]any{"from": "9am", "to": "17:00"}
			m["timezone"] = "UTC"
		},
		"window no tz": func(m map[string]any) { m["recurring"] = map[string]any{"from": "01:00", "to": "03:00"} },
	}
	for name, mut := range bad {
		b := silenceBody("maintenance")
		mut(b)
		if code, out := e.do("POST", "/v1/silences", e.admin, b); code != 400 {
			t.Errorf("%s = %d %v", name, code, out)
		}
	}
	// A weekly window is accepted.
	b := silenceBody("weekly patching")
	b["recurring"] = map[string]any{"from": "02:00", "to": "04:00", "days": []int{2}}
	b["timezone"] = "Europe/Berlin"
	if code, out := e.do("POST", "/v1/silences", e.admin, b); code != 201 {
		t.Fatalf("recurring = %d %v", code, out)
	}
}

func TestSilencePreviewCountsWhatItWouldMute(t *testing.T) {
	e := newKeyEnv(t)
	for i, site := range []string{"north", "north", "south"} {
		e.do("POST", "/v1/events", e.admin, map[string]any{"type": "x", "idempotency_key": "pv-" + string(rune('a'+i)), "tags": map[string]string{"site": site}, "data": map[string]any{"secret": "do-not-leak"}})
	}
	code, out := e.do("POST", "/v1/silences/preview", e.admin, map[string]any{"matchers": []map[string]string{{"key": "tag.site", "op": "=", "value": "north"}}})
	if code != 200 || out["recent"].(float64) != 2 || out["open"].(float64) != 2 {
		t.Fatalf("preview = %d %v", code, out)
	}
	if strings.Contains(toJSON(out), "do-not-leak") {
		t.Fatal("a preview must not return event payloads")
	}
	if code, _ := e.do("POST", "/v1/silences/preview", e.admin, map[string]any{"matchers": []map[string]string{}}); code != 400 {
		t.Fatalf("an empty preview = %d", code)
	}
}

func TestInhibitionRulesAreAdminOnlyAndValidated(t *testing.T) {
	e := newKeyEnv(t)
	rule := map[string]any{"name": "Site down hides sensors", "source": []map[string]string{{"key": "type", "op": "=", "value": "site.down"}},
		"target": []map[string]string{{"key": "type", "op": "glob", "value": "sensor.*"}}, "equal": []string{"tag.site"}}
	op, _ := e.mint("op", "operator", 30)
	if code, _ := e.do("PUT", "/v1/inhibitions/site-down", op, rule); code != 403 {
		t.Fatalf("operator = %d", code)
	}
	code, out := e.do("PUT", "/v1/inhibitions/site-down", e.admin, rule)
	if code != 200 || out["enabled"] != true {
		t.Fatalf("admin = %d %v", code, out)
	}
	for name, mut := range map[string]func(m map[string]any){
		"no source": func(m map[string]any) { m["source"] = []map[string]string{} },
		"bad equal": func(m map[string]any) { m["equal"] = []string{"state"} },
		"no name":   func(m map[string]any) { m["name"] = "" },
	} {
		b := map[string]any{}
		for k, v := range rule {
			b[k] = v
		}
		mut(b)
		if code, _ := e.do("PUT", "/v1/inhibitions/r2", e.admin, b); code != 400 {
			t.Errorf("%s = %d", name, code)
		}
	}
	// It can be switched off and read back, and a viewer can read it.
	rule["enabled"] = false
	if _, out := e.do("PUT", "/v1/inhibitions/site-down", e.admin, rule); out["enabled"] != false {
		t.Fatalf("enabled:false must stick: %v", out)
	}
	viewer, _ := e.mint("v", "viewer", 30)
	if code, list := e.do("GET", "/v1/inhibitions", viewer, nil); code != 200 || len(list["items"].([]any)) != 1 {
		t.Fatalf("viewer list = %d %v", code, list)
	}
	if code, _ := e.do("DELETE", "/v1/inhibitions/site-down", e.admin, nil); code != 200 {
		t.Fatal("delete")
	}
}

func TestPolicyGroupByIsValidatedAndClientCannotForgeSuppressionTags(t *testing.T) {
	e := newKeyEnv(t)
	pol := func(by any, window int) map[string]any {
		return map[string]any{"name": "G", "event_types": []string{"x"}, "severities": []string{}, "initial_channels": []string{"fcm"}, "ack_required": true,
			"ack_timeout_seconds": 60, "max_attempts": 3, "enabled": true, "group_by": by, "group_window_seconds": window}
	}
	if code, _ := e.do("PUT", "/v1/policies/g", e.admin, pol([]string{"state"}, 300)); code != 400 {
		t.Fatalf("bad group_by key = %d", code)
	}
	if code, _ := e.do("PUT", "/v1/policies/g", e.admin, pol([]string{"type"}, 5)); code != 400 {
		t.Fatalf("window too small = %d", code)
	}
	if code, _ := e.do("PUT", "/v1/policies/g", e.admin, pol([]string{"a", "b", "c", "d", "e", "f"}, 300)); code != 400 {
		t.Fatalf("too many keys = %d", code)
	}
	if code, out := e.do("PUT", "/v1/policies/g", e.admin, pol([]string{"type", "tag.site"}, 300)); code != 200 || len(out["group_by"].([]any)) != 2 {
		t.Fatalf("good group_by = %d %v", code, out)
	}
	// The server computes group_key and suppressed_by; a client cannot choose them.
	_, out := e.do("POST", "/v1/events", e.admin, map[string]any{"type": "x", "idempotency_key": "forge-1", "tags": map[string]string{"group_key": "deadbeef", "suppressed_by": "silence:fake", "site": "n"}})
	tags := out["event"].(map[string]any)["tags"].(map[string]any)
	if tags["suppressed_by"] != nil || tags["group_key"] == "deadbeef" {
		t.Fatalf("client forged server-owned tags: %v", tags)
	}
	if tags["group_key"] == nil || tags["site"] != "n" {
		t.Fatalf("the server should compute the group key and keep ordinary tags: %v", tags)
	}
}
