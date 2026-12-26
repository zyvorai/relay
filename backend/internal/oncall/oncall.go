// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package oncall answers "who is on call at this moment?" for a schedule. It is pure: no I/O, no
// clock, so every answer can be checked by hand and by test, including across daylight-saving
// changes. Time zone data is embedded so it works on minimal containers.
package oncall

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	_ "time/tzdata" // IANA zones without depending on the host's /usr/share/zoneinfo

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Shift is one stretch with one person on call.
type Shift struct {
	Contact string    `json:"contact"`
	Source  string    `json:"source"` // "override", "layer:<name>" or "fallback"
	From    time.Time `json:"from"`
	To      time.Time `json:"to"`
}

// Validate checks a schedule before it is saved. known reports whether a contact id exists.
func Validate(s domain.Schedule, known func(contactID string) bool) error {
	if strings.TrimSpace(s.Name) == "" {
		return errors.New("name is required")
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil || s.Timezone == "" {
		return fmt.Errorf("timezone %q is not an IANA time zone name (for example Europe/Berlin)", s.Timezone)
	}
	if len(s.Layers) == 0 {
		return errors.New("a schedule needs at least one layer")
	}
	if len(s.Layers) > 10 {
		return errors.New("a schedule can have at most 10 layers")
	}
	for i, l := range s.Layers {
		who := fmt.Sprintf("layer %d", i+1)
		if strings.TrimSpace(l.Name) != "" {
			who = fmt.Sprintf("layer %q", l.Name)
		}
		if len(l.Participants) == 0 {
			return fmt.Errorf("%s needs at least one participant", who)
		}
		if len(l.Participants) > 50 {
			return fmt.Errorf("%s has more than 50 participants", who)
		}
		for _, p := range l.Participants {
			if !known(p) {
				return fmt.Errorf("%s: contact %q does not exist", who, p)
			}
		}
		if l.Start.IsZero() {
			return fmt.Errorf("%s needs a start time (when the first participant goes on call)", who)
		}
		if l.Rotation.Every < 1 || l.Rotation.Every > 365 {
			return fmt.Errorf("%s: rotation.every must be between 1 and 365", who)
		}
		if l.Rotation.Unit != "hours" && l.Rotation.Unit != "days" {
			return fmt.Errorf("%s: rotation.unit must be hours or days", who)
		}
		if l.Window != nil {
			if _, _, err := windowMinutes(*l.Window); err != nil {
				return fmt.Errorf("%s: %w", who, err)
			}
			for _, d := range l.Window.Days {
				if d < 0 || d > 6 {
					return fmt.Errorf("%s: window days use 0 (Sunday) to 6 (Saturday)", who)
				}
			}
		}
	}
	if s.Fallback != "" && !known(s.Fallback) {
		return fmt.Errorf("fallback contact %q does not exist", s.Fallback)
	}
	return nil
}

func parseHM(s string) (int, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("%q is not a time of day like 09:00", s)
	}
	return t.Hour()*60 + t.Minute(), nil
}

// minutes returns the window's start and end as minutes after midnight.
func windowMinutes(w domain.Window) (from, to int, err error) {
	if from, err = parseHM(w.From); err != nil {
		return
	}
	if to, err = parseHM(w.To); err != nil {
		return
	}
	if from == to {
		err = errors.New("window from and to are the same time; to cover the whole day leave the window out")
	}
	return
}

func windowHasDay(w domain.Window, d time.Weekday) bool {
	if len(w.Days) == 0 {
		return true
	}
	for _, x := range w.Days {
		if x == int(d) {
			return true
		}
	}
	return false
}

// active reports whether the window covers local time t.
func windowActive(w domain.Window, t time.Time) bool {
	from, to, err := windowMinutes(w)
	if err != nil {
		return false
	}
	m := t.Hour()*60 + t.Minute()
	if from < to {
		return m >= from && m < to && windowHasDay(w, t.Weekday())
	}
	// Crosses midnight: the evening part belongs to today, the morning part to the window that
	// started yesterday.
	if m >= from {
		return windowHasDay(w, t.Weekday())
	}
	if m < to {
		return windowHasDay(w, t.AddDate(0, 0, -1).Weekday())
	}
	return false
}

// rotationIndex returns which handoff period at falls in (0 is the first), or false before Start.
func rotationIndex(l domain.Layer, loc *time.Location, at time.Time) (int, bool) {
	if at.Before(l.Start) {
		return 0, false
	}
	if l.Rotation.Unit == "hours" {
		return int(at.Sub(l.Start) / (time.Duration(l.Rotation.Every) * time.Hour)), true
	}
	start := l.Start.In(loc)
	boundary := func(k int) time.Time { return start.AddDate(0, 0, k*l.Rotation.Every) }
	k := int(at.Sub(l.Start) / (time.Duration(l.Rotation.Every) * 24 * time.Hour))
	for boundary(k+1).Compare(at) <= 0 { // wall-clock days are 23 or 25 hours across a DST change
		k++
	}
	for k > 0 && boundary(k).After(at) {
		k--
	}
	return k, true
}

