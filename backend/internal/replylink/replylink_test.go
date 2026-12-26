// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package replylink

import (
	"strings"
	"testing"
	"time"
)

var secret = []byte("a-long-enough-test-secret")
var now = time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)

func TestRoundTrip(t *testing.T) {
	tok, err := Sign(secret, Claims{Tenant: "demo", Event: "evt_1", Who: "ann"}, now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	c, err := Verify(secret, tok, now.Add(59*time.Minute))
	if err != nil || c.Tenant != "demo" || c.Event != "evt_1" || c.Who != "ann" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestExpired(t *testing.T) {
	tok, _ := Sign(secret, Claims{Tenant: "demo", Event: "evt_1"}, now, time.Hour)
	if _, err := Verify(secret, tok, now.Add(time.Hour)); err != ErrExpired {
		t.Fatalf("want expired at the deadline, got %v", err)
	}
}

func TestTamperAndWrongKey(t *testing.T) {
	tok, _ := Sign(secret, Claims{Tenant: "demo", Event: "evt_1"}, now, time.Hour)
	body, sig, _ := strings.Cut(tok, ".")
	// A different event under the same signature must not verify.
	other, _ := Sign(secret, Claims{Tenant: "demo", Event: "evt_2"}, now, time.Hour)
	ob, _, _ := strings.Cut(other, ".")
	for name, bad := range map[string]string{
		"swapped body": ob + "." + sig,
		"no signature": body,
		"empty":        "",
		"garbage":      "x.y",
		"flipped sig":  body + "." + strings.ToUpper(sig),
	} {
		if _, err := Verify(secret, bad, now); err != ErrInvalid {
			t.Errorf("%s: want invalid, got %v", name, err)
		}
	}
	if _, err := Verify([]byte("another-long-enough-secret"), tok, now); err != ErrInvalid {
		t.Errorf("wrong key accepted: %v", err)
	}
}

func TestWeakSecretsRefused(t *testing.T) {
	for _, s := range [][]byte{nil, []byte("short"), []byte("change-me-in-production")} {
		if _, err := Sign(s, Claims{Tenant: "t", Event: "e"}, now, time.Hour); err == nil {
			t.Errorf("signed with weak secret %q", s)
		}
	}
	if _, err := Verify([]byte("change-me-in-production"), "a.b", now); err != ErrInvalid {
		t.Error("verified under the default secret")
	}
}

// Expiry is part of the signed body: stretching it must break the signature.
func TestExpiryCannotBeExtended(t *testing.T) {
	tok, _ := Sign(secret, Claims{Tenant: "demo", Event: "evt_1"}, now, time.Minute)
	body, sig, _ := strings.Cut(tok, ".")
	if len(body) < 4 || sig == "" {
		t.Fatal("unexpected token shape")
	}
	later, _ := Sign(secret, Claims{Tenant: "demo", Event: "evt_1"}, now.Add(48*time.Hour), time.Minute)
	lb, _, _ := strings.Cut(later, ".")
	if _, err := Verify(secret, lb+"."+sig, now.Add(48*time.Hour)); err != ErrInvalid {
		t.Fatalf("extended expiry accepted: %v", err)
	}
}
