// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package agent is the edge spool: a small local service that accepts events from devices
// and PLCs, writes each one durably to disk before answering, and forwards it to the central
// Revati with the same idempotency key whenever the link allows.
//
// Why duplicates cannot happen by construction: every event leaves the agent carrying an
// idempotency key (the sender's, or one the agent mints and stores with the event), and
// Revati returns the original event for a key it has already accepted. So retrying after a
// lost response, a crash, or a long outage can repeat a request but never create a second
// event. The agent only drops an entry after Revati answered 2xx.
package agent

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	mrand "math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/spool"
)

const (
	maxBodyBytes = 2 << 20 // same cap as Revati's POST /v1/events
	userAgent    = "zyvor-revati-agent"
)

// Config is the agent's settings.
type Config struct {
	Upstream      string // central Revati base URL, e.g. https://revati.example
	APIKey        string // service-account key (zrk_...) for the central Revati
	LocalToken    string // optional bearer token local senders must present
	Workers       int    // concurrent forwards (default 4); ordering across events is not guaranteed
	MaxAge        time.Duration
	Limits        spool.Limits
	TLSInsecure   bool
	ForwardTimout time.Duration
	TickEvery     time.Duration
}

type Agent struct {
	cfg    Config
	sp     *spool.Spool
	client *http.Client
	log    *slog.Logger
	now    func() time.Time

	wake chan struct{}

	mu          sync.Mutex
	inflight    map[string]bool
	gateUntil   time.Time // no forwarding before this (upstream down / refused)
	failStreak  int
	lastSuccess time.Time
	lastFailure time.Time
	lastError   string
	authBlocked bool
	forwarded   int64
	failures    int64
}

// New builds an agent over an opened spool.
func New(cfg Config, sp *spool.Spool, log *slog.Logger) *Agent {
	if log == nil {
		log = slog.Default()
	}
	if cfg.Workers <= 0 {
		cfg.Workers = 4
	}
	if cfg.ForwardTimout <= 0 {
		cfg.ForwardTimout = 15 * time.Second
	}
	if cfg.TickEvery <= 0 {
		cfg.TickEvery = 500 * time.Millisecond
	}
	tr := &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: cfg.TLSInsecure}} //nolint:gosec // lab only, opt-in
	return &Agent{
		cfg: cfg, sp: sp, log: log, now: func() time.Time { return time.Now().UTC() },
		client:   &http.Client{Timeout: cfg.ForwardTimout, Transport: tr},
		wake:     make(chan struct{}, 1),
		inflight: map[string]bool{},
	}
}

func newKey() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "edge-" + hex.EncodeToString(b)
}

// Handler is the local HTTP surface. It deliberately exposes only event intake and status,
// so it cannot be used as a general proxy to the central Revati with the agent's credentials.
func (a *Agent) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, 200, map[string]any{"status": "ok", "product": "zyvor-revati-agent"})
	})
	mux.Handle("POST /v1/events", a.local(http.HandlerFunc(a.postEvent)))
	mux.Handle("GET /v1/spool", a.local(http.HandlerFunc(a.status)))
	mux.Handle("GET /metrics", a.local(http.HandlerFunc(a.metrics)))
	return mux
}

