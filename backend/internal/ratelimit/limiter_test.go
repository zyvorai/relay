// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowsUpToLimit(t *testing.T) {
	l := New(3, time.Minute)
	for i := range 3 {
		if !l.Allow("a") {
			t.Fatalf("call %d should be allowed", i)
		}
	}
	if l.Allow("a") {
		t.Fatal("4th call should be denied")
	}
}

func TestLimiterIndependentKeys(t *testing.T) {
	l := New(1, time.Minute)
	if !l.Allow("a") {
		t.Fatal("first call for a should be allowed")
	}
	if !l.Allow("b") {
		t.Fatal("first call for b should be allowed, independent of a")
	}
	if l.Allow("a") {
		t.Fatal("second call for a should be denied")
	}
}

func TestLimiterResetsAfterWindow(t *testing.T) {
	l := New(1, time.Minute)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l.now = func() time.Time { return now }

	if !l.Allow("a") {
		t.Fatal("first call should be allowed")
	}
	if l.Allow("a") {
		t.Fatal("second call within window should be denied")
	}
	now = now.Add(time.Minute + time.Second)
	if !l.Allow("a") {
		t.Fatal("call after window elapsed should be allowed")
	}
}
