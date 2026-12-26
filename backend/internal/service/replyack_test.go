// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

// capture records what each provider was actually handed.
type capture struct {
	ch   string
	mu   sync.Mutex
	sent []domain.NotificationAttempt
}

func (c *capture) Channel() string { return c.ch }
func (c *capture) Name() string    { return "capture-" + c.ch }
func (c *capture) Send(_ context.Context, n domain.NotificationAttempt) (notify.Receipt, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent = append(c.sent, n)
	return notify.Receipt{Provider: c.Name(), ProviderID: domain.NewID("c"), State: "accepted_by_provider"}, nil
}
func (c *capture) Health(context.Context) domain.ProviderHealth { return domain.ProviderHealth{} }

func replySvc(t *testing.T) (*Service, *memory.Store, *capture, *capture) {
	t.Helper()
	st := memory.New()
	fcm, sms := &capture{ch: "fcm"}, &capture{ch: "sms"}
	s := New(st, notify.NewRouter(fcm, sms), bus.MockPublisher{}, action.NewMock(), "events")
	s.AckLink = func(tenant, eventID, who string) (string, string) {
		return "https://revati.test/r/ack?t=TOKEN-" + eventID, "https://revati.test/v1/reply/ack?t=TOKEN-" + eventID
	}
	s.SMSReplies = true
	return s, st, fcm, sms
}

func TestReplyLinksReachTheProviderButAreNeverStored(t *testing.T) {
	s, st, fcm, _ := replySvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "tok-ann"}, true)
	targetPolicy(t, st, []domain.Target{{Kind: "contact", ID: "ann"}}, nil)
	s.Now = func() time.Time { return time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC) }
	e, _, err := s.AcceptEvent(ctx, ev("rl-1", nil))
	if err != nil {
		t.Fatal(err)
	}
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")

	if len(fcm.sent) != 1 || !strings.Contains(fcm.sent[0].Variables["ack_url"], "TOKEN-"+e.ID) || fcm.sent[0].Variables["ack_post_url"] == "" {
		t.Fatalf("the provider should have been handed the links: %+v", fcm.sent)
	}
	// What anyone can read back later must not contain a working link.
	ns, _ := st.ListNotifications(ctx, "acme", e.ID)
	for _, n := range ns {
		for k, v := range n.Variables {
			if strings.Contains(k, "ack_") || strings.Contains(v, "TOKEN") {
				t.Fatalf("a reply link was persisted in %s=%q", k, v)
			}
		}
	}
}

func TestLinksAreOffWhenNotConfigured(t *testing.T) {
	s, st, fcm, _ := replySvc(t)
	s.AckLink, s.SMSReplies = nil, false
	targetPolicy(t, st, nil, nil)
	if _, _, err := s.AcceptEvent(context.Background(), ev("rl-off", nil)); err != nil {
		t.Fatal(err)
	}
	runAll(t, s, st, time.Now().Add(time.Hour), "publish_event", "notify_initial")
	if len(fcm.sent) == 0 {
		t.Fatal("expected a page")
	}
	if _, ok := fcm.sent[0].Variables["ack_url"]; ok {
		t.Fatal("no link should be added when links are off")
	}
}

