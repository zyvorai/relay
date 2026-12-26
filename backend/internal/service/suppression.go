// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/suppress"
)

const (
	defaultGroupWindow = 300 * time.Second
	maxGroupWindow     = 24 * time.Hour
	inhibitLookback    = 24 * time.Hour
	suppressScanLimit  = 500
)

// open reports whether an event can still explain or lead others: it is not finished and was
// not itself suppressed (a suppressed event never pages, so it cannot be the reason for anything).
func open(e domain.Event) bool {
	return !domain.IsTerminalState(e.State) && e.State != domain.StateSuppressed
}

// suppressEvent decides, at the publish stage, whether e should page anyone. When it should not,
// the event stays accepted and visible: it is marked suppressed, the reason goes on its timeline
// and in a tag, and no notification, acknowledgement timer or automatic approval is started. It
// returns true when it suppressed the event.
//
// Order: a silence wins over inhibition, which wins over grouping, so the reason shown is the most
// deliberate one. Nothing here can lose an event; the worst a mistake does is page too much or too little,
// and "Send notification again" on the event pages by hand.
func (s *Service) suppressEvent(ctx context.Context, e domain.Event, p domain.Policy) bool {
	now := s.Now()
	kind, by, why := "", "", ""

	if sil, ok := s.matchingSilence(ctx, e, now); ok {
		who := sil.ID
		if sil.Name != "" {
			who = sil.Name
		}
		kind, by, why = "silence", "silence:"+sil.ID, fmt.Sprintf("Silenced by %s: %s", who, sil.Reason)
	} else if rule, src, ok := s.matchingInhibition(ctx, e, now); ok {
		kind, by, why = "inhibit", "inhibit:"+rule.ID+":"+src.ID,
			fmt.Sprintf("Inhibited by rule %q: %s (%s) is already open", rule.Name, src.Type, src.ID)
	} else if leader, ok := s.groupLeader(ctx, e, p); ok {
		kind, by, why = "group", "group:"+leader.ID,
			fmt.Sprintf("Grouped under %s (%s), which already paged for the same %s", leader.ID, leader.Type, strings.Join(p.GroupBy, " + "))
		s.audit(ctx, leader.TenantID, leader.ID, "group", "member", "system", "Another event was grouped under this one: "+e.ID,
			map[string]any{"member": e.ID, "type": e.Type})
	}
	if kind == "" {
		return false
	}
	_ = s.Store.MergeEventTags(ctx, e.TenantID, e.ID, map[string]string{domain.TagSuppressedBy: by}, now)
	_ = s.Store.UpdateEventState(ctx, e.TenantID, e.ID, domain.StateSuppressed, now)
	s.audit(ctx, e.TenantID, e.ID, "suppress", kind, "system", why+". Nobody was paged; use \"Send notification again\" to page by hand.", map[string]any{"suppressed_by": by})
	return true
}

func (s *Service) matchingSilence(ctx context.Context, e domain.Event, now time.Time) (domain.Silence, bool) {
	sils, err := s.ListSilences(ctx, e.TenantID)
	if err != nil {
		return domain.Silence{}, false // never suppress on a read failure: paging too much beats paging too little
	}
	for _, sil := range sils {
		if suppress.SilenceActive(sil, now) && suppress.Matches(sil.Matchers, e) {
			return sil, true
		}
	}
	return domain.Silence{}, false
}

func (s *Service) matchingInhibition(ctx context.Context, e domain.Event, now time.Time) (domain.InhibitRule, domain.Event, bool) {
	rules, err := s.ListInhibitions(ctx, e.TenantID)
	if err != nil || len(rules) == 0 {
		return domain.InhibitRule{}, domain.Event{}, false
	}
	recent, err := s.Store.ListEventsFiltered(ctx, e.TenantID, store.EventFilter{From: now.Add(-inhibitLookback)}, suppressScanLimit)
	if err != nil {
		return domain.InhibitRule{}, domain.Event{}, false
	}
	for _, r := range rules {
		for _, c := range recent {
			if open(c) && suppress.Inhibits(r, c, e) {
				return r, c, true
			}
		}
	}
	return domain.InhibitRule{}, domain.Event{}, false
}

// groupLeader returns the earlier open event of the same group that this one is a repeat of. The
// leader is the first event of the group by (accepted time, id), which every worker computes the
// same way, so two workers handling two repeats at once agree on a single leader and at most one
// page goes out.
func (s *Service) groupLeader(ctx context.Context, e domain.Event, p domain.Policy) (domain.Event, bool) {
	key := e.Tags[domain.TagGroupKey]
	if key == "" || len(p.GroupBy) == 0 {
		return domain.Event{}, false
	}
	win := time.Duration(p.GroupWindowSeconds) * time.Second
	if win <= 0 {
		win = defaultGroupWindow
	}
	if win > maxGroupWindow {
		win = maxGroupWindow
	}
	recent, err := s.Store.ListEventsFiltered(ctx, e.TenantID, store.EventFilter{From: e.AcceptedAt.Add(-win), To: e.AcceptedAt.Add(time.Second)}, suppressScanLimit)
	if err != nil {
		return domain.Event{}, false
	}
	var leader *domain.Event
	for i := range recent {
		c := recent[i]
		if c.ID == e.ID || c.PolicyID != e.PolicyID || c.Tags[domain.TagGroupKey] != key || !open(c) || !suppress.Before(c, e) {
			continue
		}
		if leader == nil || suppress.Before(c, *leader) {
			leader = &c
		}
	}
	if leader == nil {
		return domain.Event{}, false
	}
	return *leader, true
}