func (a *Agent) local(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.cfg.LocalToken != "" {
			got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if subtle.ConstantTimeCompare([]byte(got), []byte(a.cfg.LocalToken)) != 1 {
				writeJSON(w, 401, map[string]any{"error": "unauthorized"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// postEvent durably queues an event and answers 202 only after it is on disk.
func (a *Agent) postEvent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeJSON(w, 413, map[string]any{"error": "event larger than 2 MB"})
			return
		}
		writeJSON(w, 400, map[string]any{"error": "could not read the request body"})
		return
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber() // keep numbers exactly as the sender wrote them
	var ev map[string]any
	if err := d.Decode(&ev); err != nil || ev == nil {
		writeJSON(w, 400, map[string]any{"error": "body must be a JSON object"})
		return
	}
	if t, _ := ev["type"].(string); strings.TrimSpace(t) == "" {
		writeJSON(w, 400, map[string]any{"error": "type is required"})
		return
	}
	key, _ := ev["idempotency_key"].(string)
	if strings.TrimSpace(key) == "" {
		key = newKey() // stored with the event, so every retry carries the same key
		ev["idempotency_key"] = key
	}
	body, err := json.Marshal(ev)
	if err != nil {
		writeJSON(w, 400, map[string]any{"error": "could not encode the event"})
		return
	}
	e, dup, err := a.sp.Put(key, body, a.now())
	switch {
	case errors.Is(err, spool.ErrFull):
		w.Header().Set("Retry-After", "30")
		writeJSON(w, 503, map[string]any{"error": "the edge spool is full; nothing was stored, retry later"})
		return
	case err != nil:
		a.log.Error("spool write failed", "error", err)
		writeJSON(w, 500, map[string]any{"error": "could not store the event durably"})
		return
	}
	a.poke()
	st := a.sp.Stats()
	if dup {
		writeJSON(w, 200, map[string]any{"duplicate": true, "spooled": true, "idempotency_key": key, "id": e.ID, "pending": st.Pending})
		return
	}
	writeJSON(w, 202, map[string]any{"spooled": true, "idempotency_key": key, "id": e.ID, "pending": st.Pending})
}

func (a *Agent) poke() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}

// Status is what GET /v1/spool reports.
type Status struct {
	Pending           int       `json:"pending"`
	Bytes             int64     `json:"bytes"`
	OldestAgeSeconds  float64   `json:"oldest_age_seconds"`
	Rejected          int       `json:"rejected"`
	Expired           int       `json:"expired"`
	Corrupt           int       `json:"corrupt"`
	UpstreamReachable bool      `json:"upstream_reachable"`
	AuthBlocked       bool      `json:"auth_blocked"`
	LastSuccess       time.Time `json:"last_success,omitempty"`
	LastError         string    `json:"last_error,omitempty"`
	Forwarded         int64     `json:"forwarded"`
	Failures          int64     `json:"failures"`
}

// Status returns a snapshot.
func (a *Agent) Status() Status {
	st := a.sp.Stats()
	a.mu.Lock()
	defer a.mu.Unlock()
	out := Status{Pending: st.Pending, Bytes: st.Bytes, Rejected: st.Rejected, Expired: st.Expired, Corrupt: st.Corrupt,
		AuthBlocked: a.authBlocked, LastSuccess: a.lastSuccess, LastError: a.lastError, Forwarded: a.forwarded, Failures: a.failures,
		UpstreamReachable: !a.lastSuccess.IsZero() && !a.lastFailure.After(a.lastSuccess)}
	if !st.Oldest.IsZero() {
		out.OldestAgeSeconds = a.now().Sub(st.Oldest).Seconds()
	}
	return out
}

func (a *Agent) status(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, a.Status()) }

func (a *Agent) metrics(w http.ResponseWriter, _ *http.Request) {
	s := a.Status()
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	fmt.Fprintf(w, "# TYPE revati_agent_spool_pending gauge\nrevati_agent_spool_pending %d\n", s.Pending)
	fmt.Fprintf(w, "# TYPE revati_agent_spool_bytes gauge\nrevati_agent_spool_bytes %d\n", s.Bytes)
	fmt.Fprintf(w, "# TYPE revati_agent_spool_oldest_age_seconds gauge\nrevati_agent_spool_oldest_age_seconds %.0f\n", s.OldestAgeSeconds)
	fmt.Fprintf(w, "# TYPE revati_agent_spool_rejected gauge\nrevati_agent_spool_rejected %d\n", s.Rejected)
	fmt.Fprintf(w, "# TYPE revati_agent_spool_expired gauge\nrevati_agent_spool_expired %d\n", s.Expired)
	fmt.Fprintf(w, "# TYPE revati_agent_forwarded_total counter\nrevati_agent_forwarded_total %d\n", s.Forwarded)
	fmt.Fprintf(w, "# TYPE revati_agent_forward_failures_total counter\nrevati_agent_forward_failures_total %d\n", s.Failures)
	fmt.Fprintf(w, "# TYPE revati_agent_upstream_up gauge\nrevati_agent_upstream_up %d\n", b2i(s.UpstreamReachable))
	fmt.Fprintf(w, "# TYPE revati_agent_auth_blocked gauge\nrevati_agent_auth_blocked %d\n", b2i(s.AuthBlocked))
}

// Run forwards queued events until ctx is cancelled.
func (a *Agent) Run(ctx context.Context) {
	t := time.NewTicker(a.cfg.TickEvery)
	defer t.Stop()
	lastExpire := time.Time{}
	for {
		a.drainOnce(ctx)
		if a.cfg.MaxAge > 0 && a.now().Sub(lastExpire) > time.Minute {
			lastExpire = a.now()
			if n, err := a.sp.Expire(a.now().Add(-a.cfg.MaxAge)); err != nil {
				a.log.Error("expiring old events failed", "error", err)
			} else if n > 0 {
				a.log.Warn("events older than the maximum spool age were set aside in expired/", "count", n, "max_age", a.cfg.MaxAge.String())
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-a.wake:
		}
	}
}

// drainOnce forwards every due entry once, up to the worker limit at a time.
func (a *Agent) drainOnce(ctx context.Context) {
	for ctx.Err() == nil {
		a.mu.Lock()
		gated := a.now().Before(a.gateUntil)
		a.mu.Unlock()
		if gated {
			return
		}
		batch := a.claim(a.cfg.Workers * 4)
		if len(batch) == 0 {
			return
		}
		var wg sync.WaitGroup
		sem := make(chan struct{}, a.cfg.Workers)
		for _, e := range batch {
			wg.Add(1)
			sem <- struct{}{}
			go func(e spool.Entry) {
				defer wg.Done()
				defer func() { <-sem }()
				a.forward(ctx, e)
				a.mu.Lock()
				delete(a.inflight, e.ID)
				a.mu.Unlock()
			}(e)
		}
		wg.Wait()
	}
}

// claim returns due entries that are not already being forwarded and marks them in flight.
func (a *Agent) claim(n int) []spool.Entry {
	due := a.sp.Due(a.now(), n+a.cfg.Workers*4)
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []spool.Entry
	for _, e := range due {
		if a.inflight[e.ID] || len(out) >= n {
			continue
		}
		a.inflight[e.ID] = true
		out = append(out, e)
	}
	return out
}

func (a *Agent) url() string { return strings.TrimRight(a.cfg.Upstream, "/") + "/v1/events" }

// forward sends one entry and files the outcome.
func (a *Agent) forward(ctx context.Context, e spool.Entry) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url(), bytes.NewReader(e.Body))
	if err != nil {
		a.fail(e, 0, "bad upstream url: "+err.Error(), 0)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if a.cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+a.cfg.APIKey)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return // shutting down: leave the entry queued, nothing was lost
		}
		a.fail(e, 0, "upstream unreachable: "+err.Error(), 0)
		return
	}
	snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	resp.Body.Close()

	switch code := resp.StatusCode; {
	case code/100 == 2: // 202 accepted or 200 duplicate: either way Revati has the event
		if err := a.sp.Done(e.ID); err != nil {
			a.log.Error("could not remove a delivered event from the spool; it will be sent again and deduplicated", "id", e.ID, "error", err)
		}
		a.mu.Lock()
		a.forwarded++
		a.lastSuccess = a.now()
		a.failStreak, a.gateUntil, a.authBlocked, a.lastError = 0, time.Time{}, false, ""
		a.mu.Unlock()
	case code == 400 || code == 413 || code == 422:
		// The central Revati refused this event for what is in it; retrying cannot help.
		reason := fmt.Sprintf("upstream %d: %s", code, strings.TrimSpace(string(snippet)))
		if err := a.sp.Reject(e.ID, reason); err != nil {
			a.log.Error("could not set a rejected event aside", "id", e.ID, "error", err)
		}
		a.log.Warn("event rejected by the central revati and set aside in rejected/", "idempotency_key", e.IdempotencyKey, "reason", reason)
	case code == 401 || code == 403 || code == 404:
		// Our credentials or address are wrong. The events are fine: keep them and wait for a fix.
		a.mu.Lock()
		a.authBlocked = code != 404
		a.mu.Unlock()
		a.fail(e, code, fmt.Sprintf("upstream %d: check AGENT_API_KEY / AGENT_UPSTREAM: %s", code, strings.TrimSpace(string(snippet))), time.Minute)
	default: // 408, 425, 429, 5xx and anything unexpected: transient
		a.fail(e, code, fmt.Sprintf("upstream %d", code), retryAfter(resp.Header.Get("Retry-After")))
	}
}

