// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package oncall

import (
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func utc(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

// ny returns a wall-clock time in New York, so the fixtures read like a calendar.
func ny(y int, m time.Month, d, h, mi int) time.Time {
	loc, _ := time.LoadLocation("America/New_York")
	return time.Date(y, m, d, h, mi, 0, 0, loc)
}

// Weekly rotation a -> b -> c, handing over Mondays at 09:00 New York time. 26 Oct 2026 is a
// Monday; clocks go back on Sunday 1 Nov.
func weekly() domain.Schedule {
	return domain.Schedule{ID: "s1", Name: "Primary", Timezone: "America/New_York", Layers: []domain.Layer{{
		Name: "primary", Participants: []string{"a", "b", "c"}, Start: ny(2026, 10, 26, 9, 0), Rotation: domain.Rotation{Every: 7, Unit: "days"},
	}}}
}

func who(t *testing.T, s domain.Schedule, ovs []domain.Override, at time.Time) string {
	t.Helper()
	sh, ok := Who(s, ovs, at)
	if !ok {
		return ""
	}
	return sh.Contact
}

func TestWeeklyRotationHandsOverAtLocalNineAcrossDaylightSaving(t *testing.T) {
	s := weekly()
	cases := []struct {
		at   time.Time
		want string
	}{
		{ny(2026, 10, 26, 8, 59), ""}, // before the schedule starts
		{ny(2026, 10, 26, 9, 0), "a"},
		{ny(2026, 10, 30, 12, 0), "a"},
		{ny(2026, 11, 2, 8, 30), "a"}, // clocks went back on 1 Nov: still a at 08:30 local
		{ny(2026, 11, 2, 8, 59), "a"},
		{ny(2026, 11, 2, 9, 0), "b"}, // the handoff is 09:00 local, 14:00 UTC, not 13:00 UTC
		{ny(2026, 11, 9, 9, 0), "c"},
		{ny(2026, 11, 16, 9, 0), "a"}, // wraps round
		{ny(2026, 11, 23, 9, 0), "b"},
	}
	for _, c := range cases {
		if got := who(t, s, nil, c.at); got != c.want {
			t.Errorf("at %s: got %q, want %q", c.at.Format(time.RFC3339), got, c.want)
		}
	}
	// The same instant that is 08:30 local on 2 Nov is 13:30 UTC; a 168-hour rotation would already
	// have handed over. Pin it so the wall-clock behaviour cannot silently regress.
	if got := who(t, s, nil, utc("2026-11-02T13:30:00Z")); got != "a" {
		t.Fatalf("13:30Z on 2 Nov = %q, want a", got)
	}
}

func TestDailyRotationAcrossSpringForward(t *testing.T) {
	s := domain.Schedule{ID: "s", Name: "Daily", Timezone: "America/New_York", Layers: []domain.Layer{{
		Name: "d", Participants: []string{"a", "b"}, Start: ny(2026, 3, 2, 9, 0), Rotation: domain.Rotation{Every: 1, Unit: "days"},
	}}}
	// 8 Mar 2026: clocks go forward. Day 6 starts at 09:00 EDT = 13:00Z (a); day 5 ends there.
	if got := who(t, s, nil, utc("2026-03-08T12:59:00Z")); got != "b" {
		t.Errorf("12:59Z = %q, want b (day 5)", got)
	}
	if got := who(t, s, nil, utc("2026-03-08T13:00:00Z")); got != "a" {
		t.Errorf("13:00Z = %q, want a (day 6 starts at 09:00 local)", got)
	}
}

func TestHourlyRotationIsAbsolute(t *testing.T) {
	s := domain.Schedule{ID: "s", Name: "12h", Timezone: "UTC", Layers: []domain.Layer{{
		Name: "h", Participants: []string{"x", "y"}, Start: utc("2026-11-04T00:00:00Z"), Rotation: domain.Rotation{Every: 12, Unit: "hours"},
	}}}
	for at, want := range map[string]string{
		"2026-11-04T00:00:00Z": "x", "2026-11-04T11:59:59Z": "x", "2026-11-04T12:00:00Z": "y", "2026-11-05T00:00:00Z": "x", "2026-11-05T12:00:00Z": "y",
	} {
		if got := who(t, s, nil, utc(at)); got != want {
			t.Errorf("%s = %q, want %q", at, got, want)
		}
	}
}

func night() domain.Layer {
	return domain.Layer{Name: "night", Participants: []string{"n"}, Start: ny(2026, 1, 1, 0, 0), Rotation: domain.Rotation{Every: 1, Unit: "days"},
		Window: &domain.Window{From: "22:00", To: "06:00", Days: []int{1, 2, 3, 4, 5}}} // Mon-Fri evenings, running into the next morning
}

func TestOvernightWindowBelongsToTheDayItStartsOn(t *testing.T) {
	s := domain.Schedule{ID: "s", Name: "Nights", Timezone: "America/New_York", Layers: []domain.Layer{night()}}
	cases := []struct {
		name string
		at   time.Time
		want string
	}{
		{"Mon 23:00 (window opened Mon)", ny(2026, 11, 2, 23, 0), "n"},
		{"Tue 03:00 (opened Mon)", ny(2026, 11, 3, 3, 0), "n"},
		{"Tue 06:00 (closed)", ny(2026, 11, 3, 6, 0), ""},
		{"Tue 12:00 (daytime)", ny(2026, 11, 3, 12, 0), ""},
		{"Sat 03:00 (opened Fri)", ny(2026, 11, 7, 3, 0), "n"},
		{"Sat 23:00 (Saturday is not a window day)", ny(2026, 11, 7, 23, 0), ""},
		{"Sun 03:00 (would have opened Sat)", ny(2026, 11, 8, 3, 0), ""},
		{"Mon 03:00 (would have opened Sun)", ny(2026, 11, 2, 3, 0), ""},
	}
	for _, c := range cases {
		if got := who(t, s, nil, c.at); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestSameDayWindow(t *testing.T) {
	l := domain.Layer{Name: "day", Participants: []string{"d"}, Start: ny(2026, 1, 1, 0, 0), Rotation: domain.Rotation{Every: 1, Unit: "days"},
		Window: &domain.Window{From: "08:00", To: "18:00", Days: []int{1, 2, 3, 4, 5}}}
	s := domain.Schedule{ID: "s", Name: "Days", Timezone: "America/New_York", Layers: []domain.Layer{l}}
	for _, c := range []struct {
		at   time.Time
		want string
	}{
		{ny(2026, 11, 2, 7, 59), ""}, {ny(2026, 11, 2, 8, 0), "d"}, {ny(2026, 11, 2, 17, 59), "d"}, {ny(2026, 11, 2, 18, 0), ""}, {ny(2026, 11, 7, 12, 0), ""},
	} {
		if got := who(t, s, nil, c.at); got != c.want {
			t.Errorf("%s = %q, want %q", c.at.Format(time.RFC3339), got, c.want)
		}
	}
}

func TestHigherLayerWinsOnlyWhileItHasSomeoneOnShift(t *testing.T) {
	s := weekly()
	s.Layers = append([]domain.Layer{night()}, s.Layers...)
	sh, _ := Who(s, nil, ny(2026, 11, 2, 23, 0))
	if sh.Contact != "n" || sh.Source != "layer:night" {
		t.Fatalf("night layer should win in its window: %+v", sh)
	}
	sh, _ = Who(s, nil, ny(2026, 11, 3, 12, 0))
	if sh.Contact != "b" || sh.Source != "layer:primary" {
		t.Fatalf("outside the window the primary layer covers: %+v", sh)
	}
}

func TestOverridesBeatLayersAndAreExclusiveAtTheEnd(t *testing.T) {
	s := weekly()
	ov := domain.Override{ID: "o1", ScheduleID: "s1", Contact: "z", From: utc("2026-11-03T00:00:00Z"), To: utc("2026-11-04T00:00:00Z")}
	if sh, _ := Who(s, []domain.Override{ov}, utc("2026-11-03T12:00:00Z")); sh.Contact != "z" || sh.Source != "override" {
		t.Fatalf("%+v", sh)
	}
	if got := who(t, s, []domain.Override{ov}, utc("2026-11-04T00:00:00Z")); got != "b" {
		t.Fatalf("an override ends at its To instant, got %q", got)
	}
	// Another schedule's override is ignored.
	other := ov
	other.ScheduleID = "s2"
	if got := who(t, s, []domain.Override{other}, utc("2026-11-03T12:00:00Z")); got != "b" {
		t.Fatalf("foreign override applied: %q", got)
	}
	// Overlap: the later start wins, regardless of list order.
	later := domain.Override{ID: "o2", ScheduleID: "s1", Contact: "y", From: utc("2026-11-03T06:00:00Z"), To: utc("2026-11-03T18:00:00Z")}
	for _, list := range [][]domain.Override{{ov, later}, {later, ov}} {
		if got := who(t, s, list, utc("2026-11-03T12:00:00Z")); got != "y" {
			t.Fatalf("later override should win, got %q", got)
		}
	}
}

func TestFallbackCoversGaps(t *testing.T) {
	s := weekly()
	if _, ok := Who(s, nil, ny(2026, 10, 1, 12, 0)); ok {
		t.Fatal("nobody is on call before the schedule starts and there is no fallback")
	}
	s.Fallback = "f"
	sh, ok := Who(s, nil, ny(2026, 10, 1, 12, 0))
	if !ok || sh.Contact != "f" || sh.Source != "fallback" {
		t.Fatalf("%+v %v", sh, ok)
	}
}

func TestShiftsListsHandoffsAndMerges(t *testing.T) {
	s := weekly()
	got := Shifts(s, nil, ny(2026, 10, 26, 9, 0), ny(2026, 11, 16, 9, 0))
	if len(got) != 3 {
		t.Fatalf("want 3 weekly shifts, got %+v", got)
	}
	for i, want := range []string{"a", "b", "c"} {
		if got[i].Contact != want {
			t.Errorf("shift %d = %s", i, got[i].Contact)
		}
	}
	if !got[0].To.Equal(utc("2026-11-02T14:00:00Z")) || !got[1].To.Equal(utc("2026-11-09T14:00:00Z")) {
		t.Fatalf("handoffs should be 09:00 local (14:00Z after DST): %v %v", got[0].To, got[1].To)
	}
	// Contiguous: no gaps or overlaps.
	for i := 1; i < len(got); i++ {
		if !got[i].From.Equal(got[i-1].To) {
			t.Fatalf("gap between shifts %d and %d", i-1, i)
		}
	}

	// One person on a 12-hour rotation is one long shift, not many.
	solo := domain.Schedule{ID: "s", Name: "solo", Timezone: "UTC", Layers: []domain.Layer{{Name: "l", Participants: []string{"x"}, Start: utc("2026-11-01T00:00:00Z"), Rotation: domain.Rotation{Every: 12, Unit: "hours"}}}}
	if m := Shifts(solo, nil, utc("2026-11-02T00:00:00Z"), utc("2026-11-09T00:00:00Z")); len(m) != 1 {
		t.Fatalf("shifts for the same person must merge: %+v", m)
	}

	// An override splits the shift it sits in.
	ov := []domain.Override{{ID: "o", ScheduleID: "s1", Contact: "z", From: utc("2026-10-28T00:00:00Z"), To: utc("2026-10-29T00:00:00Z")}}
	sp := Shifts(s, ov, ny(2026, 10, 26, 9, 0), ny(2026, 11, 2, 9, 0))
	if len(sp) != 3 || sp[0].Contact != "a" || sp[1].Contact != "z" || sp[1].Source != "override" || sp[2].Contact != "a" {
		t.Fatalf("override should interrupt a's week: %+v", sp)
	}
	if Shifts(s, nil, utc("2026-11-02T00:00:00Z"), utc("2026-11-01T00:00:00Z")) != nil {
		t.Fatal("an empty range has no shifts")
	}
}

func TestValidate(t *testing.T) {
	known := func(id string) bool { return id == "a" || id == "b" }
	good := func() domain.Schedule {
		return domain.Schedule{Name: "ok", Timezone: "Europe/Berlin", Layers: []domain.Layer{{Name: "l", Participants: []string{"a", "b"}, Start: utc("2026-11-01T00:00:00Z"), Rotation: domain.Rotation{Every: 1, Unit: "days"}}}}
	}
	if err := Validate(good(), known); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*domain.Schedule){
		"no name":        func(s *domain.Schedule) { s.Name = " " },
		"bad timezone":   func(s *domain.Schedule) { s.Timezone = "Mars/Olympus" },
		"empty timezone": func(s *domain.Schedule) { s.Timezone = "" },
		"no layers":      func(s *domain.Schedule) { s.Layers = nil },
		"no people":      func(s *domain.Schedule) { s.Layers[0].Participants = nil },
		"unknown person": func(s *domain.Schedule) { s.Layers[0].Participants = []string{"a", "ghost"} },
		"no start":       func(s *domain.Schedule) { s.Layers[0].Start = time.Time{} },
		"zero rotation":  func(s *domain.Schedule) { s.Layers[0].Rotation.Every = 0 },
		"bad unit":       func(s *domain.Schedule) { s.Layers[0].Rotation.Unit = "weeks" },
		"bad window":     func(s *domain.Schedule) { s.Layers[0].Window = &domain.Window{From: "9am", To: "17:00"} },
		"empty window":   func(s *domain.Schedule) { s.Layers[0].Window = &domain.Window{From: "09:00", To: "09:00"} },
		"bad weekday": func(s *domain.Schedule) {
			s.Layers[0].Window = &domain.Window{From: "09:00", To: "17:00", Days: []int{7}}
		},
		"unknown fallback": func(s *domain.Schedule) { s.Fallback = "ghost" },
	} {
		s := good()
		mut(&s)
		if err := Validate(s, known); err == nil {
			t.Errorf("%s: accepted", name)
		} else if strings.TrimSpace(err.Error()) == "" {
			t.Errorf("%s: empty message", name)
		}
	}
}
