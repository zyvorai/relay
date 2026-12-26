// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package circuit

import (
	"testing"
	"time"
)

func TestBreakerOpensAndHalfOpen(t *testing.T) {
	now := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	b := New("test", 3, 30*time.Second)
	b.now = func() time.Time { return now }

	if err := b.Allow(); err != nil {
		t.Fatal(err)
	}
	b.Failure()
	b.Failure()
	if b.State() != "closed" {
		t.Fatalf("want closed got %s", b.State())
	}
	b.Failure()
	if b.State() != "open" {
		t.Fatalf("want open got %s", b.State())
	}
	if err := b.Allow(); err != ErrOpen {
		t.Fatalf("want ErrOpen got %v", err)
	}
	now = now.Add(31 * time.Second)
	if err := b.Allow(); err != nil {
		t.Fatal(err)
	}
	if b.State() != "half_open" {
		t.Fatalf("want half_open got %s", b.State())
	}
	b.Success()
	if b.State() != "closed" {
		t.Fatalf("want closed got %s", b.State())
	}
}

func TestHalfOpenAllowsSingleProbe(t *testing.T) {
	now := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	b := New("test", 1, 30*time.Second)
	b.now = func() time.Time { return now }
	b.Failure()
	now = now.Add(31 * time.Second)
	if err := b.Allow(); err != nil {
		t.Fatalf("first probe: %v", err)
	}
	if err := b.Allow(); err != ErrOpen {
		t.Fatalf("second concurrent probe want ErrOpen got %v", err)
	}
	b.Failure()
	now = now.Add(31 * time.Second)
	if err := b.Allow(); err != nil {
		t.Fatalf("probe after reopen: %v", err)
	}
	b.Success()
	if err := b.Allow(); err != nil {
		t.Fatalf("closed: %v", err)
	}
}
