// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
)

func (e *keyEnv) seedPeople(t *testing.T) {
	t.Helper()
	for id, name := range map[string]string{"ann": "Ann", "bob": "Bob"} {
		if code, out := e.do("PUT", "/v1/contacts/"+id, e.admin, map[string]any{"name": name, "channels": map[string]string{"sms": "+4915100" + id}}); code != 200 {
			t.Fatalf("contact %s: %d %v", id, code, out)
		}
	}
}

func scheduleBody() map[string]any {
	return map[string]any{"name": "Primary", "timezone": "UTC", "layers": []map[string]any{{
		"name": "l", "participants": []string{"ann", "bob"}, "start": "2026-11-01T00:00:00Z", "rotation": map[string]any{"every": 1, "unit": "days"},
	}}}
}

func TestContactAddressesAreMaskedForNonAdmins(t *testing.T) {
	e := newKeyEnv(t)
	e.seedPeople(t)
	_, out := e.do("GET", "/v1/contacts", e.admin, nil)
	if !strings.Contains(toJSON(out), "+4915100ann") {
		t.Fatalf("an admin must see addresses: %v", out)
	}
	for _, role := range []string{"viewer", "operator", "agent"} {
		tok, _ := e.mint("k-"+role, role, 30)
		code, out := e.do("GET", "/v1/contacts", tok, nil)
		if code != 200 {
			t.Fatalf("%s: %d", role, code)
		}
		if strings.Contains(toJSON(out), "4915100") || !strings.Contains(toJSON(out), "••••") {
			t.Errorf("%s must see masked addresses only: %v", role, out)
		}
		if code, _ := e.do("PUT", "/v1/contacts/zed", tok, map[string]any{"name": "Z", "channels": map[string]string{"sms": "1"}}); code != 403 {
			t.Errorf("%s must not be able to edit contacts: %d", role, code)
		}
	}
	// The response to a PUT does not echo the address back either.
	_, put := e.do("PUT", "/v1/contacts/cy", e.admin, map[string]any{"name": "Cy", "channels": map[string]string{"email": "cy@example.com"}})
	if strings.Contains(toJSON(put), "cy@example.com") {
		t.Fatalf("PUT echoed an address: %v", put)
	}
}

func TestContactEnabledDefaultsToTrueAndCanBeTurnedOff(t *testing.T) {
	e := newKeyEnv(t)
	_, out := e.do("PUT", "/v1/contacts/ann", e.admin, map[string]any{"name": "Ann", "channels": map[string]string{"sms": "1"}})
	if out["enabled"] != true {
		t.Fatalf("a new contact should be enabled: %v", out["enabled"])
	}
	_, out = e.do("PUT", "/v1/contacts/ann", e.admin, map[string]any{"name": "Ann", "channels": map[string]string{"sms": "1"}, "enabled": false})
	if out["enabled"] != false {
		t.Fatalf("enabled:false must stick: %v", out["enabled"])
	}
	if code, _ := e.do("PUT", "/v1/contacts/bad", e.admin, map[string]any{"name": "", "channels": map[string]string{"sms": "1"}}); code != 400 {
		t.Fatalf("invalid contact = %d", code)
	}
}

func TestScheduleOnCallShiftsAndOverrides(t *testing.T) {
	e := newKeyEnv(t)
	e.seedPeople(t)
	if code, out := e.do("PUT", "/v1/schedules/primary", e.admin, scheduleBody()); code != 200 {
		t.Fatalf("schedule: %d %v", code, out)
	}
	who := func(at string) string {
		_, out := e.do("GET", "/v1/schedules/primary/oncall?at="+at, e.admin, nil)
		oc, _ := out["on_call"].(map[string]any)
		if oc == nil {
			return ""
		}
		return oc["contact"].(string) + "/" + oc["source"].(string)
	}
	if got := who("2026-11-01T12:00:00Z"); got != "ann/layer:l" {
		t.Fatalf("1 Nov = %q", got)
	}
	if got := who("2026-11-02T12:00:00Z"); got != "bob/layer:l" {
		t.Fatalf("2 Nov = %q", got)
	}
	if got := who("2026-10-01T12:00:00Z"); got != "" {
		t.Fatalf("before the start = %q", got)
	}
	if code, _ := e.do("GET", "/v1/schedules/primary/oncall?at=yesterday", e.admin, nil); code != 400 {
		t.Fatal("bad time accepted")
	}

	_, sh := e.do("GET", "/v1/schedules/primary/shifts?from=2026-11-01T00:00:00Z&to=2026-11-04T00:00:00Z", e.admin, nil)
	shifts := sh["shifts"].([]any)
	if len(shifts) != 3 || shifts[1].(map[string]any)["name"] != "Bob" {
		t.Fatalf("shifts = %v", sh)
	}
	if code, _ := e.do("GET", "/v1/schedules/primary/shifts?from=2026-01-01T00:00:00Z&to=2026-12-31T00:00:00Z", e.admin, nil); code != 400 {
		t.Fatal("a year-long range should be refused")
	}

	// An operator (not just an admin) can arrange a swap; a viewer and an agent cannot.
	op, _ := e.mint("op", "operator", 30)
	ov := map[string]any{"contact": "ann", "from": "2026-11-02T00:00:00Z", "to": "2026-11-03T00:00:00Z", "note": "swap"}
	code, created := e.do("POST", "/v1/schedules/primary/overrides", op, ov)
	if code != 201 {
		t.Fatalf("operator override = %d %v", code, created)
	}
	for _, role := range []string{"viewer", "agent"} {
		tok, _ := e.mint("k2-"+role, role, 30)
		if code, _ := e.do("POST", "/v1/schedules/primary/overrides", tok, ov); code != 403 {
			t.Errorf("%s override = %d", role, code)
		}
	}
	if got := who("2026-11-02T12:00:00Z"); got != "ann/override" {
		t.Fatalf("override not applied: %q", got)
	}
	if code, _ := e.do("POST", "/v1/schedules/primary/overrides", e.admin, map[string]any{"contact": "ghost", "from": "2026-11-02T00:00:00Z", "to": "2026-11-03T00:00:00Z"}); code != 400 {
		t.Fatalf("override for a ghost = %d", code)
	}
	if code, _ := e.do("DELETE", "/v1/schedules/primary/overrides/"+created["id"].(string), op, nil); code != 200 {
		t.Fatalf("delete override = %d", code)
	}
	if got := who("2026-11-02T12:00:00Z"); got != "bob/layer:l" {
		t.Fatalf("override not removed: %q", got)
	}
	if code, _ := e.do("POST", "/v1/schedules/nope/overrides", e.admin, ov); code != 404 {
		t.Fatalf("override on a missing schedule = %d", code)
	}
}