func retryAfter(v string) time.Duration {
	if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	return 0
}

// fail records a transient failure and backs the whole forwarder off, so an outage costs a
// trickle of probes rather than one retry per queued event.
func (a *Agent) fail(e spool.Entry, code int, msg string, min time.Duration) {
	a.mu.Lock()
	a.failStreak++
	a.failures++
	a.lastFailure = a.now()
	a.lastError = msg
	wait := backoffFn(a.failStreak)
	if min > wait {
		wait = min
	}
	a.gateUntil = a.now().Add(wait)
	until := a.gateUntil
	a.mu.Unlock()
	if err := a.sp.Retry(e.ID, until, msg); err != nil {
		a.log.Error("could not record a failed attempt", "id", e.ID, "error", err)
	}
	a.log.Warn("forward failed; event stays queued", "idempotency_key", e.IdempotencyKey, "error", msg, "retry_in", wait.Round(time.Second).String())
}

// backoffFn is swapped by tests so they do not wait for real backoff.
var backoffFn = backoff

// backoff is 1s, 2s, 4s ... capped at 30s, with up to 20% jitter. The cap bounds how long an
// edge site waits to notice that its uplink came back.
func backoff(streak int) time.Duration {
	if streak < 1 {
		streak = 1
	}
	d := time.Duration(math.Min(30, math.Pow(2, float64(streak-1)))) * time.Second
	j := 1 + (mrand.Float64()*0.4 - 0.2)
	return time.Duration(float64(d) * j)
}
