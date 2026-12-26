// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package oncall

import (
	"strings"
	"testing"
	"time"
)

func TestICalEscapesAndFolds(t *testing.T) {
	at := time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)
	out := ICal("Ops; primary, EU", "p", []Shift{{Contact: "a", From: at, To: at.Add(time.Hour)}},
		map[string]string{"a": strings.Repeat("é", 60) + "\nEND:VEVENT"}, at)
	for _, l := range strings.Split(out, "\r\n") {
		if len(l) > 75 {
			t.Errorf("line of %d octets: %q", len(l), l)
		}
	}
	unfolded := strings.ReplaceAll(out, "\r\n ", "")
	for _, want := range []string{`X-WR-CALNAME:Ops\; primary\, EU`, "DTSTART:20261226T090000Z", "DTEND:20261226T100000Z", `\nEND:VEVENT`} {
		if !strings.Contains(unfolded, want) {
			t.Errorf("missing %q in\n%s", want, unfolded)
		}
	}
	if strings.Count(unfolded, "\r\nEND:VEVENT") != 1 {
		t.Error("a name must not be able to end the event")
	}
}
