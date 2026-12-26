// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package suppress

import (
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func ev(id, typ, sev string, tags map[string]string, data map[string]any) domain.Event {
	return domain.Event{ID: id, Type: typ, Severity: sev, Source: "alertmanager", Tags: tags, Data: data, AcceptedAt: time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)}
}

func TestFieldReadsTheNamedPlace(t *testing.T) {
	e := ev("e", "alert.HighTemp", "critical", map[string]string{"site": "north"}, map[string]any{"zone": "A4", "n": 7, "nil": nil})
	for key, want := range map[string]string{"type": "alert.HighTemp", "severity": "critical", "source": "alertmanager", "tag.site": "north", "data.zone": "A4", "data.n": "7"} {
		if got, ok := Field(e, key); !ok || got != want {
			t.Errorf("%s = %q,%v want %q", key, got, ok, want)
		}
	}
	for _, key := range []string{"tag.missing", "data.missing", "data.nil", "bogus", "state"} {
		if _, ok := Field(e, key); ok {
			t.Errorf("%s should be absent", key)
		}
	}
}

func TestMatchers(t *testing.T) {
	e := ev("e", "hvac.filter.dirty", "high", map[string]string{"site": "north"}, map[string]any{"zone": "A4"})
	cases := []struct {
		name string
		ms   []domain.Matcher
		want bool
	}{
		{"equal", []domain.Matcher{{Key: "severity", Op: "=", Value: "high"}}, true},
		{"not equal", []domain.Matcher{{Key: "severity", Op: "!=", Value: "high"}}, false},
		{"glob", []domain.Matcher{{Key: "type", Op: "glob", Value: "hvac.*"}}, true},
		{"glob miss", []domain.Matcher{{Key: "type", Op: "glob", Value: "fire.*"}}, false},
		{"not glob", []domain.Matcher{{Key: "type", Op: "!glob", Value: "fire.*"}}, true},
		{"all must match", []domain.Matcher{{Key: "type", Op: "glob", Value: "hvac.*"}, {Key: "tag.site", Op: "=", Value: "south"}}, false},
		{"all match", []domain.Matcher{{Key: "type", Op: "glob", Value: "hvac.*"}, {Key: "tag.site", Op: "=", Value: "north"}, {Key: "data.zone", Op: "=", Value: "A4"}}, true},
		{"missing key never equals", []domain.Matcher{{Key: "tag.floor", Op: "=", Value: ""}}, false},
		{"missing key is not-equal", []domain.Matcher{{Key: "tag.floor", Op: "!=", Value: "3"}}, true},
		{"missing key is not-glob", []domain.Matcher{{Key: "data.floor", Op: "!glob", Value: "*"}}, true},
	}
	for _, c := range cases {
		if got := Matches(c.ms, e); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

func TestValidateMatchers(t *testing.T) {
	if err := ValidateMatchers([]domain.Matcher{{Key: "type", Op: "glob", Value: "hvac.*"}, {Key: "tag.site", Op: "=", Value: "n"}}); err != nil {
		t.Fatal(err)
	}
	for name, ms := range map[string][]domain.Matcher{
		"empty (would mute everything)": nil,
		"bad key":                       {{Key: "state", Op: "=", Value: "x"}},
		"empty tag name":                {{Key: "tag.", Op: "=", Value: "x"}},
		"bad op":                        {{Key: "type", Op: "~", Value: "x"}},
		"bad pattern":                   {{Key: "type", Op: "glob", Value: "["}},
		"too long":                      {{Key: "type", Op: "=", Value: strings.Repeat("x", 201)}},
	} {
		if ValidateMatchers(ms) == nil {
			t.Errorf("%s accepted", name)
		}
	}
}

func TestSilenceValidationAndActivity(t *testing.T) {
	now := time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
	ok := domain.Silence{Matchers: []domain.Matcher{{Key: "tag.site", Op: "=", Value: "north"}}, Reason: "pump replacement", From: now, To: now.Add(4 * time.Hour)}
	if err := ValidateSilence(ok, now); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*domain.Silence){
		"no reason":   func(s *domain.Silence) { s.Reason = " " },
		"no matchers": func(s *domain.Silence) { s.Matchers = nil },
		"no end":      func(s *domain.Silence) { s.To = time.Time{} },
		"backwards":   func(s *domain.Silence) { s.To = s.From.Add(-time.Hour) },
		"too long":    func(s *domain.Silence) { s.To = s.From.Add(32 * 24 * time.Hour) },
		"bad window":  func(s *domain.Silence) { s.Recurring = &domain.Window{From: "9am", To: "17:00"}; s.Timezone = "UTC" },
		"no zone":     func(s *domain.Silence) { s.Recurring = &domain.Window{From: "01:00", To: "03:00"} },
		"bad zone": func(s *domain.Silence) {
			s.Recurring = &domain.Window{From: "01:00", To: "03:00"}
			s.Timezone = "Mars/Base"
		},
	} {
		s := ok
		mut(&s)
		if ValidateSilence(s, now) == nil {
			t.Errorf("%s accepted", name)
		}
	}
	// From defaults to now when omitted.
	noFrom := ok
	noFrom.From = time.Time{}
	if err := ValidateSilence(noFrom, now); err != nil {
		t.Fatal(err)
	}

	// One-off activity: [From, To).
	for at, want := range map[time.Time]bool{now.Add(-time.Second): false, now: true, now.Add(4*time.Hour - time.Second): true, now.Add(4 * time.Hour): false} {
		if SilenceActive(ok, at) != want {
			t.Errorf("one-off at %v want %v", at, want)
		}
	}
	// A weekly maintenance window: Tuesdays 02:00-04:00 Berlin time for the next month.
	loc, _ := time.LoadLocation("Europe/Berlin")
	weekly := domain.Silence{Matchers: ok.Matchers, Reason: "patching", From: now, To: now.Add(30 * 24 * time.Hour), Timezone: "Europe/Berlin",
		Recurring: &domain.Window{From: "02:00", To: "04:00", Days: []int{2}}}
	if err := ValidateSilence(weekly, now); err != nil {
		t.Fatal(err)
	}
	tue := time.Date(2026, 11, 10, 3, 0, 0, 0, loc) // a Tuesday
	for name, c := range map[string]struct {
		at   time.Time
		want bool
	}{
		"Tue 03:00 inside":    {tue, true},
		"Tue 04:00 closed":    {time.Date(2026, 11, 10, 4, 0, 0, 0, loc), false},
		"Wed 03:00 wrong day": {time.Date(2026, 11, 11, 3, 0, 0, 0, loc), false},
		"before From":         {time.Date(2026, 11, 3, 3, 0, 0, 0, loc), false}, // a Tuesday, but before the silence starts
		"after To":            {time.Date(2026, 12, 8, 3, 0, 0, 0, loc), false},
	} {
		if SilenceActive(weekly, c.at) != c.want {
			t.Errorf("%s: want %v", name, c.want)
		}
	}
}

func TestGroupKey(t *testing.T) {
	a := ev("a", "alert.X", "high", map[string]string{"site": "north"}, map[string]any{"zone": "A4"})
	b := ev("b", "alert.X", "info", map[string]string{"site": "north"}, map[string]any{"zone": "A4"})
	c := ev("c", "alert.X", "high", map[string]string{"site": "south"}, map[string]any{"zone": "A4"})
	d := ev("d", "alert.X", "high", nil, nil)
	if _, ok := GroupKey(nil, a); ok {
		t.Fatal("no group_by means no grouping")
	}
	ka, _ := GroupKey([]string{"type", "tag.site"}, a)
	kb, _ := GroupKey([]string{"type", "tag.site"}, b)
	kc, _ := GroupKey([]string{"type", "tag.site"}, c)
	if ka != kb || ka == kc {
		t.Fatalf("same type+site must group, different site must not: %s %s %s", ka, kb, kc)
	}
	// An absent label is not the same as an empty one.
	e1 := ev("e1", "alert.X", "high", map[string]string{"site": ""}, nil)
	k1, _ := GroupKey([]string{"tag.site"}, e1)
	k2, _ := GroupKey([]string{"tag.site"}, d)
	if k1 == k2 {
		t.Fatal("an empty tag and a missing tag must not share a group")
	}
	// Order of group_by is part of the key but values cannot be confused across keys.
	x := ev("x", "ab", "c", nil, nil)
	y := ev("y", "a", "bc", nil, nil)
	kx, _ := GroupKey([]string{"type", "severity"}, x)
	ky, _ := GroupKey([]string{"type", "severity"}, y)
	if kx == ky {
		t.Fatal("(ab,c) and (a,bc) collided")
	}
}

func TestBeforeIsAStrictTotalOrder(t *testing.T) {
	t0 := time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)
	a := domain.Event{ID: "a", AcceptedAt: t0}
	b := domain.Event{ID: "b", AcceptedAt: t0}
	c := domain.Event{ID: "c", AcceptedAt: t0.Add(time.Second)}
	if !Before(a, b) || Before(b, a) || !Before(b, c) || Before(c, a) || Before(a, a) {
		t.Fatal("ordering by time then id is broken")
	}
}

