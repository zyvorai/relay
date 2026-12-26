// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// Reply-to-acknowledge. Two inbound paths let a person who was paged answer without signing in:
// a signed link in the notification, and an SMS reply. Both do exactly one thing, record an
// acknowledgement. Neither can approve or reject an action: approving runs something in the world,
// and that stays behind a signed-in session or an API key.

// withReplyLinks returns n with the acknowledge links added for the provider. The stored record is
// not touched.
func (s *Service) withReplyLinks(n domain.NotificationAttempt, e domain.Event, ch, who string) domain.NotificationAttempt {
	smsHint := s.SMSReplies && (ch == "sms" || ch == "whatsapp")
	if s.AckLink == nil && !smsHint {
		return n
	}
	vars := make(map[string]string, len(n.Variables)+3)
	for k, v := range n.Variables {
		vars[k] = v
	}
	if s.AckLink != nil {
		if page, post := s.AckLink(e.TenantID, e.ID, who); page != "" {
			vars["ack_url"], vars["ack_post_url"] = page, post
		}
	}
	if smsHint {
		vars["body"] += " Reply ACK " + ReplyCode(e.ID)
	}
	n.Variables = vars
	return n
}

// ReplyCode is the short code a person types after ACK to say which page they mean: the last four
// characters of the event id.
func ReplyCode(eventID string) string {
	if len(eventID) <= 4 {
		return eventID
	}
	return eventID[len(eventID)-4:]
}

// AckViaLink records the acknowledgement a signed link stands for. The decision is fixed:
// acknowledge, and nothing else.
func (s *Service) AckViaLink(ctx context.Context, tenant, eventID, who string) (domain.Event, bool, error) {
	e, err := s.Store.GetEvent(ctx, tenant, eventID)
	if err != nil {
		return e, false, err
	}
	// A link tapped late must not drag a finished event back to "acknowledged".
	switch e.State {
	case domain.StateAccepted, domain.StateNotifying, domain.StateAwaitingAck, domain.StateEscalated, domain.StateAcknowledged:
	default:
		return e, false, nil
	}
	actor := "link"
	if who != "" {
		actor = "link:" + who
	}
	_, created, err := s.Ack(ctx, tenant, eventID, actor, "acknowledge", "acknowledged from a notification link")
	return e, created, err
}

// digits keeps only the digits of a phone number, so +1 (555) 010-0100 and 15550100100 compare equal.
func digits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isAckWord(w string) bool {
	switch strings.ToLower(strings.Trim(w, " .!")) {
	case "ack", "ok", "yes", "y", "got", "acknowledge", "acknowledged":
		return true
	}
	return false
}

// AckBySMS handles one inbound text. It returns the reply to send back. A number that belongs to no
// contact gets a plain refusal, and nothing is acknowledged unless the sender is a contact who was
// actually paged for that event, so knowing an event's code is not enough.
func (s *Service) AckBySMS(ctx context.Context, tenant, from, body string) string {
	fields := strings.Fields(body)
	if len(fields) == 0 || !isAckWord(fields[0]) {
		return "Reply ACK to acknowledge a page, or ACK <code> if you have more than one open."
	}
	code := ""
	if len(fields) > 1 {
		code = strings.ToLower(strings.Trim(fields[1], " .!"))
	}
	fd := digits(from)
	if len(fd) < 7 {
		return "This number is not registered with Revati."
	}
	contacts, err := s.ListContacts(ctx, tenant)
	if err != nil {
		return "Could not look that up right now. Acknowledge in the Revati console instead."
	}
	var me *domain.Contact
	for i := range contacts {
		for _, addr := range contacts[i].Channels {
			if d := digits(addr); len(d) >= 7 && d == fd {
				me = &contacts[i]
			}
		}
	}
	if me == nil {
		return "This number is not registered with Revati."
	}
	type open struct {
		ev domain.Event
	}
	var found []open
	seen := map[string]bool{}
	for _, st := range []string{domain.StateAwaitingAck, domain.StateNotifying, domain.StateEscalated} {
		evs, err := s.Store.ListEventsFiltered(ctx, tenant, store.EventFilter{State: st}, 100)
		if err != nil {
			return "Could not look that up right now. Acknowledge in the Revati console instead."
		}
		for _, e := range evs {
			if seen[e.ID] {
				continue
			}
			seen[e.ID] = true
			if code != "" && strings.ToLower(ReplyCode(e.ID)) != code {
				continue
			}
			if acked, _, err := s.Store.HasAck(ctx, tenant, e.ID); err != nil || acked {
				continue
			}
			if s.pagedContact(ctx, tenant, e.ID, me.ID) {
				found = append(found, open{e})
			}
		}
	}
	switch len(found) {
	case 0:
		return "Nothing is waiting for you to acknowledge."
	case 1:
		e := found[0].ev
		if _, _, err := s.Ack(ctx, tenant, e.ID, "sms:"+me.ID, "acknowledge", "acknowledged by SMS reply"); err != nil {
			return "Could not record that. Acknowledge in the Revati console instead."
		}
		return fmt.Sprintf("Acknowledged: %s.", e.Type)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%d pages are open. Reply ACK <code>:", len(found))
	for i, f := range found {
		if i == 5 {
			b.WriteString(" …")
			break
		}
		fmt.Fprintf(&b, " %s=%s", ReplyCode(f.ev.ID), f.ev.Type)
	}
	return b.String()
}

// pagedContact reports whether a notification for the event reached the contact.
func (s *Service) pagedContact(ctx context.Context, tenant, eventID, contactID string) bool {
	tl, err := s.Store.Timeline(ctx, tenant, eventID)
	if err != nil {
		return false
	}
	for _, a := range tl {
		if a.Kind == "notification" {
			if c, _ := a.Details["contact"].(string); c == contactID {
				return true
			}
		}
	}
	return false
}
