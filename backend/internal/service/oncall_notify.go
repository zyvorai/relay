// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/oncall"
)

// notifyKey is the idempotency key of one notification attempt. It is the original format when
// there is no contact, so notifications created before on-call routing keep deduplicating.
func notifyKey(eventID, ch string, step, attempt int, who string) string {
	k := fmt.Sprintf("notify/%s/%s/%d/%d", eventID, ch, step, max(1, attempt))
	if who != "" {
		k += "/" + who
	}
	return k
}

// addressFor picks the channel and address to reach a contact: the one the step asked for if they
// have an address there, else their preferred channels in order, else any channel they have.
func addressFor(c domain.Contact, ch string) (channel, addr string, ok bool) {
	if a := c.Channels[ch]; a != "" {
		return ch, a, true
	}
	for _, p := range c.Preferred {
		if a := c.Channels[p]; a != "" {
			return p, a, true
		}
	}
	names := make([]string, 0, len(c.Channels))
	for k := range c.Channels {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, k := range names {
		if c.Channels[k] != "" {
			return k, c.Channels[k], true
		}
	}
	return "", "", false
}

// notifyTargets sends a notification to everyone the targets resolve to right now (schedules are
// resolved at this moment, which is the point: the person on call when the page goes out is paged,
// not whoever was on call when the policy was written).
//
// It never leaves a page unsent for want of a person: if the targets resolve to nobody, or to
// nobody reachable, the event's own recipient is used and the timeline says why. A failure to reach
// one contact does not stop the others; the first error is returned so the job retries, and the
// per-contact idempotency keys make the retry send only to those not yet reached.
func (s *Service) notifyTargets(ctx context.Context, e domain.Event, p domain.Policy, ch, phase string, step, attempt int, targets []domain.Target) error {
	contacts, notes := s.ResolveTargets(ctx, e.TenantID, targets, s.Now())
	reached := 0
	var firstErr error
	var quiet []domain.Contact
	send := func(c domain.Contact) {
		useCh, addr, ok := addressFor(c, ch)
		if !ok {
			notes = append(notes, fmt.Sprintf("%s has no address to reach", c.Name))
			return
		}
		if err := s.sendTo(ctx, e, p, useCh, phase, step, attempt, addr, c.ID); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("%s: %w", c.Name, err)
			}
			return
		}
		reached++
	}
	for _, c := range contacts {
		if e.Severity != "critical" && inQuietHours(c, s.Now()) {
			quiet = append(quiet, c)
			continue
		}
		send(c)
	}
	// Quiet hours never silence a page altogether: with nobody else reached, send it anyway.
	if reached == 0 && firstErr == nil {
		for _, c := range quiet {
			notes = append(notes, fmt.Sprintf("%s is in quiet hours but nobody else could be reached", c.Name))
			send(c)
		}
	} else {
		for _, c := range quiet {
			notes = append(notes, fmt.Sprintf("%s not paged: quiet hours", c.Name))
		}
	}
	if len(notes) > 0 {
		s.audit(ctx, e.TenantID, e.ID, "oncall", "resolved", "system", "Who to notify: "+joinNotes(notes), map[string]any{"channel": ch, "notes": notes, "reached": reached})
	}
	if firstErr != nil {
		return firstErr
	}
	if reached == 0 {
		s.audit(ctx, e.TenantID, e.ID, "oncall", "fallback", "system", "Nobody could be reached through on-call targets; notifying the event's own recipient instead", nil)
		return s.sendNotification(ctx, e, p, ch, phase, step, attempt)
	}
	return nil
}

func inQuietHours(c domain.Contact, at time.Time) bool {
	if c.QuietHours == nil {
		return false
	}
	loc, err := time.LoadLocation(c.QuietHours.Timezone)
	return err == nil && oncall.WindowActive(c.QuietHours.Window, loc, at)
}

func joinNotes(n []string) string {
	out := ""
	for i, x := range n {
		if i > 0 {
			out += "; "
		}
		out += x
	}
	return out
}
