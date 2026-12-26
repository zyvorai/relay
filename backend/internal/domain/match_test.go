// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package domain

import "testing"

func TestBestPolicyPrefersTheMostSpecificMatch(t *testing.T) {
	mk := func(id string, types ...string) Policy {
		return Policy{ID: id, Name: id, EventTypes: types, Enabled: true}
	}
	ps := []Policy{mk("all", "*"), mk("pump", "pump.*"), mk("pumpfail", "pump.fail.*"), mk("exact", "pump.fail.motor")}
	for _, order := range [][]Policy{ps, {ps[3], ps[2], ps[1], ps[0]}} {
		for ev, want := range map[string]string{
			"pump.fail.motor": "exact", "pump.fail.seal": "pumpfail", "pump.start": "pump",
			"pumps.start": "all", "gas.alarm": "all",
		} {
			got, ok := BestPolicy(order, ev, "warning")
			if !ok || got.ID != want {
				t.Errorf("%s matched %q, want %q", ev, got.ID, want)
			}
		}
	}
}

func TestBestPolicySkipsDisabledAndOtherSeverities(t *testing.T) {
	ps := []Policy{{ID: "off", EventTypes: []string{"a"}}, {ID: "crit", EventTypes: []string{"a"}, Severities: []string{"critical"}, Enabled: true}}
	if p, ok := BestPolicy(ps, "a", "warning"); ok {
		t.Errorf("matched %q", p.ID)
	}
}

func TestValidateEventTypes(t *testing.T) {
	if err := ValidateEventTypes([]string{"*", "a.b", "pump.*"}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", ".*", "pump*", "a.*.b", "*.fail"} {
		if ValidateEventTypes([]string{bad}) == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}
