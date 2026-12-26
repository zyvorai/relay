// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package ratelimit implements a simple in-memory, per-key, fixed-window
// rate limiter — abuse prevention (login brute-force, event-ingestion
// flooding), not a precise rate contract. Per-process only: state resets
// on restart and isn't shared across replicas. That's an acceptable
// tradeoff for Revati's typical single/few-replica on-prem deployment; a
// multi-replica production deployment wanting a hard, shared limit would
// need a shared backend (e.g. Redis) instead.
package ratelimit

import (
	"sync"
	"time"
)

type bucket struct {
	count   int
	resetAt time.Time
}

// Limiter grants up to `limit` calls per `window`, independently per key.
// Each key's window starts on its first call after the previous one
// expired — windows are not globally time-aligned.
type Limiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	buckets map[string]*bucket
	now     func() time.Time
}

func New(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, buckets: map[string]*bucket{}, now: time.Now}
}

// Allow reports whether key may proceed right now, counting this call
// toward its window if so.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	// Bound unbounded growth from many distinct keys (e.g. an attacker
	// rotating source IPs) with an occasional full sweep of expired
	// buckets, rather than tracking per-key expiry with a heap/timer.
	if len(l.buckets) > 10000 {
		for k, b := range l.buckets {
			if now.After(b.resetAt) {
				delete(l.buckets, k)
			}
		}
	}
	b, ok := l.buckets[key]
	if !ok || now.After(b.resetAt) {
		b = &bucket{resetAt: now.Add(l.window)}
		l.buckets[key] = b
	}
	if b.count >= l.limit {
		return false
	}
	b.count++
	return true
}
