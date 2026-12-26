// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"crypto/hmac"
	"crypto/sha1" // #nosec G505 -- Twilio's request signature is HMAC-SHA1; this only verifies theirs
	"encoding/base64"
	"encoding/xml"
	"html"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/replylink"
)

// Reply-to-acknowledge, the unauthenticated half. Everything here can only acknowledge.

// ackLink builds the links put in a notification. It returns nothing when the signing secret is the
// built-in default or too short, because a link signed with a guessable key is a forgeable one.
func (s *Server) ackLink(tenant, eventID, who string) (page, post string) {
	if !replylink.Usable(s.Auth.Secret) {
		return "", ""
	}
	tok, err := replylink.Sign(s.Auth.Secret, replylink.Claims{Tenant: tenant, Event: eventID, Who: who}, time.Now().UTC(), replylink.DefaultTTL)
	if err != nil {
		return "", ""
	}
	base := strings.TrimRight(s.Cfg.PublicBaseURL, "/")
	q := url.QueryEscape(tok)
	return base + "/r/ack?t=" + q, base + "/v1/reply/ack?t=" + q
}

func replyHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
	h.Set("Content-Type", "text/html; charset=utf-8")
}

func replyPage(w http.ResponseWriter, status int, title, line, formToken string) {
	replyHeaders(w)
	w.WriteHeader(status)
	var form string
	if formToken != "" {
		form = `<form method="post" action="/v1/reply/ack"><input type="hidden" name="t" value="` + html.EscapeString(formToken) + `"><button type="submit">Acknowledge</button></form>`
	}
	_, _ = w.Write([]byte(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><title>` +
		html.EscapeString(title) + `</title><style>body{font:16px/1.5 system-ui,sans-serif;margin:0;display:grid;place-items:center;min-height:100vh;background:#f6f7f9;color:#14181f}` +
		`main{max-width:26rem;margin:1rem;padding:1.5rem;background:#fff;border-radius:12px;box-shadow:0 1px 3px #0002}h1{font-size:1.2rem;margin:0 0 .5rem}p{margin:.25rem 0 1rem}` +
		`button{font:inherit;font-weight:600;padding:.7rem 1.2rem;border:0;border-radius:8px;background:#1d6fe8;color:#fff;width:100%}` +
		`@media(prefers-color-scheme:dark){body{background:#101319;color:#e8ecf2}main{background:#1a1f28}}</style></head><body><main><h1>` +
		html.EscapeString(title) + `</h1><p>` + html.EscapeString(line) + `</p>` + form + `</main></body></html>`))
}

func (s *Server) replyToken(r *http.Request) string {
	if t := r.URL.Query().Get("t"); t != "" {
		return t
	}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		r.Body = http.MaxBytesReader(nil, r.Body, 4096)
		_ = r.ParseForm()
		return r.PostForm.Get("t")
	}
	return ""
}

// ackPage shows what the link is for and asks for a tap. It changes nothing: mail scanners, chat
// unfurlers and browsers prefetch links with GET, and a GET that acknowledged would let them
// silence a page nobody had read.
func (s *Server) ackPage(w http.ResponseWriter, r *http.Request) {
	tok := r.URL.Query().Get("t")
	c, err := replylink.Verify(s.Auth.Secret, tok, time.Now().UTC())
	if err != nil {
		replyPage(w, http.StatusBadRequest, "Link not valid", err.Error()+" Open Revati and acknowledge from there.", "")
		return
	}
	e, err := s.Service.Store.GetEvent(r.Context(), c.Tenant, c.Event)
	if err != nil {
		replyPage(w, http.StatusNotFound, "Page not found", "That event no longer exists.", "")
		return
	}
	replyPage(w, http.StatusOK, "Acknowledge this page?", strings.ToUpper(e.Severity)+" · "+e.Type+" from "+e.Source+". State: "+e.State+".", tok)
}

// ackSubmit records the acknowledgement. POST only. It answers a form post with a page and anything
// else (an ntfy action button, curl) with JSON.
func (s *Server) ackSubmit(w http.ResponseWriter, r *http.Request) {
	isForm := strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded")
	fail := func(status int, msg string) {
		if isForm {
			replyPage(w, status, "Could not acknowledge", msg, "")
			return
		}
		jsonOut(w, status, map[string]any{"error": msg})
	}
	c, err := replylink.Verify(s.Auth.Secret, s.replyToken(r), time.Now().UTC())
	if err != nil {
		fail(http.StatusBadRequest, err.Error())
		return
	}
	if !s.tenantUsable(r.Context(), c.Tenant) {
		fail(http.StatusBadRequest, replylink.ErrInvalid.Error())
		return
	}
	e, created, err := s.Service.AckViaLink(r.Context(), c.Tenant, c.Event, c.Who)
	if err != nil {
		fail(http.StatusNotFound, "That event no longer exists.")
		return
	}
	state := "Acknowledged."
	if !created {
		state = "Nothing to do: it was already acknowledged or has been handled."
	}
	if isForm {
		replyPage(w, http.StatusOK, "Done", state+" "+e.Type, "")
		return
	}
	jsonOut(w, 200, map[string]any{"acknowledged": created, "event_id": e.ID, "message": state})
}

// twilioSignature is what Twilio sends in X-Twilio-Signature: base64(HMAC-SHA1(authToken, url +
// every form parameter as name+value in name order)).
func twilioSignature(authToken, fullURL string, form url.Values) string {
	keys := make([]string, 0, len(form))
	for k := range form {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(fullURL)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(form.Get(k))
	}
	m := hmac.New(sha1.New, []byte(authToken))
	m.Write([]byte(b.String()))
	return base64.StdEncoding.EncodeToString(m.Sum(nil))
}

func twiml(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "text/xml; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	var esc strings.Builder
	_ = xml.EscapeText(&esc, []byte(msg))
	_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Response><Message>` + esc.String() + `</Message></Response>`))
}

// inboundSMS takes a Twilio-style text reply. The request must carry a valid signature, so only
// Twilio (holding the auth token) can drive it; the sender's number must belong to a contact who
// was paged for the event; and the only thing it can do is acknowledge. The tenant is part of the
// signed URL (?tenant=), so it cannot be changed in transit.
func (s *Server) inboundSMS(w http.ResponseWriter, r *http.Request) {
	if s.Cfg.SMSAuthToken == "" {
		http.NotFound(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	full := strings.TrimRight(s.Cfg.PublicBaseURL, "/") + r.URL.RequestURI()
	want := twilioSignature(s.Cfg.SMSAuthToken, full, r.PostForm)
	if !hmac.Equal([]byte(want), []byte(r.Header.Get("X-Twilio-Signature"))) {
		http.Error(w, "invalid signature", http.StatusForbidden)
		return
	}
	tenantID := r.URL.Query().Get("tenant")
	if tenantID == "" {
		tenantID = s.Cfg.Tenant
	}
	if !s.tenantUsable(r.Context(), tenantID) || tenantID == "" {
		twiml(w, "This number is not registered with Revati.")
		return
	}
	twiml(w, s.Service.AckBySMS(r.Context(), tenantID, r.PostForm.Get("From"), r.PostForm.Get("Body")))
}