func TestSMSPagesCarryTheReplyCode(t *testing.T) {
	s, st, _, sms := replySvc(t)
	mustContact(t, s, "ann", "Ann", map[string]string{"sms": "+1 555 010 0100"}, true)
	st2 := st
	p := domain.Policy{ID: "tp", TenantID: "acme", Name: "T", EventTypes: []string{"irrigation.required"}, Enabled: true, AckRequired: true,
		AckTimeoutSeconds: 60, InitialChannels: []string{"sms"}, InitialTargets: []domain.Target{{Kind: "contact", ID: "ann"}}, MaxAttempts: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st2.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	e, _, _ := s.AcceptEvent(context.Background(), ev("rl-sms", nil))
	runAll(t, s, st, time.Now().Add(time.Hour), "publish_event", "notify_initial")
	if len(sms.sent) != 1 || !strings.HasSuffix(sms.sent[0].Variables["body"], "Reply ACK "+ReplyCode(e.ID)) {
		t.Fatalf("sms body = %+v", sms.sent)
	}
}

func smsFixture(t *testing.T) (*Service, *memory.Store, []domain.Event) {
	t.Helper()
	s, st, _, _ := replySvc(t)
	mustContact(t, s, "ann", "Ann", map[string]string{"sms": "+1 (555) 010-0100"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"sms": "+1 555 010 0200"}, true)
	p := domain.Policy{ID: "tp", TenantID: "acme", Name: "T", EventTypes: []string{"irrigation.required", "pump.fault"}, Enabled: true, AckRequired: true,
		AckTimeoutSeconds: 600, InitialChannels: []string{"sms"}, InitialTargets: []domain.Target{{Kind: "contact", ID: "ann"}}, MaxAttempts: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	var evs []domain.Event
	for i, typ := range []string{"irrigation.required", "pump.fault"} {
		e := ev("sms-"+typ, nil)
		e.Type = typ
		_ = i
		got, _, err := s.AcceptEvent(context.Background(), e)
		if err != nil {
			t.Fatal(err)
		}
		evs = append(evs, got)
	}
	runAll(t, s, st, time.Now().Add(time.Hour), "publish_event", "notify_initial")
	return s, st, evs
}

func acked(t *testing.T, st *memory.Store, id string) bool {
	t.Helper()
	ok, _, _ := st.HasAck(context.Background(), "acme", id)
	return ok
}

func TestSMSReplyRules(t *testing.T) {
	s, st, evs := smsFixture(t)
	ctx := context.Background()

	// A stranger's number acknowledges nothing and learns nothing about the pages.
	if r := s.AckBySMS(ctx, "acme", "+1 555 999 0000", "ACK"); !strings.Contains(r, "not registered") {
		t.Fatalf("stranger got %q", r)
	}
	// Bob is a real contact but was never paged: even with the right code, nothing happens.
	if r := s.AckBySMS(ctx, "acme", "+15550100200", "ACK "+ReplyCode(evs[0].ID)); !strings.Contains(r, "Nothing is waiting") {
		t.Fatalf("unpaged contact got %q", r)
	}
	if acked(t, st, evs[0].ID) || acked(t, st, evs[1].ID) {
		t.Fatal("an unpaged contact acknowledged a page")
	}
	// Not an ack word: nothing happens, and the sender is told how.
	if r := s.AckBySMS(ctx, "acme", "+15550100100", "stop the pump"); !strings.Contains(r, "Reply ACK") || acked(t, st, evs[0].ID) {
		t.Fatalf("non-ack text: %q", r)
	}
	// Ann has two open pages: a bare ACK must not guess.
	r := s.AckBySMS(ctx, "acme", "+1 (555) 010-0100", "ack")
	if !strings.Contains(r, "2 pages are open") || acked(t, st, evs[0].ID) || acked(t, st, evs[1].ID) {
		t.Fatalf("ambiguous ack: %q", r)
	}
	// The code picks one; the other stays open.
	r = s.AckBySMS(ctx, "acme", "15550100100", "ACK "+strings.ToUpper(ReplyCode(evs[1].ID)))
	if !strings.HasPrefix(r, "Acknowledged: pump.fault") || !acked(t, st, evs[1].ID) || acked(t, st, evs[0].ID) {
		t.Fatalf("coded ack: %q", r)
	}
	// Now only one is open, so a bare ACK is unambiguous.
	if r := s.AckBySMS(ctx, "acme", "+15550100100", "OK"); !strings.HasPrefix(r, "Acknowledged: irrigation.required") || !acked(t, st, evs[0].ID) {
		t.Fatalf("last ack: %q", r)
	}
	// Who did it is on the record.
	tl, _ := st.Timeline(ctx, "acme", evs[0].ID)
	found := false
	for _, a := range tl {
		if a.Kind == "ack" && a.Actor == "sms:ann" {
			found = true
		}
	}
	if !found {
		t.Fatalf("timeline should say ann acknowledged by SMS: %+v", tl)
	}
	// Nothing left.
	if r := s.AckBySMS(ctx, "acme", "+15550100100", "ACK"); !strings.Contains(r, "Nothing is waiting") {
		t.Fatalf("after all acked: %q", r)
	}
	// Another tenant's contacts are not consulted.
	if r := s.AckBySMS(ctx, "other", "+15550100100", "ACK"); !strings.Contains(r, "not registered") {
		t.Fatalf("cross-tenant: %q", r)
	}
}

func TestLinkAckNeverApprovesAndNeverRegressesAFinishedEvent(t *testing.T) {
	s, st, _, _ := replySvc(t)
	ctx := context.Background()
	p := domain.Policy{ID: "tp", TenantID: "acme", Name: "T", EventTypes: []string{"irrigation.required"}, Enabled: true, AckRequired: true,
		AckTimeoutSeconds: 600, InitialChannels: []string{"fcm"}, MaxAttempts: 3, Approval: "single", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.PutPolicy(ctx, p); err != nil {
		t.Fatal(err)
	}
	e, _, _ := s.AcceptEvent(ctx, ev("lk-1", map[string]any{"recommended_action": map[string]any{"command": "irrigation.start", "target": "farm-controller"}}))
	runAll(t, s, st, time.Now().Add(time.Hour), "publish_event", "notify_initial")

	if _, created, err := s.AckViaLink(ctx, "acme", e.ID, "ann"); err != nil || !created {
		t.Fatalf("first link ack: created=%v err=%v", created, err)
	}
	got, _ := st.GetEvent(ctx, "acme", e.ID)
	if got.State != domain.StateAcknowledged {
		t.Fatalf("state = %s, want acknowledged", got.State)
	}
	// Acknowledged is not approved: no action may have been created or run.
	if acts, _ := st.ListActions(ctx, "acme", 10); len(acts) != 0 {
		t.Fatalf("a link acknowledgement created an action: %+v", acts)
	}
	if _, created, _ := s.AckViaLink(ctx, "acme", e.ID, "ann"); created {
		t.Fatal("a second tap must be a no-op")
	}

	// A finished event stays finished when a stale link is tapped.
	_ = st.UpdateEventState(ctx, "acme", e.ID, domain.StateVerified, time.Now())
	if _, created, err := s.AckViaLink(ctx, "acme", e.ID, "ann"); err != nil || created {
		t.Fatalf("late tap: created=%v err=%v", created, err)
	}
	got, _ = st.GetEvent(ctx, "acme", e.ID)
	if got.State != domain.StateVerified {
		t.Fatalf("a late tap moved a verified event to %s", got.State)
	}
}