func TestScheduleValidationAndTenantIsolation(t *testing.T) {
	e := newKeyEnv(t)
	e.seedPeople(t)
	bad := scheduleBody()
	bad["timezone"] = "Mars/Base"
	if code, out := e.do("PUT", "/v1/schedules/s", e.admin, bad); code != 400 || !strings.Contains(toJSON(out), "IANA") {
		t.Fatalf("bad tz = %d %v", code, out)
	}
	ghost := scheduleBody()
	ghost["layers"].([]map[string]any)[0]["participants"] = []string{"ann", "ghost"}
	if code, _ := e.do("PUT", "/v1/schedules/s", e.admin, ghost); code != 400 {
		t.Fatalf("ghost participant = %d", code)
	}
	if code, _ := e.do("PUT", "/v1/schedules/Bad%20Id", e.admin, scheduleBody()); code != 400 {
		t.Fatalf("bad id = %d", code)
	}
	e.do("PUT", "/v1/schedules/primary", e.admin, scheduleBody())
	other, _ := e.srv.Auth.Issue("o", "t2", "admin", 3600e9)
	if code, _ := e.do("GET", "/v1/schedules/primary/oncall", other, nil); code != 404 {
		t.Fatalf("cross-tenant schedule = %d", code)
	}
	if _, out := e.do("GET", "/v1/contacts", other, nil); len(out["items"].([]any)) != 0 {
		t.Fatal("contacts leaked across tenants")
	}
}

func TestPoliciesMustTargetRealThingsAndTheyProtectWhatTheyUse(t *testing.T) {
	e := newKeyEnv(t)
	e.seedPeople(t)
	e.do("PUT", "/v1/schedules/primary", e.admin, scheduleBody())
	pol := func(initial, esc any) map[string]any {
		return map[string]any{"name": "P", "event_types": []string{"x"}, "severities": []string{}, "initial_channels": []string{"sms"},
			"ack_required": true, "ack_timeout_seconds": 60, "max_attempts": 3, "enabled": true, "initial_targets": initial,
			"escalations": []map[string]any{{"after_seconds": 60, "channel": "sms", "targets": esc}}}
	}
	if code, out := e.do("PUT", "/v1/policies/p", e.admin, pol([]map[string]string{{"kind": "team", "id": "nope"}}, nil)); code != 400 || !strings.Contains(toJSON(out), "does not exist") {
		t.Fatalf("a policy targeting a missing team = %d %v", code, out)
	}
	if code, _ := e.do("PUT", "/v1/policies/p", e.admin, pol(nil, []map[string]string{{"kind": "robot", "id": "x"}})); code != 400 {
		t.Fatalf("unknown target kind = %d", code)
	}
	good := pol([]map[string]string{{"kind": "contact", "id": "ann"}}, []map[string]string{{"kind": "schedule", "id": "primary"}})
	code, out := e.do("PUT", "/v1/policies/p", e.admin, good)
	if code != 200 {
		t.Fatalf("good policy = %d %v", code, out)
	}
	if code, out := e.do("DELETE", "/v1/schedules/primary", e.admin, nil); code != 409 || !strings.Contains(toJSON(out), "policy p") {
		t.Fatalf("deleting a schedule in use = %d %v", code, out)
	}
	if code, out := e.do("DELETE", "/v1/contacts/ann", e.admin, nil); code != 409 {
		t.Fatalf("deleting a contact in use = %d %v", code, out)
	}
	e.do("DELETE", "/v1/policies/p", e.admin, nil)
	if code, _ := e.do("DELETE", "/v1/schedules/primary", e.admin, nil); code != 200 {
		t.Fatalf("delete once free = %d", code)
	}
}

func toJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
