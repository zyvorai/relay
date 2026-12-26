// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package policy

import "fmt"

type Decision struct {
	Allow           bool
	RequireApproval bool
	Reason          string
}

type Engine struct{ AutonomyLevel int }

// Risk classes: read, write, external, destructive.
// L0: observe only; L1: recommend; L2: auto write (memory/incident updates);
// L3: still approval-gated for any external side effect (guarded ≠ automatic);
// L4: automatic external actions; destructive always requires approval.
func (e Engine) Evaluate(risk string) Decision {
	switch risk {
	case "read":
		return Decision{Allow: true}
	case "write":
		if e.AutonomyLevel >= 2 {
			return Decision{Allow: true}
		}
		return Decision{RequireApproval: true, Reason: "state-changing operation requires approval at current autonomy level"}
	case "external":
		// Do not auto-allow "external" at L3 — that class is too coarse for production mutation.
		if e.AutonomyLevel >= 4 {
			return Decision{Allow: true}
		}
		return Decision{RequireApproval: true, Reason: "external side effect requires approval"}
	case "destructive":
		return Decision{RequireApproval: true, Reason: "destructive operations always require explicit approval"}
	default:
		return Decision{RequireApproval: true, Reason: fmt.Sprintf("unknown risk class %q", risk)}
	}
}
