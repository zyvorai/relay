// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package circuit

import (
	"errors"
	"sync"
	"time"
)

var ErrOpen = errors.New("circuit breaker open")

// Breaker is a simple consecutive-failure circuit with half-open probe after cooldown.
type Breaker struct {
	name      string
	threshold int
	cooldown  time.Duration
	mu        sync.Mutex
	failures  int
	openUntil time.Time
	halfOpen  bool
	now       func() time.Time
}

func New(name string, threshold int, cooldown time.Duration) *Breaker {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	return &Breaker{name: name, threshold: threshold, cooldown: cooldown, now: time.Now}
}

func (b *Breaker) Name() string { return b.name }

func (b *Breaker) Allow() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	if !b.openUntil.IsZero() && now.Before(b.openUntil) {
		return ErrOpen
	}
	if !b.openUntil.IsZero() && !now.Before(b.openUntil) {
		b.halfOpen = true
		b.openUntil = time.Time{}
	}
	return nil
}

func (b *Breaker) Success() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures = 0
	b.halfOpen = false
	b.openUntil = time.Time{}
}

func (b *Breaker) Failure() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures++
	if b.halfOpen || b.failures >= b.threshold {
		b.openUntil = b.now().Add(b.cooldown)
		b.halfOpen = false
		b.failures = 0
	}
}

func (b *Breaker) State() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.openUntil.IsZero() && b.now().Before(b.openUntil) {
		return "open"
	}
	if b.halfOpen {
		return "half_open"
	}
	return "closed"
}
