// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
	"github.com/zyvorai/zyvor-revati/backend/internal/webhook"
)

type received struct {
	hdr  http.Header
	body []byte
}

type sink struct {
	mu   sync.Mutex
	got  []received
	code int
	srv  *httptest.Server
}

func newSink(t *testing.T, code int) *sink {
	k := &sink{code: code}
	k.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		k.mu.Lock()
		k.got = append(k.got, received{r.Header.Clone(), b})
		c := k.code
		k.mu.Unlock()
		w.WriteHeader(c)
	}))
	t.Cleanup(k.srv.Close)
	return k
}
func (k *sink) set(code int) { k.mu.Lock(); k.code = code; k.mu.Unlock() }
func (k *sink) count() int   { k.mu.Lock(); defer k.mu.Unlock(); return len(k.got) }

func whSetup(t *testing.T, url string, events ...string) (*Service, *memory.Store, domain.Webhook) {
	t.Helper()
	s, st := newPayloadSvc(t)
	secret, _ := webhook.NewSecret()
	w := domain.Webhook{ID: "wh1", TenantID: "acme", Name: "ops", URL: url, Secret: secret, Events: events, Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.PutWebhook(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	return s, st, w
}

// drain runs every due webhook job once and returns how many it ran.
func drain(s *Service, st *memory.Store) int {
	ctx := context.Background()
	jobs, _ := st.ClaimDueJobs(ctx, s.Now().Add(time.Hour), []string{"webhook_deliver"}, 50, time.Minute)
	for _, j := range jobs {
		if err := s.ProcessJob(ctx, j); err != nil {
			if j.Attempts >= j.Max {
				_ = st.DeadLetterJob(ctx, j.TenantID, j.ID, err.Error())
			} else {
				_ = st.RetryJob(ctx, j.TenantID, j.ID, s.Now().Add(-time.Second), err.Error())
			}
			continue
		}
		_ = st.CompleteJob(ctx, j.TenantID, j.ID)
	}
	return len(jobs)
}

func TestAcceptedEventIsDeliveredSignedAndLogged(t *testing.T) {
	k := newSink(t, 200)
	s, st, w := whSetup(t, k.srv.URL, "event.accepted")
	s.WebhookHTTP = k.srv.Client()

	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", map[string]any{"zone": "A4"})); err != nil {
		t.Fatal(err)
	}
	if n := drain(s, st); n != 1 {
		t.Fatalf("want 1 delivery job, got %d", n)
	}
	if k.count() != 1 {
		t.Fatalf("receiver got %d messages", k.count())
	}
	m := k.got[0]
	if err := webhook.Verify(w.Secret, m.hdr, m.body, time.Now()); err != nil {
		t.Fatalf("receiver cannot verify the signature: %v", err)
	}
	ds, _ := st.ListWebhookDeliveries(context.Background(), "acme", "wh1", 10)
	if len(ds) != 1 || ds[0].Status != "delivered" || ds[0].HTTPStatus != 200 || ds[0].Topic != "event.accepted" {
		t.Fatalf("delivery log: %+v", ds)
	}
	if ds[0].ID != m.hdr.Get("webhook-id") {
		t.Fatal("log id must be the webhook-id the receiver saw")
	}
}

func TestOnlySubscribedTopicsAreSent(t *testing.T) {
	k := newSink(t, 200)
	s, st, _ := whSetup(t, k.srv.URL, "verification.*")
	s.WebhookHTTP = k.srv.Client()
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", map[string]any{"zone": "A4"})); err != nil {
		t.Fatal(err)
	}
	if n := drain(s, st); n != 0 || k.count() != 0 {
		t.Fatalf("a non-subscribed topic was sent: jobs=%d received=%d", n, k.count())
	}
}

func TestDisabledAndOtherTenantWebhooksGetNothing(t *testing.T) {
	k := newSink(t, 200)
	s, st, w := whSetup(t, k.srv.URL, "*")
	s.WebhookHTTP = k.srv.Client()
	w.Enabled = false
	_ = st.PutWebhook(context.Background(), w)
	other := w
	other.ID, other.TenantID, other.Enabled = "wh2", "someone-else", true
	_ = st.PutWebhook(context.Background(), other)
	s.InvalidateWebhooks("acme")
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", nil)); err != nil {
		t.Fatal(err)
	}
	if n := drain(s, st); n != 0 || k.count() != 0 {
		t.Fatalf("jobs=%d received=%d", n, k.count())
	}
}

func TestFailedDeliveryRetriesWithTheSameMessageIdThenSucceeds(t *testing.T) {
	k := newSink(t, 500)
	s, st, _ := whSetup(t, k.srv.URL, "event.accepted")
	s.WebhookHTTP = k.srv.Client()
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", nil)); err != nil {
		t.Fatal(err)
	}
	drain(s, st)
	ds, _ := st.ListWebhookDeliveries(context.Background(), "acme", "wh1", 10)
	if len(ds) != 1 || ds[0].Status != "retrying" || ds[0].HTTPStatus != 500 {
		t.Fatalf("after first failure: %+v", ds)
	}
	k.set(200)
	drain(s, st)
	ds, _ = st.ListWebhookDeliveries(context.Background(), "acme", "wh1", 10)
	if len(ds) != 1 || ds[0].Status != "delivered" {
		t.Fatalf("after recovery: %+v", ds)
	}
	if k.count() != 2 || k.got[0].hdr.Get("webhook-id") != k.got[1].hdr.Get("webhook-id") {
		t.Fatalf("a retry must reuse the webhook-id so receivers can dedupe; got %d messages", k.count())
	}
	if string(k.got[0].body) != string(k.got[1].body) {
		t.Fatal("a retry must resend identical bytes")
	}
}

