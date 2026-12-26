// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package policy

import "testing"

func TestApprovalLevels(t *testing.T) {
	if !((Engine{AutonomyLevel: 1}).Evaluate("external").RequireApproval) {
		t.Fatal("L1 should require approval")
	}
	if !((Engine{AutonomyLevel: 3}).Evaluate("external").RequireApproval) {
		t.Fatal("L3 must still require approval for external")
	}
	if !((Engine{AutonomyLevel: 4}).Evaluate("external").Allow) {
		t.Fatal("L4 should allow external")
	}
	if !((Engine{AutonomyLevel: 4}).Evaluate("destructive").RequireApproval) {
		t.Fatal("destructive always approval")
	}
}
