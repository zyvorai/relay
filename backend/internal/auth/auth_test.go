// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"testing"
	"time"
)

func TestIssueVerify(t *testing.T) {
	m := Manager{Secret: []byte("secret")}
	tok, err := m.Issue("demo", "tenant", "admin", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := m.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if c.Sub != "demo" || c.Tenant != "tenant" || c.Role != "admin" {
		t.Fatalf("bad claims: %#v", c)
	}
}
func TestTamperRejected(t *testing.T) {
	m := Manager{Secret: []byte("secret")}
	tok, _ := m.Issue("demo", "tenant", "admin", time.Hour)
	tok = tok[:len(tok)-1] + "x"
	if _, err := m.Verify(tok); err == nil {
		t.Fatal("tampered token accepted")
	}
}