func TestExhaustedDeliveryIsMarkedFailedAndDeadLettered(t *testing.T) {
	k := newSink(t, 500)
	s, st, _ := whSetup(t, k.srv.URL, "event.accepted")
	s.WebhookHTTP = k.srv.Client()
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", nil)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < webhookAttempts+2; i++ {
		drain(s, st)
	}
	ds, _ := st.ListWebhookDeliveries(context.Background(), "acme", "wh1", 10)
	if len(ds) != 1 || ds[0].Status != "failed" || ds[0].Attempts != webhookAttempts {
		t.Fatalf("%+v", ds)
	}
	dl, _ := st.ListDeadLetterJobs(context.Background(), "acme", 10)
	if len(dl) != 1 || dl[0].Kind != "webhook_deliver" {
		t.Fatalf("dead letters: %+v", dl)
	}
}

func TestDeletedEndpointDropsQueuedMessagesQuietly(t *testing.T) {
	k := newSink(t, 200)
	s, st, _ := whSetup(t, k.srv.URL, "event.accepted")
	s.WebhookHTTP = k.srv.Client()
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", nil)); err != nil {
		t.Fatal(err)
	}
	_ = st.DeleteWebhook(context.Background(), "acme", "wh1")
	drain(s, st)
	if k.count() != 0 {
		t.Fatal("delivered to a deleted endpoint")
	}
	if dl, _ := st.ListDeadLetterJobs(context.Background(), "acme", 10); len(dl) != 0 {
		t.Fatal("a deleted endpoint must not produce dead letters")
	}
}

func TestDeliveryFailureDoesNotTriggerMoreDeliveries(t *testing.T) {
	k := newSink(t, 500)
	s, st, _ := whSetup(t, k.srv.URL, "*")
	s.WebhookHTTP = k.srv.Client()
	if _, _, err := s.AcceptEvent(context.Background(), ev("k1", nil)); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < webhookAttempts+2; i++ {
		drain(s, st)
	}
	// Exhaustion writes a job/dlq audit entry; subscribing to "*" must not turn that into a new message.
	ds, _ := st.ListWebhookDeliveries(context.Background(), "acme", "wh1", 50)
	for _, d := range ds {
		if d.Topic != "event.accepted" && d.Topic != "event.notified" {
			t.Fatalf("unexpected topic fed back into deliveries: %s", d.Topic)
		}
	}
}

func TestTestMessageGoesEvenWhenNotSubscribed(t *testing.T) {
	k := newSink(t, 200)
	s, st, w := whSetup(t, k.srv.URL, "verification.verified")
	s.WebhookHTTP = k.srv.Client()
	if _, err := s.SendTestWebhook(context.Background(), "acme", "wh1"); err != nil {
		t.Fatal(err)
	}
	drain(s, st)
	if k.count() != 1 || webhook.Verify(w.Secret, k.got[0].hdr, k.got[0].body, time.Now()) != nil {
		t.Fatalf("test message not delivered/verifiable (%d)", k.count())
	}
	if _, err := s.SendTestWebhook(context.Background(), "acme", "nope"); err == nil {
		t.Fatal("unknown endpoint accepted")
	}
}

func TestWebhookCarriesTheEventsTraceAsAChildSpan(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.Header.Get("traceparent") }))
	defer srv.Close()
	s, st, _ := whSetup(t, srv.URL, "event.accepted")
	s.WebhookHTTP = srv.Client()
	const tp = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	e := ev("tr1", nil)
	e.Tags = map[string]string{"traceparent": tp}
	if _, _, err := s.AcceptEvent(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	drain(s, st)
	if len(got) != 55 || got[3:35] != "4bf92f3577b34da6a3ce929d0e0e4736" || got == tp {
		t.Fatalf("webhook must carry the same trace id with a new span id, got %q", got)
	}
}

func autoPolicy(t *testing.T, st *memory.Store) domain.Policy {
	t.Helper()
	p := domain.Policy{ID: "auto-p", TenantID: "acme", Name: "Auto", EventTypes: []string{"irrigation.required"}, Severities: []string{"high"},
		Enabled: true, InitialChannels: []string{"fcm"}, MaxAttempts: 3, Approval: ApprovalAuto, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	return p
}

func recommended() map[string]any {
	return map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start"}}
}

// An agent picks the event type and the action, so a policy that auto-approves must not apply
// to what it proposes; a person must decide.
func TestAutoApprovalIsNeverGrantedToAgentProposals(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	p := autoPolicy(t, st)

	human, _, err := s.AcceptEvent(ctx, ev("human-1", recommended()))
	if err != nil {
		t.Fatal(err)
	}
	s.autoApprove(ctx, human, p)
	if as, _ := st.ListActions(ctx, "acme", 10); len(as) != 1 {
		t.Fatalf("control: a human event under an auto policy should be auto-approved, got %d actions", len(as))
	}

	a := ev("agent-1", recommended())
	a.Tags = map[string]string{domain.TagOrigin: domain.OriginAgent, domain.TagProposedBy: "key:planner"}
	agent, _, err := s.AcceptEvent(ctx, a)
	if err != nil {
		t.Fatal(err)
	}
	s.autoApprove(ctx, agent, p)
	if as, _ := st.ListActions(ctx, "acme", 10); len(as) != 1 {
		t.Fatalf("an agent proposal was auto-approved: %d actions", len(as))
	}
	tl, _ := st.Timeline(ctx, "acme", agent.ID)
	found := false
	for _, x := range tl {
		found = found || (x.Kind == "approval" && x.State == "auto_skipped")
	}
	if !found {
		t.Fatal("the refusal to auto-approve must be on the timeline")
	}
}
