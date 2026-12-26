// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package domain

import (
	"fmt"
	"strings"
)

// A policy's event types are exact names, "prefix.*" (everything under a dotted prefix) or
// "*" (everything). An empty list also means everything.

// ValidateEventTypes rejects patterns that would silently never match.
func ValidateEventTypes(types []string) error {
	for _, t := range types {
		if t == "*" {
			continue
		}
		name := strings.TrimSuffix(t, ".*")
		if strings.TrimSpace(name) == "" || strings.Contains(name, "*") {
			return fmt.Errorf("event type %q is not valid: use a full name, a prefix such as pump.*, or *", t)
		}
	}
	return nil
}

// typeScore says how specifically types matches eventType; 0 means not at all. An exact name
// beats any prefix, a longer prefix beats a shorter one, and a prefix beats "*".
func typeScore(types []string, eventType string) int {
	if len(types) == 0 {
		return 1
	}
	best := 0
	for _, t := range types {
		score := 0
		switch {
		case t == eventType:
			score = 1 << 30
		case t == "*":
			score = 1
		case strings.HasSuffix(t, ".*") && strings.HasPrefix(eventType, t[:len(t)-1]):
			score = len(t)
		}
		best = max(best, score)
	}
	return best
}

func severityMatches(severities []string, severity string) bool {
	if len(severities) == 0 {
		return true
	}
	for _, s := range severities {
		if s == severity || s == "*" {
			return true
		}
	}
	return false
}

// BestPolicy picks the enabled policy that applies to an event: the most specific event type
// wins, and ties go to the first name (then id), so the choice never depends on storage order.
func BestPolicy(policies []Policy, eventType, severity string) (Policy, bool) {
	var best Policy
	bestScore := 0
	for _, p := range policies {
		if !p.Enabled || !severityMatches(p.Severities, severity) {
			continue
		}
		score := typeScore(p.EventTypes, eventType)
		if score == 0 || score < bestScore {
			continue
		}
		if score == bestScore && (p.Name > best.Name || (p.Name == best.Name && p.ID > best.ID)) {
			continue
		}
		best, bestScore = p, score
	}
	return best, bestScore > 0
}
