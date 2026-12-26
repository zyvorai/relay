// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package retention

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

var now = time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)

func seed(t *testing.T, st *memory.Store, id, state string, age time.Duration) {
	t.Helper()
	ctx := context.Background()
	at := now.Add(-age)
	e := domain.Event{ID: id, TenantID: "acme", Type: "t", State: domain.StateAccepted, IdempotencyKey: "k-" + id, OccurredAt: at, AcceptedAt: at, UpdatedAt: at}
	if _, _, err := st.CreateEvent(ctx, e, domain.Job{ID: "j-" + id, TenantID: "acme", EventID: id, Kind: "notify", RunAt: at, CreatedAt: at, UpdatedAt: at},
		domain.AuditEntry{TenantID: "acme", EventID: id, At: at, Kind: "accepted", State: "accepted"}); err != nil {
		t.Fatal(err)
	}
	if state != domain.StateAccepted {
		if err := st.UpdateEventState(ctx, "acme", id, state, at); err != nil {
			t.Fatal(err)
		}
	}
}

const day = 24 * time.Hour

func TestEffectiveDays(t *testing.T) {
	for _, tc := range []struct {
		in, want int
		clamped  bool
	}{{0, 0, false}, {-3, 0, false}, {1, MinDays, true}, {MinDays - 1, MinDays, true}, {MinDays, MinDays, false}, {90, 90, false}} {
		got, clamped := EffectiveDays(tc.in)
		if got != tc.want || clamped != tc.clamped {
			t.Errorf("EffectiveDays(%d) = %d,%v want %d,%v", tc.in, got, clamped, tc.want, tc.clamped)
		}
	}
}

func TestSweepDeletesOnlyOldFinishedEvents(t *testing.T) {
	st := memory.New()
	seed(t, st, "old-ok", domain.StateVerified, 40*day)
	seed(t, st, "old-bad", domain.StateFailed, 40*day)
	seed(t, st, "young-ok", domain.StateVerified, 5*day)
	seed(t, st, "old-live", domain.StateAwaitingAck, 400*day)
	seed(t, st, "old-new", domain.StateAccepted, 400*day)

	n, err := Sweep(context.Background(), st, now, 30, 0)
	if err != nil || n != 2 {
		t.Fatalf("swept %d err=%v, want 2", n, err)
	}
	left, _ := st.ListEvents(context.Background(), "acme", 100)
	if len(left) != 3 {
		t.Fatalf("want 3 survivors, got %d", len(left))
	}
}

func TestSweepDeletesCompensatedEventsToo(t *testing.T) {
	st := memory.New()
	seed(t, st, "rolled-back", domain.StateCompensated, 40*day)
	seed(t, st, "rolling-back", domain.StateCompensating, 400*day) // still in flight: kept however old
	n, err := Sweep(context.Background(), st, now, 30, 0)
	if err != nil || n != 1 {
		t.Fatalf("swept %d err=%v, want 1", n, err)
	}
}

func TestSweepIsOffWhenDaysIsZero(t *testing.T) {
	st := memory.New()
	seed(t, st, "ancient", domain.StateVerified, 999*day)
	if n, err := Sweep(context.Background(), st, now, 0, 0); err != nil || n != 0 {
		t.Fatalf("retention off must delete nothing: n=%d err=%v", n, err)
	}
}

func TestSweepNeverGoesBelowTheMinimumWindow(t *testing.T) {
	st := memory.New()
	seed(t, st, "three-days", domain.StateVerified, 3*day)
	seed(t, st, "ten-days", domain.StateVerified, 10*day)
	// A 1-day request is raised to MinDays, so the 3-day-old event survives.
	n, err := Sweep(context.Background(), st, now, 1, 0)
	if err != nil || n != 1 {
		t.Fatalf("swept %d err=%v, want only the 10-day-old event", n, err)
	}
}

func TestSweepWorksThroughBatches(t *testing.T) {
	st := memory.New()
	for i := 0; i < 25; i++ {
		seed(t, st, fmt.Sprintf("e%02d", i), domain.StateVerified, time.Duration(100+i)*day)
	}
	n, err := Sweep(context.Background(), st, now, 30, 10)
	if err != nil || n != 25 {
		t.Fatalf("swept %d err=%v, want 25 across three batches", n, err)
	}
}

func TestSweepStopsWhenContextIsCancelled(t *testing.T) {
	st := memory.New()
	seed(t, st, "e", domain.StateVerified, 100*day)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Sweep(ctx, st, now, 30, 10); err == nil {
		t.Fatal("a cancelled context must stop the sweep")
	}
}

func TestRunSweepsImmediatelyAndStopsOnCancel(t *testing.T) {
	st := memory.New()
	// Run uses the real clock, so age the event relative to it.
	at := time.Now().UTC().Add(-60 * day)
	e := domain.Event{ID: "old", TenantID: "acme", Type: "t", State: domain.StateAccepted, IdempotencyKey: "k", OccurredAt: at, AcceptedAt: at, UpdatedAt: at}
	if _, _, err := st.CreateEvent(context.Background(), e, domain.Job{ID: "j", TenantID: "acme", EventID: "old", Kind: "notify", RunAt: at, CreatedAt: at, UpdatedAt: at}, domain.AuditEntry{TenantID: "acme", EventID: "old", At: at, Kind: "accepted", State: "accepted"}); err != nil {
		t.Fatal(err)
	}
	_ = st.UpdateEventState(context.Background(), "acme", "old", domain.StateVerified, at)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { Run(ctx, st, 30, time.Hour, nil); close(done) }()
	deadline := time.Now().Add(3 * time.Second)
	for {
		if l, _ := st.ListEvents(context.Background(), "acme", 10); len(l) == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("Run did not sweep on start")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not stop after cancel")
	}
	// Retention off: Run returns immediately.
	Run(context.Background(), st, 0, time.Hour, nil)
}