func layerWho(l domain.Layer, loc *time.Location, at time.Time) (string, bool) {
	k, ok := rotationIndex(l, loc, at)
	if !ok || len(l.Participants) == 0 {
		return "", false
	}
	if l.Window != nil && !windowActive(*l.Window, at.In(loc)) {
		return "", false
	}
	return l.Participants[k%len(l.Participants)], true
}

// Who returns who is on call on s at the given moment, and why. The second result is false when
// nobody is (no override, no layer on shift, no fallback).
func Who(s domain.Schedule, overrides []domain.Override, at time.Time) (Shift, bool) {
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	// Of overlapping overrides the one that started last wins; ties go to the higher id so the
	// answer never depends on list order.
	var best *domain.Override
	for i := range overrides {
		o := &overrides[i]
		if o.ScheduleID != "" && o.ScheduleID != s.ID {
			continue
		}
		if at.Before(o.From) || !at.Before(o.To) {
			continue
		}
		if best == nil || o.From.After(best.From) || (o.From.Equal(best.From) && o.ID > best.ID) {
			best = o
		}
	}
	if best != nil {
		return Shift{Contact: best.Contact, Source: "override", From: best.From, To: best.To}, true
	}
	for _, l := range s.Layers {
		if c, ok := layerWho(l, loc, at); ok {
			return Shift{Contact: c, Source: "layer:" + l.Name}, true
		}
	}
	if s.Fallback != "" {
		return Shift{Contact: s.Fallback, Source: "fallback"}, true
	}
	return Shift{}, false
}

// Shifts lists who is on call across [from, to), merging neighbouring stretches with the same
// person and reason. It evaluates Who at every moment something can change: layer handoffs,
// window edges and override edges.
func Shifts(s domain.Schedule, overrides []domain.Override, from, to time.Time) []Shift {
	if !to.After(from) {
		return nil
	}
	loc, err := time.LoadLocation(s.Timezone)
	if err != nil {
		loc = time.UTC
	}
	pts := map[int64]time.Time{from.Unix(): from}
	add := func(t time.Time) {
		if t.After(from) && t.Before(to) {
			pts[t.Unix()] = t
		}
	}
	for _, o := range overrides {
		if o.ScheduleID == "" || o.ScheduleID == s.ID {
			add(o.From)
			add(o.To)
		}
	}
	for _, l := range s.Layers {
		for _, t := range handoffs(l, loc, from, to) {
			add(t)
		}
		if l.Window != nil {
			for _, t := range windowEdges(*l.Window, loc, from, to) {
				add(t)
			}
		}
	}
	keys := make([]int64, 0, len(pts))
	for k := range pts {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })

	var out []Shift
	for i, k := range keys {
		start := pts[k]
		end := to
		if i+1 < len(keys) {
			end = pts[keys[i+1]]
		}
		w, ok := Who(s, overrides, start)
		if !ok {
			continue
		}
		w.From, w.To = start, end
		if n := len(out); n > 0 && out[n-1].Contact == w.Contact && out[n-1].Source == w.Source && out[n-1].To.Equal(start) {
			out[n-1].To = end
			continue
		}
		out = append(out, w)
	}
	return out
}

// handoffs are the moments the layer's rotation changes inside [from, to).
func handoffs(l domain.Layer, loc *time.Location, from, to time.Time) []time.Time {
	var out []time.Time
	k, ok := rotationIndex(l, loc, from)
	if !ok {
		k = 0
	}
	for n := 0; n < 5000; n++ {
		var b time.Time
		if l.Rotation.Unit == "hours" {
			b = l.Start.Add(time.Duration((k+n)*l.Rotation.Every) * time.Hour)
		} else {
			b = l.Start.In(loc).AddDate(0, 0, (k+n)*l.Rotation.Every)
		}
		if !b.Before(to) {
			break
		}
		out = append(out, b)
	}
	return out
}

// windowEdges are the moments a daily window opens and closes inside [from, to).
func windowEdges(w domain.Window, loc *time.Location, from, to time.Time) []time.Time {
	f, t, err := windowMinutes(w)
	if err != nil {
		return nil
	}
	var out []time.Time
	day := from.In(loc)
	day = time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -1)
	for i := 0; i < 400 && day.Before(to); i++ {
		for _, m := range []int{f, t} {
			out = append(out, time.Date(day.Year(), day.Month(), day.Day(), m/60, m%60, 0, 0, loc))
		}
		day = day.AddDate(0, 0, 1)
	}
	return out
}

// WindowActive reports whether the daily window covers the instant at, in the zone loc. It is the
// same rule layers use, exported so silences and maintenance windows read time the same way.
func WindowActive(w domain.Window, loc *time.Location, at time.Time) bool {
	return windowActive(w, at.In(loc))
}

// ValidateWindow checks a window's times and weekdays.
func ValidateWindow(w domain.Window) error {
	if _, _, err := windowMinutes(w); err != nil {
		return err
	}
	for _, d := range w.Days {
		if d < 0 || d > 6 {
			return errors.New("window days use 0 (Sunday) to 6 (Saturday)")
		}
	}
	return nil
}
