// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/replylink"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

type replyEnv struct {
	t       *testing.T
	srv     *Server
	st      *memory.Store
	handler http.Handler
	ev      domain.Event
}

const replySecret = "reply-test-secret-long-enough"

func newReplyEnv(t *testing.T, smsToken string) *replyEnv {
	t.Helper()
	st := memory.New()
	svc := service.New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	srv := New(config.Config{JWTSecret: replySecret, Tenant: "t1", PublicBaseURL: "https://revati.test", SMSAuthToken: smsToken}, svc, nil)
	ctx := context.Background()
	_ = st.PutTenant(ctx, domain.Tenant{ID: "t1", Status: "active"})
	e, _, err := svc.AcceptEvent(ctx, domain.Event{TenantID: "t1", Type: "pump.fault", Severity: "high", Source: "site-a", IdempotencyKey: "r-1"})
	if err != nil {
		t.Fatal(err)
	}
	return &replyEnv{t: t, srv: srv, st: st, handler: srv.Handler(), ev: e}
}

func (e *replyEnv) token(who string, ttl time.Duration) string {
	tok, err := replylink.Sign([]byte(replySecret), replylink.Claims{Tenant: "t1", Event: e.ev.ID, Who: who}, time.Now().UTC(), ttl)
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

func (e *replyEnv) acked() bool {
	ok, _, _ := e.st.HasAck(context.Background(), "t1", e.ev.ID)
	return ok
}

func (e *replyEnv) do(method, target, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func TestAckLinkIsOffWithADefaultOrShortSecret(t *testing.T) {
	for _, secret := range []string{"change-me-in-production", "short"} {
		svc := service.New(memory.New(), notify.NewRouter(), bus.MockPublisher{}, action.NewMock(), "events")
		srv := New(config.Config{JWTSecret: secret, PublicBaseURL: "https://revati.test"}, svc, nil)
		if page, post := srv.ackLink("t1", "evt_1", "ann"); page != "" || post != "" {
			t.Errorf("secret %q produced links %q %q", secret, page, post)
		}
	}
}

func TestGETNeverAcknowledges(t *testing.T) {
	e := newReplyEnv(t, "")
	page, _ := e.srv.ackLink("t1", e.ev.ID, "ann")
	u, _ := url.Parse(page)
	rec := e.do("GET", u.RequestURI(), "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "pump.fault") || !strings.Contains(rec.Body.String(), `method="post"`) {
		t.Fatalf("confirm page = %d %s", rec.Code, rec.Body.String())
	}
	if e.acked() {
		t.Fatal("a GET acknowledged the page: link prefetchers would silence real alerts")
	}
	if h := rec.Header(); h.Get("Cache-Control") != "no-store" || h.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(h.Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("headers: %v", h)
	}
	// There is no GET route that acts.
	if rec := e.do("GET", "/v1/reply/ack?t="+url.QueryEscape(e.token("ann", time.Hour)), "", ""); rec.Code == 200 || e.acked() {
		t.Fatalf("GET on the action endpoint = %d, acked=%v", rec.Code, e.acked())
	}
}

func TestPOSTAcknowledgesOnceAndOnlyAcknowledges(t *testing.T) {
	e := newReplyEnv(t, "")
	_, post := e.srv.ackLink("t1", e.ev.ID, "ann")
	u, _ := url.Parse(post)
	rec := e.do("POST", u.RequestURI(), "", "") // what an ntfy action button sends
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"acknowledged":true`) || !e.acked() {
		t.Fatalf("post = %d %s acked=%v", rec.Code, rec.Body.String(), e.acked())
	}
	got, _ := e.st.GetEvent(context.Background(), "t1", e.ev.ID)
	if got.State != domain.StateAcknowledged {
		t.Fatalf("state %s", got.State)
	}
	tl, _ := e.st.Timeline(context.Background(), "t1", e.ev.ID)
	var by string
	for _, a := range tl {
		if a.Kind == "ack" {
			by = a.Actor
		}
	}
	if by != "link:ann" {
		t.Fatalf("ack actor = %q", by)
	}
	// Tapping again is harmless.
	if rec := e.do("POST", u.RequestURI(), "", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"acknowledged":false`) {
		t.Fatalf("second tap = %d %s", rec.Code, rec.Body.String())
	}
	// The form post from the confirm page works too and answers with a page.
	e2 := newReplyEnv(t, "")
	form := url.Values{"t": {e2.token("", time.Hour)}}.Encode()
	rec = e2.do("POST", "/v1/reply/ack", "application/x-www-form-urlencoded", form)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Acknowledged") || !e2.acked() {
		t.Fatalf("form post = %d %s", rec.Code, rec.Body.String())
	}
}

func TestBadTokensAcknowledgeNothing(t *testing.T) {
	e := newReplyEnv(t, "")
	good := e.token("ann", time.Hour)
	body, sig, _ := strings.Cut(good, ".")
	other, _ := replylink.Sign([]byte(replySecret), replylink.Claims{Tenant: "t1", Event: "evt_other"}, time.Now(), time.Hour)
	ob, _, _ := strings.Cut(other, ".")
	foreign, _ := replylink.Sign([]byte("a-completely-different-secret"), replylink.Claims{Tenant: "t1", Event: e.ev.ID}, time.Now(), time.Hour)
	for name, tok := range map[string]string{
		"empty":         "",
		"garbage":       "nope",
		"swapped body":  ob + "." + sig,
		"unsigned":      body,
		"other secret":  foreign,
		"expired":       e.token("ann", time.Millisecond),
		"unknown event": other,
	} {
		time.Sleep(2 * time.Millisecond)
		rec := e.do("POST", "/v1/reply/ack?t="+url.QueryEscape(tok), "", "")
		if rec.Code == 200 {
			t.Errorf("%s: accepted (%d %s)", name, rec.Code, rec.Body.String())
		}
	}
	if e.acked() {
		t.Fatal("a bad token acknowledged the page")
	}
}

