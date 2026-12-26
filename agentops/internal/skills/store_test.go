// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package skills

import "testing"

func TestRejectTraversal(t *testing.T) {
	s := New(".")
	if _, err := s.Load("../secret"); err == nil {
		t.Fatal("expected traversal rejection")
	}
}
