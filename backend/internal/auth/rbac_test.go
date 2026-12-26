// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import "testing"

func TestRoleFromGroups(t *testing.T) {
	admin := RoleFromGroups([]string{"relay-admins", "staff"}, []string{"relay-admins"}, []string{"relay-operators"})
	if admin != RoleAdmin {
		t.Fatalf("want admin got %s", admin)
	}
	op := RoleFromGroups([]string{"relay-operators"}, []string{"relay-admins"}, []string{"relay-operators"})
	if op != RoleOperator {
		t.Fatalf("want operator got %s", op)
	}
	viewer := RoleFromGroups([]string{"everyone"}, []string{"relay-admins"}, []string{"relay-operators"})
	if viewer != RoleViewer {
		t.Fatalf("want viewer got %s", viewer)
	}
}

func TestRBAC(t *testing.T) {
	if !Can(RoleViewer, PermReadEvents) {
		t.Fatal("viewer should read events")
	}
	if Can(RoleViewer, PermAckEvents) {
		t.Fatal("viewer should not ack")
	}
	if !Can(RoleOperator, PermAckEvents) {
		t.Fatal("operator should ack")
	}
	if Can(RoleOperator, PermSimulate) {
		t.Fatal("operator should not simulate")
	}
	if !Can(RoleAdmin, PermSimulate) {
		t.Fatal("admin should simulate")
	}
}
