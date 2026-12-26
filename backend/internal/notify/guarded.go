// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package notify

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/circuit"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Guarded wraps a Router with per-channel circuit breakers.
type Guarded struct {
	Inner     *Router
	Threshold int
	Cooldown  time.Duration
	mu        sync.Mutex
	breakers  map[string]*circuit.Breaker
}

func NewGuarded(inner *Router, threshold int, cooldown time.Duration) *Guarded {
	if threshold <= 0 {
		threshold = 5
	}
	if cooldown <= 0 {
		cooldown = 30 * time.Second
	}
	return &Guarded{Inner: inner, Threshold: threshold, Cooldown: cooldown, breakers: map[string]*circuit.Breaker{}}
}

func (g *Guarded) breaker(ch string) *circuit.Breaker {
	g.mu.Lock()
	defer g.mu.Unlock()
	b, ok := g.breakers[ch]
	if !ok {
		b = circuit.New("notify-"+ch, g.Threshold, g.Cooldown)
		g.breakers[ch] = b
	}
	return b
}

func (g *Guarded) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	b := g.breaker(n.Channel)
	if err := b.Allow(); err != nil {
		return Receipt{}, fmt.Errorf("%w: notify/%s", err, n.Channel)
	}
	r, err := g.Inner.Send(ctx, n)
	if err != nil {
		b.Failure()
		return r, err
	}
	b.Success()
	return r, nil
}

func (g *Guarded) Health(ctx context.Context) []domain.ProviderHealth {
	return g.Inner.Health(ctx)
}

func (g *Guarded) Add(p Provider) { g.Inner.Add(p) }
