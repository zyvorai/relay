// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package tools

import (
	"net"
	"net/url"
	"testing"
)

func TestValidateOutboundURLAllowlistAndScheme(t *testing.T) {
	allowed := []string{"hooks.example.com"}
	u, _ := url.Parse("https://hooks.example.com/x")
	if err := validateOutboundURL(u, allowed); err != nil {
		t.Fatal(err)
	}
	u2, _ := url.Parse("https://evil.example/x")
	if err := validateOutboundURL(u2, allowed); err == nil {
		t.Fatal("expected allowlist failure")
	}
	u3, _ := url.Parse("ftp://hooks.example.com/x")
	if err := validateOutboundURL(u3, allowed); err == nil {
		t.Fatal("expected scheme failure")
	}
}

func TestIsProhibitedIP(t *testing.T) {
	cases := []struct {
		ip   string
		bad  bool
	}{
		{"127.0.0.1", true},
		{"10.0.0.1", true},
		{"192.168.1.1", true},
		{"169.254.169.254", true},
		{"100.64.1.1", true},
		{"8.8.8.8", false},
	}
	for _, c := range cases {
		if got := isProhibitedIP(net.ParseIP(c.ip)); got != c.bad {
			t.Fatalf("%s: got prohibited=%v want %v", c.ip, got, c.bad)
		}
	}
}
