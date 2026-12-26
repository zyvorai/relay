// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/oncall"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// ErrOnCallInvalid wraps a validation failure whose message is safe to show to the caller.
var ErrOnCallInvalid = errors.New("invalid on-call configuration")

// InUseError means something cannot be deleted because other configuration still refers to it.
type InUseError struct {
	What string
	Refs []string
}

func (e *InUseError) Error() string {
	return fmt.Sprintf("%s is still used by %s; remove it there first", e.What, strings.Join(e.Refs, ", "))
}

func invalid(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrOnCallInvalid, fmt.Sprintf(format, a...))
}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,63}$`)
var channelPattern = regexp.MustCompile(`^[a-z0-9_-]{1,32}$`)

func putDoc[T any](ctx context.Context, s *Service, kind, tenant, id string, v T) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return s.Store.PutOnCallDoc(ctx, kind, tenant, id, b)
}

func getDoc[T any](ctx context.Context, s *Service, kind, tenant, id string) (T, error) {
	var v T
	b, err := s.Store.GetOnCallDoc(ctx, kind, tenant, id)
	if err != nil {
		return v, err
	}
	err = json.Unmarshal(b, &v)
	return v, err
}

func listDocs[T any](ctx context.Context, s *Service, kind, tenant string) ([]T, error) {
	raw, err := s.Store.ListOnCallDocs(ctx, kind, tenant)
	if err != nil {
		return nil, err
	}
	out := make([]T, 0, len(raw))
	for _, b := range raw {
		var v T
		if json.Unmarshal(b, &v) == nil {
			out = append(out, v)
		}
	}
	return out, nil
}

// ---- contacts ----

func (s *Service) ListContacts(ctx context.Context, tenant string) ([]domain.Contact, error) {
	return listDocs[domain.Contact](ctx, s, store.OnCallContact, tenant)
}

func (s *Service) GetContact(ctx context.Context, tenant, id string) (domain.Contact, error) {
	return getDoc[domain.Contact](ctx, s, store.OnCallContact, tenant, id)
}

// PutContact creates or replaces the contact with c.ID.
func (s *Service) PutContact(ctx context.Context, c domain.Contact) (domain.Contact, error) {
	c.Name = strings.TrimSpace(c.Name)
	if !idPattern.MatchString(c.ID) {
		return c, invalid("id must be lowercase letters, digits, - or _ (up to 64 characters)")
	}
	if c.Name == "" || len(c.Name) > 100 {
		return c, invalid("name is required (up to 100 characters)")
	}
	clean := map[string]string{}
	for ch, addr := range c.Channels {
		ch, addr = strings.ToLower(strings.TrimSpace(ch)), strings.TrimSpace(addr)
		if addr == "" {
			continue
		}
		if !channelPattern.MatchString(ch) {
			return c, invalid("channel name %q is not valid", ch)
		}
		if len(addr) > 512 {
			return c, invalid("the address for %s is too long", ch)
		}
		clean[ch] = addr
	}
	if len(clean) == 0 {
		return c, invalid("a contact needs at least one channel address (for example sms or email)")
	}
	c.Channels = clean
	if q := c.QuietHours; q != nil {
		if _, err := time.LoadLocation(q.Timezone); err != nil || q.Timezone == "" {
			return c, invalid("quiet_hours.timezone %q is not an IANA time zone name (for example Europe/Berlin)", q.Timezone)
		}
		if err := oncall.ValidateWindow(q.Window); err != nil {
			return c, invalid("quiet_hours: %s", err.Error())
		}
	}
	for i, p := range c.Preferred {
		p = strings.ToLower(strings.TrimSpace(p))
		if _, ok := clean[p]; !ok {
			return c, invalid("preferred channel %q has no address on this contact", p)
		}
		c.Preferred[i] = p
	}
	now := s.Now()
	if old, err := s.GetContact(ctx, c.TenantID, c.ID); err == nil {
		c.CreatedAt = old.CreatedAt
	} else {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	return c, putDoc(ctx, s, store.OnCallContact, c.TenantID, c.ID, c)
}

func (s *Service) DeleteContact(ctx context.Context, tenant, id string) error {
	if _, err := s.GetContact(ctx, tenant, id); err != nil {
		return err
	}
	var refs []string
	teams, _ := s.ListTeams(ctx, tenant)
	for _, t := range teams {
		for _, m := range t.Members {
			if m == id {
				refs = append(refs, "team "+t.ID)
				break
			}
		}
	}
	scheds, _ := s.ListSchedules(ctx, tenant)
	for _, sc := range scheds {
		if sc.Fallback == id {
			refs = append(refs, "schedule "+sc.ID+" (fallback)")
		}
		for _, l := range sc.Layers {
			if contains(l.Participants, id) {
				refs = append(refs, "schedule "+sc.ID)
				break
			}
		}
	}
	refs = append(refs, s.policyRefs(ctx, tenant, domain.TargetContact, id)...)
	if len(refs) > 0 {
		return &InUseError{What: "contact " + id, Refs: refs}
	}
	return s.Store.DeleteOnCallDoc(ctx, store.OnCallContact, tenant, id)
}

// ---- teams ----

func (s *Service) ListTeams(ctx context.Context, tenant string) ([]domain.Team, error) {
	return listDocs[domain.Team](ctx, s, store.OnCallTeam, tenant)
}

func (s *Service) GetTeam(ctx context.Context, tenant, id string) (domain.Team, error) {
	return getDoc[domain.Team](ctx, s, store.OnCallTeam, tenant, id)
}

func (s *Service) PutTeam(ctx context.Context, t domain.Team) (domain.Team, error) {
	t.Name = strings.TrimSpace(t.Name)
	if !idPattern.MatchString(t.ID) {
		return t, invalid("id must be lowercase letters, digits, - or _ (up to 64 characters)")
	}
	if t.Name == "" || len(t.Name) > 100 {
		return t, invalid("name is required (up to 100 characters)")
	}
	if len(t.Members) == 0 || len(t.Members) > 200 {
		return t, invalid("a team needs between 1 and 200 members")
	}
	seen := map[string]bool{}
	for _, m := range t.Members {
		if seen[m] {
			return t, invalid("contact %q is listed twice", m)
		}
		seen[m] = true
		if _, err := s.GetContact(ctx, t.TenantID, m); err != nil {
			return t, invalid("contact %q does not exist", m)
		}
	}
	now := s.Now()
	if old, err := s.GetTeam(ctx, t.TenantID, t.ID); err == nil {
		t.CreatedAt = old.CreatedAt
	} else {
		t.CreatedAt = now
	}
	t.UpdatedAt = now
	return t, putDoc(ctx, s, store.OnCallTeam, t.TenantID, t.ID, t)
}

func (s *Service) DeleteTeam(ctx context.Context, tenant, id string) error {
	if _, err := s.GetTeam(ctx, tenant, id); err != nil {
		return err
	}
	if refs := s.policyRefs(ctx, tenant, domain.TargetTeam, id); len(refs) > 0 {
		return &InUseError{What: "team " + id, Refs: refs}
	}
	return s.Store.DeleteOnCallDoc(ctx, store.OnCallTeam, tenant, id)
}

// ---- schedules and overrides ----

func (s *Service) ListSchedules(ctx context.Context, tenant string) ([]domain.Schedule, error) {
	return listDocs[domain.Schedule](ctx, s, store.OnCallSchedule, tenant)
}

func (s *Service) GetSchedule(ctx context.Context, tenant, id string) (domain.Schedule, error) {
	return getDoc[domain.Schedule](ctx, s, store.OnCallSchedule, tenant, id)
}

func (s *Service) PutSchedule(ctx context.Context, sc domain.Schedule) (domain.Schedule, error) {
	sc.Name = strings.TrimSpace(sc.Name)
	if !idPattern.MatchString(sc.ID) {
		return sc, invalid("id must be lowercase letters, digits, - or _ (up to 64 characters)")
	}
	contacts, err := s.ListContacts(ctx, sc.TenantID)
	if err != nil {
		return sc, err
	}
	known := map[string]bool{}
	for _, c := range contacts {
		known[c.ID] = true
	}
	if err := oncall.Validate(sc, func(id string) bool { return known[id] }); err != nil {
		return sc, fmt.Errorf("%w: %s", ErrOnCallInvalid, err.Error())
	}
	now := s.Now()
	if old, err := s.GetSchedule(ctx, sc.TenantID, sc.ID); err == nil {
		sc.CreatedAt = old.CreatedAt
	} else {
		sc.CreatedAt = now
	}
	sc.UpdatedAt = now
	return sc, putDoc(ctx, s, store.OnCallSchedule, sc.TenantID, sc.ID, sc)
}

func (s *Service) DeleteSchedule(ctx context.Context, tenant, id string) error {
	if _, err := s.GetSchedule(ctx, tenant, id); err != nil {
		return err
	}
	if refs := s.policyRefs(ctx, tenant, domain.TargetSchedule, id); len(refs) > 0 {
		return &InUseError{What: "schedule " + id, Refs: refs}
	}
	ovs, _ := s.ListOverrides(ctx, tenant, id)
	for _, o := range ovs {
		_ = s.Store.DeleteOnCallDoc(ctx, store.OnCallOverride, tenant, o.ID)
	}
	return s.Store.DeleteOnCallDoc(ctx, store.OnCallSchedule, tenant, id)
}

// ListOverrides returns the overrides of one schedule, soonest first.
func (s *Service) ListOverrides(ctx context.Context, tenant, scheduleID string) ([]domain.Override, error) {
	all, err := listDocs[domain.Override](ctx, s, store.OnCallOverride, tenant)
	if err != nil {
		return nil, err
	}
	out := all[:0]
	for _, o := range all {
		if o.ScheduleID == scheduleID {
			out = append(out, o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].From.Before(out[j].From) })
	return out, nil
}

// AddOverride puts a contact on call for [From, To) on a schedule.
func (s *Service) AddOverride(ctx context.Context, o domain.Override) (domain.Override, error) {
	if _, err := s.GetSchedule(ctx, o.TenantID, o.ScheduleID); err != nil {
		return o, err
	}
	if _, err := s.GetContact(ctx, o.TenantID, o.Contact); err != nil {
		return o, invalid("contact %q does not exist", o.Contact)
	}
	if o.From.IsZero() || o.To.IsZero() || !o.To.After(o.From) {
		return o, invalid("an override needs from and to, with to after from")
	}
	if o.To.Sub(o.From) > 366*24*time.Hour {
		return o, invalid("an override can cover at most a year")
	}
	if len(o.Note) > 300 {
		return o, invalid("note is longer than 300 characters")
	}
	o.ID = domain.NewID("ovr")
	o.CreatedAt = s.Now()
	return o, putDoc(ctx, s, store.OnCallOverride, o.TenantID, o.ID, o)
}

func (s *Service) DeleteOverride(ctx context.Context, tenant, scheduleID, id string) error {
	o, err := getDoc[domain.Override](ctx, s, store.OnCallOverride, tenant, id)
	if err != nil {
		return err
	}
	if o.ScheduleID != scheduleID {
		return store.ErrNotFound
	}
	return s.Store.DeleteOnCallDoc(ctx, store.OnCallOverride, tenant, id)
}

// OnCallAt says who is on call on a schedule at the given moment.
func (s *Service) OnCallAt(ctx context.Context, tenant, scheduleID string, at time.Time) (oncall.Shift, bool, error) {
	sc, err := s.GetSchedule(ctx, tenant, scheduleID)
	if err != nil {
		return oncall.Shift{}, false, err
	}
	ovs, err := s.ListOverrides(ctx, tenant, scheduleID)
	if err != nil {
		return oncall.Shift{}, false, err
	}
	sh, ok := oncall.Who(sc, ovs, at)
	return sh, ok, nil
}

// ShiftsBetween lists who is on call across a range, for previews.
func (s *Service) ShiftsBetween(ctx context.Context, tenant, scheduleID string, from, to time.Time) ([]oncall.Shift, error) {
	sc, err := s.GetSchedule(ctx, tenant, scheduleID)
	if err != nil {
		return nil, err
	}
	ovs, err := s.ListOverrides(ctx, tenant, scheduleID)
	if err != nil {
		return nil, err
	}
	return oncall.Shifts(sc, ovs, from, to), nil
}

// ---- targets ----

// ValidateTargets checks that every target names something that exists, so a policy cannot be
// saved pointing at a person or schedule that is not there.
func (s *Service) ValidateTargets(ctx context.Context, tenant string, ts []domain.Target) error {
	if len(ts) > 20 {
		return invalid("a step can have at most 20 targets")
	}
	for _, t := range ts {
		var err error
		switch t.Kind {
		case domain.TargetContact:
			_, err = s.GetContact(ctx, tenant, t.ID)
		case domain.TargetTeam:
			_, err = s.GetTeam(ctx, tenant, t.ID)
		case domain.TargetSchedule:
			_, err = s.GetSchedule(ctx, tenant, t.ID)
		default:
			return invalid("target kind must be contact, team or schedule (got %q)", t.Kind)
		}
		if err != nil {
			return invalid("%s %q does not exist", t.Kind, t.ID)
		}
	}
	return nil
}

// ResolveTargets turns targets into the contacts to notify right now. Disabled contacts are
// skipped and a person named twice is told once. notes says, in words, anything that left
// nobody to notify, so the timeline can show why a page went to a fallback.
func (s *Service) ResolveTargets(ctx context.Context, tenant string, ts []domain.Target, at time.Time) (contacts []domain.Contact, notes []string) {
	seen := map[string]bool{}
	add := func(id, why string) {
		if seen[id] {
			return
		}
		c, err := s.GetContact(ctx, tenant, id)
		if err != nil {
			notes = append(notes, fmt.Sprintf("%s: contact %q no longer exists", why, id))
			return
		}
		if !c.Enabled {
			notes = append(notes, fmt.Sprintf("%s: %s is switched off", why, c.Name))
			return
		}
		seen[id] = true
		contacts = append(contacts, c)
	}
	for _, t := range ts {
		switch t.Kind {
		case domain.TargetContact:
			add(t.ID, "contact "+t.ID)
		case domain.TargetTeam:
			team, err := s.GetTeam(ctx, tenant, t.ID)
			if err != nil {
				notes = append(notes, fmt.Sprintf("team %q no longer exists", t.ID))
				continue
			}
			for _, m := range team.Members {
				add(m, "team "+team.ID)
			}
		case domain.TargetSchedule:
			sh, ok, err := s.OnCallAt(ctx, tenant, t.ID, at)
			if err != nil {
				notes = append(notes, fmt.Sprintf("schedule %q no longer exists", t.ID))
				continue
			}
			if !ok {
				notes = append(notes, fmt.Sprintf("schedule %s has nobody on call right now", t.ID))
				continue
			}
			add(sh.Contact, "schedule "+t.ID+" ("+sh.Source+")")
		}
	}
	return contacts, notes
}

// policyRefs lists the policies that target the given contact, team or schedule.
func (s *Service) policyRefs(ctx context.Context, tenant, kind, id string) []string {
	ps, err := s.Store.ListPolicies(ctx, tenant)
	if err != nil {
		return nil
	}
	has := func(ts []domain.Target) bool {
		for _, t := range ts {
			if t.Kind == kind && t.ID == id {
				return true
			}
		}
		return false
	}
	var refs []string
	for _, p := range ps {
		hit := has(p.InitialTargets)
		for _, e := range p.Escalations {
			hit = hit || has(e.Targets)
		}
		if hit {
			refs = append(refs, "policy "+p.ID)
		}
	}
	return refs
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
