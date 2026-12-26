// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package insights turns a window of events into the numbers an operator reports on: how fast
// people respond, how often the outcome is proven, and where it goes wrong. It is a pure
// computation so every figure can be checked by hand.
package insights

import (
	"math"
	"sort"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Dist summarises a set of durations in seconds. N is how many samples it is based on; with
// N == 0 every other field is zero and means "no data", not "instant".
type Dist struct {
	N    int     `json:"n"`
	Mean float64 `json:"mean_seconds"`
	P50  float64 `json:"p50_seconds"`
	P90  float64 `json:"p90_seconds"`
	Max  float64 `json:"max_seconds"`
}

// TypeRow is one event type's slice of the window.
type TypeRow struct {
	Type     string `json:"type"`
	Events   int    `json:"events"`
	Verified int    `json:"verified"`
	Failed   int    `json:"failed"`
	Open     int    `json:"open"`
}

// Day is one UTC calendar day of the window, by acceptance time.
type Day struct {
	Date     string `json:"date"`
	Events   int    `json:"events"`
	Verified int    `json:"verified"`
	Failed   int    `json:"failed"`
}

// Report is the whole answer.
type Report struct {
	From   time.Time `json:"from"`
	To     time.Time `json:"to"`
	Events int       `json:"events"`
	// Truncated is true when the window held more events than were analysed (newest kept).
	Truncated bool           `json:"truncated"`
	ByState   map[string]int `json:"by_state"`
	// AckRate is acknowledged / events that asked for acknowledgement; events that never needed
	// one (no policy, or ack not required) are left out of both sides.
	AckRate *float64 `json:"ack_rate"`
	// VerifyRate is verified / (verified + failed + compensated): of the actions that finished,
	// the share whose outcome was proven. Nil when nothing finished.
	VerifyRate *float64  `json:"verify_rate"`
	MTTA       Dist      `json:"mtta"` // accepted -> first acknowledgement
	MTTR       Dist      `json:"mttr"` // accepted -> verified (events that ended verified)
	ByType     []TypeRow `json:"by_type"`
	Daily      []Day     `json:"daily"`
}

// Input is one event with what the analysis needs from outside it.
type Input struct {
	Event   domain.Event
	AckedAt time.Time // zero when never acknowledged
	// WantedAck is true when the event's policy required an acknowledgement.
	WantedAck bool
}

// Compute builds the report for events accepted in [from, to).
func Compute(in []Input, from, to time.Time, truncated bool) Report {
	r := Report{From: from, To: to, Truncated: truncated, ByState: map[string]int{}}
	types := map[string]*TypeRow{}
	days := map[string]*Day{}
	var mtta, mttr []float64
	wanted, acked, verified, failed := 0, 0, 0, 0

	for d := from.UTC().Truncate(24 * time.Hour); d.Before(to); d = d.AddDate(0, 0, 1) {
		days[d.Format("2006-01-02")] = &Day{Date: d.Format("2006-01-02")}
	}

	for _, x := range in {
		e := x.Event
		if e.AcceptedAt.Before(from) || !e.AcceptedAt.Before(to) {
			continue
		}
		r.Events++
		r.ByState[e.State]++
		row := types[e.Type]
		if row == nil {
			row = &TypeRow{Type: e.Type}
			types[e.Type] = row
		}
		row.Events++
		day := days[e.AcceptedAt.UTC().Format("2006-01-02")]
		if day != nil {
			day.Events++
		}

		switch e.State {
		case domain.StateVerified:
			verified++
			row.Verified++
			if day != nil {
				day.Verified++
			}
			if d := e.UpdatedAt.Sub(e.AcceptedAt).Seconds(); d >= 0 {
				mttr = append(mttr, d)
			}
		case domain.StateFailed, domain.StateCompensated:
			failed++
			row.Failed++
			if day != nil {
				day.Failed++
			}
		default:
			row.Open++
		}
		if x.WantedAck {
			wanted++
			if !x.AckedAt.IsZero() {
				acked++
				if d := x.AckedAt.Sub(e.AcceptedAt).Seconds(); d >= 0 {
					mtta = append(mtta, d)
				}
			}
		}
	}

	if wanted > 0 {
		v := float64(acked) / float64(wanted)
		r.AckRate = &v
	}
	if verified+failed > 0 {
		v := float64(verified) / float64(verified+failed)
		r.VerifyRate = &v
	}
	r.MTTA, r.MTTR = dist(mtta), dist(mttr)

	for _, row := range types {
		r.ByType = append(r.ByType, *row)
	}
	sort.Slice(r.ByType, func(i, j int) bool {
		if r.ByType[i].Events != r.ByType[j].Events {
			return r.ByType[i].Events > r.ByType[j].Events
		}
		return r.ByType[i].Type < r.ByType[j].Type
	})
	if len(r.ByType) > 10 {
		r.ByType = r.ByType[:10]
	}
	for _, d := range days {
		r.Daily = append(r.Daily, *d)
	}
	sort.Slice(r.Daily, func(i, j int) bool { return r.Daily[i].Date < r.Daily[j].Date })
	if r.ByType == nil {
		r.ByType = []TypeRow{}
	}
	return r
}

func dist(xs []float64) Dist {
	if len(xs) == 0 {
		return Dist{}
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	sum := 0.0
	for _, v := range s {
		sum += v
	}
	return Dist{N: len(s), Mean: sum / float64(len(s)), P50: percentile(s, 0.5), P90: percentile(s, 0.9), Max: s[len(s)-1]}
}

// percentile is the nearest-rank percentile of a sorted slice: the smallest value with at least
// p of the samples at or below it. Simple, and exactly checkable by hand.
func percentile(sorted []float64, p float64) float64 {
	rank := int(math.Ceil(p * float64(len(sorted))))
	if rank < 1 {
		rank = 1
	}
	return sorted[rank-1]
}
