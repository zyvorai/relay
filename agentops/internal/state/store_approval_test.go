// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package state

import "testing"

func TestApprovalTransitions(t *testing.T) {
	s, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	a := Approval{ID: "apr_1", Status: "pending"}
	if err := s.PutApproval(a); err != nil {
		t.Fatal(err)
	}

	if _, err := s.SetApprovalStatus("apr_1", "executed"); err == nil {
		t.Fatal("pending → executed must fail")
	}
	if _, err := s.TransitionApproval("apr_1", "pending", "approved"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TransitionApproval("apr_1", "approved", "executing"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.TransitionApproval("apr_1", "executing", "executed"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetApprovalStatus("apr_1", "approved"); err == nil {
		t.Fatal("executed → approved must fail (replay)")
	}
}

func TestApprovalRejectTerminal(t *testing.T) {
	s, _ := New("")
	_ = s.PutApproval(Approval{ID: "apr_2", Status: "pending"})
	if _, err := s.SetApprovalStatus("apr_2", "rejected"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetApprovalStatus("apr_2", "approved"); err == nil {
		t.Fatal("rejected → approved must fail")
	}
}
