// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package retention deletes old, finished events so the store does not grow
// without bound. It is off unless REVATI_EVENT_RETENTION_DAYS is set.
//
// Two rules keep it consistent with Revati's laws:
//   - only events in a terminal state (verified, failed, escalated, compensated) are ever
//     deleted; anything still in flight is kept however old it is, so an
//     accepted event is never lost mid-loop;
//   - deleting an event also frees its idempotency key, so the "same key never
//     creates a second event" guarantee holds for the retention window only.
//     That is why the window cannot be set below MinDays.
package retention

import (
	"context"
	"log/slog"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// MinDays is the shortest allowed retention window. Shorter windows would let
// a client that retries after a long outage create duplicates.
const MinDays = 7

const (
	defaultBatch = 500
	maxBatches   = 200 // per sweep: bounds one pass to 100k events
)

// FinishedStates are the terminal event states that retention may delete.
var FinishedStates = []string{domain.StateVerified, domain.StateFailed, domain.StateEscalated, domain.StateCompensated}

// EffectiveDays applies the minimum. days <= 0 means retention is off (0, false).
func EffectiveDays(days int) (effective int, clamped bool) {
	if days <= 0 {
		return 0, false
	}
	if days < MinDays {
		return MinDays, true
	}
	return days, false
}

// Sweep deletes finished events whose last update is older than days, in
// batches, and returns how many it removed. days <= 0 does nothing.
func Sweep(ctx context.Context, st store.Store, now time.Time, days, batch int) (int, error) {
	days, _ = EffectiveDays(days)
	if days == 0 {
		return 0, nil
	}
	if batch <= 0 {
		batch = defaultBatch
	}
	cutoff := now.Add(-time.Duration(days) * 24 * time.Hour)
	total := 0
	for i := 0; i < maxBatches; i++ {
		if err := ctx.Err(); err != nil {
			return total, err
		}
		n, err := st.DeleteFinishedEventsBefore(ctx, cutoff, FinishedStates, batch)
		total += n
		if err != nil {
			return total, err
		}
		if n < batch {
			break
		}
	}
	return total, nil
}

// Run sweeps once immediately and then every interval until ctx is cancelled.
func Run(ctx context.Context, st store.Store, days int, interval time.Duration, log *slog.Logger) {
	eff, clamped := EffectiveDays(days)
	if eff == 0 {
		return
	}
	if log == nil {
		log = slog.Default()
	}
	if interval <= 0 {
		interval = time.Hour
	}
	if clamped {
		log.Warn("event retention raised to the minimum", "requested_days", days, "effective_days", eff)
	}
	log.Info("event retention enabled", "days", eff, "interval", interval.String())
	sweep := func() {
		n, err := Sweep(ctx, st, time.Now().UTC(), eff, defaultBatch)
		switch {
		case err != nil && ctx.Err() == nil:
			log.Error("event retention sweep failed", "deleted", n, "error", err)
		case n > 0:
			log.Info("event retention swept", "deleted", n)
		}
	}
	sweep()
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			sweep()
		}
	}
}