func TestLinkCannotApproveOrRejectOrReadMore(t *testing.T) {
	e := newReplyEnv(t, "")
	// Extra parameters asking for a different decision are ignored; the endpoint has no decision input.
	tok := url.QueryEscape(e.token("ann", time.Hour))
	e.do("POST", "/v1/reply/ack?t="+tok+"&decision=approve", "", "")
	e.do("POST", "/v1/reply/ack?t="+tok, "application/x-www-form-urlencoded", "decision=reject")
	tl, _ := e.st.Timeline(context.Background(), "t1", e.ev.ID)
	for _, a := range tl {
		if a.Kind == "approval" || a.State == "approve" || a.State == "reject" || a.State == "rejected" {
			t.Fatalf("a link produced %s/%s", a.Kind, a.State)
		}
	}
	got, _ := e.st.GetEvent(context.Background(), "t1", e.ev.ID)
	if got.State == domain.StateFailed {
		t.Fatal("a link rejected the event")
	}
}

// Twilio's documented example (https://www.twilio.com/docs/usage/security#validating-requests):
// the signature for this URL, token and parameter set is 0/KCTR6DLpKmkAf8muzZqo1nDgQ=.
func TestTwilioSignatureMatchesTwilioDocsExample(t *testing.T) {
	form := url.Values{
		"CallSid": {"CA1234567890ABCDE"}, "Caller": {"+12349013030"}, "Digits": {"1234"},
		"From": {"+12349013030"}, "To": {"+18005551212"},
	}
	got := twilioSignature("12345", "https://mycompany.com/myapp.php?foo=1&bar=2", form)
	if got != "0/KCTR6DLpKmkAf8muzZqo1nDgQ=" {
		t.Fatalf("signature = %s", got)
	}
}

func (e *replyEnv) sms(token, from, body, tenantQ string, sign bool) *httptest.ResponseRecorder {
	form := url.Values{"From": {from}, "Body": {body}, "To": {"+15550000000"}}
	path := "/v1/inbound/sms" + tenantQ
	req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if sign {
		req.Header.Set("X-Twilio-Signature", twilioSignature(token, "https://revati.test"+path, form))
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func TestInboundSMS(t *testing.T) {
	// Off unless configured.
	off := newReplyEnv(t, "")
	if rec := off.sms("x", "+15550100100", "ACK", "", true); rec.Code != 404 {
		t.Fatalf("disabled endpoint = %d", rec.Code)
	}

	e := newReplyEnv(t, "twilio-token")
	ctx := context.Background()
	if _, err := e.srv.Service.PutContact(ctx, domain.Contact{ID: "ann", TenantID: "t1", Name: "Ann", Channels: map[string]string{"sms": "+1 555 010 0100"}, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	// Unsigned, mis-signed, and signed-for-another-tenant-URL requests are refused outright.
	if rec := e.sms("twilio-token", "+15550100100", "ACK", "", false); rec.Code != 403 {
		t.Fatalf("unsigned = %d", rec.Code)
	}
	if rec := e.sms("wrong-token", "+15550100100", "ACK", "", true); rec.Code != 403 {
		t.Fatalf("wrong token = %d", rec.Code)
	}
	// A valid signature over one tenant must not be reusable against another.
	form := url.Values{"From": {"+15550100100"}, "Body": {"ACK"}}
	req := httptest.NewRequest("POST", "/v1/inbound/sms?tenant=t2", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Twilio-Signature", twilioSignature("twilio-token", "https://revati.test/v1/inbound/sms?tenant=t1", form))
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	if rec.Code != 403 {
		t.Fatalf("tenant swap = %d", rec.Code)
	}
	if e.acked() {
		t.Fatal("a refused request acknowledged")
	}

	// A signed reply from a registered number who was NOT paged acknowledges nothing.
	rec = e.sms("twilio-token", "+15550100100", "ACK", "", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "<Response><Message>Nothing is waiting") || e.acked() {
		t.Fatalf("unpaged = %d %s", rec.Code, rec.Body.String())
	}
	// Once paged, it acknowledges, and the reply is XML-escaped TwiML.
	_ = e.st.UpdateEventState(ctx, "t1", e.ev.ID, domain.StateAwaitingAck, time.Now())
	_ = e.st.AppendAudit(ctx, domain.AuditEntry{TenantID: "t1", EventID: e.ev.ID, At: time.Now().UTC(), Kind: "notification", State: "accepted_by_provider",
		Actor: "system", Message: "sms notification accepted", Details: map[string]any{"contact": "ann"}})
	rec = e.sms("twilio-token", "+15550100100", "ack", "", true)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Acknowledged: pump.fault") || !e.acked() {
		t.Fatalf("paged = %d %s acked=%v", rec.Code, rec.Body.String(), e.acked())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/xml") {
		t.Fatalf("content type %q", ct)
	}
}
