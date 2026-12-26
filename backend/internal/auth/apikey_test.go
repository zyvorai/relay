// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"strings"
	"testing"
)

func TestAPIKeyRoundTrip(t *testing.T) {
	token, id, hash, err := NewAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	if !IsAPIKey(token) || !strings.HasPrefix(token, "zrk_"+id+"_") {
		t.Fatalf("unexpected token shape: %q (id %q)", token, id)
	}
	gotID, secret, err := ParseAPIKey(token)
	if err != nil || gotID != id {
		t.Fatalf("parse: id=%q err=%v, want id %q", gotID, err, id)
	}
	if !VerifyAPIKeySecret(secret, hash) {
		t.Fatal("secret must verify against its own hash")
	}
	if VerifyAPIKeySecret(secret+"x", hash) || VerifyAPIKeySecret("", hash) {
		t.Fatal("a different secret must not verify")
	}
	if strings.Contains(hash, secret) {
		t.Fatal("hash must not contain the secret")
	}
}

func TestAPIKeysAreUnique(t *testing.T) {
	a, _, _, _ := NewAPIKey()
	b, _, _, _ := NewAPIKey()
	if a == b {
		t.Fatal("two generated keys must differ")
	}
}

func TestParseAPIKeyRejectsMalformed(t *testing.T) {
	for _, tok := range []string{"", "abc", "zrk_", "zrk_abcd1234", "zrk_abcd1234_", "zrk_short_secret", "eyJhbGciOi.JWT.token"} {
		if _, _, err := ParseAPIKey(tok); err == nil {
			t.Errorf("ParseAPIKey(%q) should fail", tok)
		}
	}
}

func TestIsAPIKeyDistinguishesJWTs(t *testing.T) {
	if IsAPIKey("eyJhbGciOiJIUzI1NiJ9.e30.sig") {
		t.Fatal("a JWT is not an API key")
	}
}

func TestValidAPIKeyRole(t *testing.T) {
	for _, r := range []string{RoleViewer, RoleOperator, RoleAdmin} {
		if !ValidAPIKeyRole(r) {
			t.Errorf("%s should be allowed", r)
		}
	}
	for _, r := range []string{RoleSuperAdmin, "", "root", "ADMIN"} {
		if ValidAPIKeyRole(r) {
			t.Errorf("%q must not be allowed", r)
		}
	}
}

func TestOnlyAdminCanManageKeys(t *testing.T) {
	if !Can(RoleAdmin, PermManageKeys) {
		t.Fatal("admin must manage keys")
	}
	for _, r := range []string{RoleViewer, RoleOperator, RoleSuperAdmin} {
		if Can(r, PermManageKeys) {
			t.Errorf("%s must not manage keys", r)
		}
	}
}