func TestInhibits(t *testing.T) {
	rule := domain.InhibitRule{ID: "r", Enabled: true,
		Source: []domain.Matcher{{Key: "type", Op: "=", Value: "site.down"}}, Target: []domain.Matcher{{Key: "type", Op: "glob", Value: "sensor.*"}}, Equal: []string{"tag.site"}}
	down := ev("d", "site.down", "critical", map[string]string{"site": "north"}, nil)
	offN := ev("o1", "sensor.offline", "warning", map[string]string{"site": "north"}, nil)
	offS := ev("o2", "sensor.offline", "warning", map[string]string{"site": "south"}, nil)
	noSite := ev("o3", "sensor.offline", "warning", nil, nil)
	if !Inhibits(rule, down, offN) {
		t.Fatal("same site must be inhibited")
	}
	if Inhibits(rule, down, offS) {
		t.Fatal("a different site must not be inhibited")
	}
	if Inhibits(rule, down, noSite) {
		t.Fatal("a missing equal label must not inhibit")
	}
	if Inhibits(rule, offN, offN) || Inhibits(rule, down, down) {
		t.Fatal("an event never inhibits itself")
	}
	if Inhibits(rule, offN, down) {
		t.Fatal("the rule is directional")
	}
	rule.Enabled = false
	if Inhibits(rule, down, offN) {
		t.Fatal("a disabled rule inhibits nothing")
	}
}
