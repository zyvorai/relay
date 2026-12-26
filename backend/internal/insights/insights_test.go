// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package insights

import (
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

var t0 = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)

func ev(typ, state string, acceptedAfter, updatedAfter time.Duration) domain.Event {
	return domain.Event{Type: typ, State: state, AcceptedAt: t0.Add(acceptedAfter), UpdatedAt: t0.Add(updatedAfter)}
}

func TestPercentileNearestRank(t *testing.T) {
	s := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
	for p, want := range map[float64]float64{0.5: 50, 0.9: 90, 1: 100, 0.01: 10} {
		if got := percentile(s, p); got != want {
			t.Errorf("p%v = %v want %v", p, got, want)
		}
	}
	if d := dist(nil); d.N != 0 || d.P50 != 0 {
		t.Fatal("empty must be all zero")
	}
	d := dist([]float64{1, 2, 3, 4})
	if d.N != 4 || d.Mean != 2.5 || d.P50 != 2 || d.P90 != 4 || d.Max != 4 {
		t.Fatalf("%+v", d)
	}
}

func TestComputeByHand(t *testing.T) {
	h := time.Hour
	in := []Input{
		// verified after 10 minutes; acknowledged after 2 minutes
		{Event: ev("irrigation", domain.StateVerified, 0, 10*time.Minute), WantedAck: true, AckedAt: t0.Add(2 * time.Minute)},
		// verified after 30 minutes; acknowledged after 4 minutes
		{Event: ev("irrigation", domain.StateVerified, h, h+30*time.Minute), WantedAck: true, AckedAt: t0.Add(h + 4*time.Minute)},
		// failed; wanted ack, never got it
		{Event: ev("irrigation", domain.StateFailed, 2*h, 2*h+time.Minute), WantedAck: true},
		// still open, no ack needed, next day
		{Event: ev("frost", domain.StateAwaitingAck, 25*h, 25*h), WantedAck: false},
		// outside the window (before and at the end) must be ignored
		{Event: ev("old", domain.StateVerified, -time.Minute, 0)},
		{Event: ev("late", domain.StateVerified, 48*h, 48*h)},
	}
	r := Compute(in, t0, t0.Add(48*h), false)

	if r.Events != 4 {
		t.Fatalf("events=%d", r.Events)
	}
	if r.AckRate == nil || *r.AckRate != 2.0/3.0 {
		t.Fatalf("ack rate %v: 2 of the 3 events that needed an ack got one", r.AckRate)
	}
	if r.VerifyRate == nil || *r.VerifyRate != 2.0/3.0 {
		t.Fatalf("verify rate %v: 2 verified of 3 finished", r.VerifyRate)
	}
	if r.MTTA.N != 2 || r.MTTA.Mean != 180 || r.MTTA.P50 != 120 || r.MTTA.Max != 240 {
		t.Fatalf("mtta %+v", r.MTTA)
	}
	if r.MTTR.N != 2 || r.MTTR.Mean != 1200 || r.MTTR.P90 != 1800 {
		t.Fatalf("mttr %+v", r.MTTR)
	}
	if r.ByState[domain.StateVerified] != 2 || r.ByState[domain.StateFailed] != 1 || r.ByState[domain.StateAwaitingAck] != 1 {
		t.Fatalf("by state %v", r.ByState)
	}
	if len(r.ByType) != 2 || r.ByType[0].Type != "irrigation" || r.ByType[0].Events != 3 || r.ByType[0].Verified != 2 || r.ByType[0].Failed != 1 || r.ByType[1].Open != 1 {
		t.Fatalf("by type %+v", r.ByType)
	}
	if len(r.Daily) != 2 || r.Daily[0].Events != 3 || r.Daily[0].Verified != 2 || r.Daily[1].Events != 1 || r.Daily[1].Date != "2026-11-02" {
		t.Fatalf("daily %+v", r.Daily)
	}
}

func TestNoDataIsNilNotZero(t *testing.T) {
	r := Compute(nil, t0, t0.Add(24*time.Hour), false)
	if r.AckRate != nil || r.VerifyRate != nil || r.MTTA.N != 0 || r.Events != 0 || len(r.Daily) != 1 || r.ByType == nil {
		t.Fatalf("%+v", r)
	}
	// Events that never asked for an ack contribute nothing to the ack rate.
	r = Compute([]Input{{Event: ev("x", domain.StateAccepted, 0, 0)}}, t0, t0.Add(24*time.Hour), false)
	if r.AckRate != nil {
		t.Fatal("ack rate must be nil when no event needed an ack")
	}
}

func TestNegativeDurationsAreDropped(t *testing.T) {
	// A clock step could make an ack earlier than acceptance; it must not poison the mean.
	in := []Input{{Event: ev("x", domain.StateVerified, time.Hour, 0), WantedAck: true, AckedAt: t0}}
	r := Compute(in, t0, t0.Add(48*time.Hour), false)
	if r.MTTA.N != 0 || r.MTTR.N != 0 {
		t.Fatalf("%+v %+v", r.MTTA, r.MTTR)
	}
}

func TestTopTypesCapped(t *testing.T) {
	var in []Input
	for i := 0; i < 15; i++ {
		in = append(in, Input{Event: ev(string(rune('a'+i)), domain.StateAccepted, 0, 0)})
	}
	if r := Compute(in, t0, t0.Add(24*time.Hour), false); len(r.ByType) != 10 {
		t.Fatalf("%d rows", len(r.ByType))
	}
}
