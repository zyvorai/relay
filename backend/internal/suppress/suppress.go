// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package suppress decides whether an event should page anyone: whether a silence or maintenance
// window covers it, whether it is a repeat of an event that already paged, or whether a related
// open event explains it. It is pure; the service supplies the events to compare against.
package suppress

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/oncall"
)

// MaxSilence bounds how long a silence can run, so a forgotten one cannot mute alerts for good.
const MaxSilence = 31 * 24 * time.Hour

// Field reads the value a matcher key names from an event. The second result is false when the
// event does not have that field.
func Field(e domain.Event, key string) (string, bool) {
	switch key {
	case "type":
		return e.Type, true
	case "severity":
		return e.Severity, true
	case "source":
		return e.Source, true
	}
	if k, ok := strings.CutPrefix(key, "tag."); ok {
		v, ok := e.Tags[k]
		return v, ok
	}
	if k, ok := strings.CutPrefix(key, "data."); ok {
		v, ok := e.Data[k]
		if !ok || v == nil {
			return "", false
		}
		return fmt.Sprint(v), true
	}
	return "", false
}

// ValidKey reports whether key is something Field can read.
func ValidKey(key string) bool {
	switch key {
	case "type", "severity", "source":
		return true
	}
	for _, p := range []string{"tag.", "data."} {
		if k, ok := strings.CutPrefix(key, p); ok && k != "" && len(k) <= 64 && !strings.ContainsAny(k, " \t\n") {
			return true
		}
	}
	return false
}

// ValidateMatchers checks a non-empty list of matchers.
func ValidateMatchers(ms []domain.Matcher) error {
	if len(ms) == 0 {
		return errors.New("at least one matcher is required; an empty list would match every event")
	}
	if len(ms) > 20 {
		return errors.New("at most 20 matchers")
	}
	for _, m := range ms {
		if !ValidKey(m.Key) {
			return fmt.Errorf("matcher key %q must be type, severity, source, tag.<name> or data.<name>", m.Key)
		}
		switch m.Op {
		case "=", "!=":
		case "glob", "!glob":
			if _, err := path.Match(m.Value, ""); err != nil {
				return fmt.Errorf("matcher pattern %q is not valid", m.Value)
			}
		default:
			return fmt.Errorf("matcher op %q must be =, !=, glob or !glob", m.Op)
		}
		if len(m.Value) > 200 {
			return errors.New("matcher value is longer than 200 characters")
		}
	}
	return nil
}

// Matches reports whether the event satisfies every matcher.
func Matches(ms []domain.Matcher, e domain.Event) bool {
	for _, m := range ms {
		v, has := Field(e, m.Key)
		var ok bool
		switch m.Op {
		case "=":
			ok = has && v == m.Value
		case "!=":
			ok = !has || v != m.Value
		case "glob":
			ok = has && globMatch(m.Value, v)
		case "!glob":
			ok = !has || !globMatch(m.Value, v)
		}
		if !ok {
			return false
		}
	}
	return true
}

func globMatch(pattern, v string) bool { ok, _ := path.Match(pattern, v); return ok }

// ValidateSilence checks a silence before it is stored. now is when it is being created.
func ValidateSilence(s domain.Silence, now time.Time) error {
	if err := ValidateMatchers(s.Matchers); err != nil {
		return err
	}
	if strings.TrimSpace(s.Reason) == "" {
		return errors.New("a reason is required, so whoever reads the timeline knows why nobody was paged")
	}
	if len(s.Reason) > 300 || len(s.Name) > 100 {
		return errors.New("reason is limited to 300 characters and name to 100")
	}
	from := s.From
	if from.IsZero() {
		from = now
	}
	if s.To.IsZero() {
		return errors.New("a silence needs an end time (to)")
	}
	if !s.To.After(from) {
		return errors.New("to must be after from")
	}
	if s.To.Sub(from) > MaxSilence {
		return errors.New("a silence can cover at most 31 days; create a new one when it ends")
	}
	if s.Recurring != nil {
		if err := oncall.ValidateWindow(*s.Recurring); err != nil {
			return err
		}
		if _, err := time.LoadLocation(s.Timezone); err != nil || s.Timezone == "" {
			return fmt.Errorf("timezone %q is not an IANA time zone name", s.Timezone)
		}
	}
	return nil
}

// SilenceActive reports whether the silence covers the instant at.
func SilenceActive(s domain.Silence, at time.Time) bool {
	if !s.From.IsZero() && at.Before(s.From) {
		return false
	}
	if !s.To.IsZero() && !at.Before(s.To) {
		return false
	}
	if s.Recurring != nil {
		loc, err := time.LoadLocation(s.Timezone)
		if err != nil {
			return false
		}
		return oncall.WindowActive(*s.Recurring, loc, at)
	}
	return true
}

// GroupKey identifies the group an event belongs to under a policy's group_by keys. ok is false
// when the policy does not group. A key the event lacks is part of the identity (it differs from an
// empty value), so alerts with and without a label do not collapse into one.
func GroupKey(by []string, e domain.Event) (string, bool) {
	if len(by) == 0 {
		return "", false
	}
	h := sha256.New()
	for _, k := range by {
		v, has := Field(e, k)
		fmt.Fprintf(h, "%s\x00%t\x00%s\x00", k, has, v)
	}
	return hex.EncodeToString(h.Sum(nil))[:16], true
}

// Before orders events by acceptance then id, the same way for every worker, so concurrent
// workers agree on which event of a group came first.
func Before(a, b domain.Event) bool {
	if !a.AcceptedAt.Equal(b.AcceptedAt) {
		return a.AcceptedAt.Before(b.AcceptedAt)
	}
	return a.ID < b.ID
}

// Inhibits reports whether the rule suppresses target because of source: the source matches the
// rule's source matchers, the target matches its target matchers, and every Equal key has the same
// value on both (and exists on both).
func Inhibits(r domain.InhibitRule, source, target domain.Event) bool {
	if !r.Enabled || source.ID == target.ID {
		return false
	}
	if !Matches(r.Source, source) || !Matches(r.Target, target) {
		return false
	}
	for _, k := range r.Equal {
		a, okA := Field(source, k)
		b, okB := Field(target, k)
		if !okA || !okB || a != b {
			return false
		}
	}
	return true
}
