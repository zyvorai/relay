// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package correlation

import (
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
	"testing"
	"time"
)

func TestCorrelatesSameSubject(t *testing.T) {
	s, _ := state.New("")
	p := Pack{Name: "test", Rules: []Rule{{Name: "r", Match: Match{Severities: []string{"high", "critical"}}, GroupBy: []string{"source", "subject"}, Title: "{{subject}} bad", Severity: "event"}}}
	e := &Engine{Pack: p, Store: s}
	now := time.Now()
	a, _ := e.Process(state.Event{ID: "e1", Timestamp: now, Source: "x", Subject: "pump", Severity: "high"})
	b, _ := e.Process(state.Event{ID: "e2", Timestamp: now.Add(time.Second), Source: "x", Subject: "pump", Severity: "critical"})
	if len(a) != 1 || len(b) != 1 {
		t.Fatalf("expected incident")
	}
	if a[0].ID != b[0].ID {
		t.Fatalf("expected same incident")
	}
	if b[0].Severity != "critical" {
		t.Fatalf("expected severity escalation")
	}
	if len(b[0].EventIDs) != 2 {
		t.Fatalf("expected 2 events")
	}
}
