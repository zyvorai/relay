// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package revati

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/webhook"
)

func client(t *testing.T, h http.Handler) (*Client, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New(srv.URL, "tok")
	var slept []time.Duration
	c.sleep = func(d time.Duration) { slept = append(slept, d) }
	return c, &slept
}

func TestAcceptSendsAuthAndGeneratesOneKeyReusedAcrossRetries(t *testing.T) {
	var keys []string
	var calls atomic.Int32
	c, slept := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			t.Errorf("missing bearer: %q", r.Header.Get("Authorization"))
		}
		var ev Event
		_ = json.NewDecoder(r.Body).Decode(&ev)
		keys = append(keys, ev.IdempotencyKey)
		if calls.Add(1) < 3 {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(202)
		_, _ = w.Write([]byte(`{"event":{"id":"evt_1","type":"x","state":"accepted"},"created":true,"duplicate":false}`))
	}))
	res, err := c.Accept(context.Background(), Event{Type: "x", Severity: "high"})
	if err != nil || !res.Created || res.Event.ID != "evt_1" {
		t.Fatalf("%v %+v", err, res)
	}
	if len(keys) != 3 || keys[0] == "" || keys[0] != keys[1] || keys[1] != keys[2] {
		t.Fatalf("the same key must be reused on every attempt: %v", keys)
	}
	if !strings.HasPrefix(keys[0], "sdk-") || len(*slept) != 2 {
		t.Fatalf("key %q, backoffs %v", keys[0], *slept)
	}
}

func TestAcceptKeepsCallerKeyAndReportsDuplicate(t *testing.T) {
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ev Event
		_ = json.NewDecoder(r.Body).Decode(&ev)
		if ev.IdempotencyKey != "mine" {
			t.Errorf("key rewritten: %q", ev.IdempotencyKey)
		}
		_, _ = w.Write([]byte(`{"event":{"id":"evt_1"},"created":false,"duplicate":true}`))
	}))
	res, err := c.Accept(context.Background(), Event{Type: "x", IdempotencyKey: "mine"})
	if err != nil || res.Created || !res.Duplicate {
		t.Fatalf("%v %+v", err, res)
	}
}

func TestAcceptDoesNotRetryClientErrors(t *testing.T) {
	var calls atomic.Int32
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"error":"payload does not match the policy schema","violations":["zone"]}`))
	}))
	_, err := c.Accept(context.Background(), Event{Type: "x"})
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 422 || !strings.Contains(ae.Message, "schema") || ae.Body["violations"] == nil {
		t.Fatalf("%v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("a 422 was retried %d times", calls.Load())
	}
}

func TestRetryHonoursRetryAfterAndGivesUp(t *testing.T) {
	var calls atomic.Int32
	c, slept := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(429)
	}))
	c.Retries = 2
	_, err := c.Accept(context.Background(), Event{Type: "x"})
	var ae *APIError
	if !errors.As(err, &ae) || ae.Status != 429 {
		t.Fatalf("%v", err)
	}
	if calls.Load() != 3 || len(*slept) != 2 || (*slept)[0] != 7*time.Second {
		t.Fatalf("calls=%d sleeps=%v", calls.Load(), *slept)
	}
}

func TestTransportErrorIsRetried(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens any more
	c := New(url, "")
	var n int
	c.sleep = func(time.Duration) { n++ }
	c.Retries = 2
	if _, err := c.Accept(context.Background(), Event{Type: "x"}); err == nil {
		t.Fatal("expected an error")
	}
	if n != 2 {
		t.Fatalf("retried %d times, want 2", n)
	}
}

func TestAcceptValidatesType(t *testing.T) {
	c := New("http://x", "")
	if _, err := c.Accept(context.Background(), Event{}); err == nil {
		t.Fatal("empty type accepted")
	}
}

func TestReplayIsNotRetried(t *testing.T) {
	var calls atomic.Int32
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(503)
	}))
	if _, err := c.Replay(context.Background(), "e1", "notify", "why"); err == nil {
		t.Fatal("expected error")
	}
	if calls.Load() != 1 {
		t.Fatalf("replay retried %d times", calls.Load())
	}
}

func TestEventEventsAckPaths(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/ack"):
			var b map[string]string
			_ = json.NewDecoder(r.Body).Decode(&b)
			if b["decision"] != "approve" || b["note"] != "ok" {
				t.Errorf("ack body %v", b)
			}
			_, _ = w.Write([]byte(`{"created":true}`))
		case r.URL.Path == "/v1/events":
			_, _ = w.Write([]byte(`{"items":[{"id":"a","type":"t"},{"id":"b","type":"t"}]}`))
		default:
			_, _ = w.Write([]byte(`{"event":{"id":"evt 1","type":"t"},"timeline":[{"kind":"event"}]}`))
		}
	}))
	d, err := c.Event(context.Background(), "evt 1")
	if err != nil || d.Event.ID != "evt 1" || len(d.Timeline) != 1 {
		t.Fatalf("%v %+v", err, d)
	}
	evs, err := c.Events(context.Background(), 5)
	if err != nil || len(evs) != 2 {
		t.Fatalf("%v %v", err, evs)
	}
	if err := c.Ack(context.Background(), "e/1", "approve", "ok"); err != nil {
		t.Fatal(err)
	}
	want := []string{"GET /v1/events/evt%201", "GET /v1/events?limit=5", "POST /v1/events/e%2F1/ack"}
	if fmt.Sprint(seen) != fmt.Sprint(want) {
		t.Fatalf("paths %v, want %v", seen, want)
	}
}

func TestTailParsesRevatiEventsOnly(t *testing.T) {
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fl := w.(http.Flusher)
		fmt.Fprint(w, "event: ready\ndata: {\"ok\":true}\n\n: keepalive\n\n")
		fmt.Fprint(w, "event: revati\ndata: {\"type\":\"audit\",\"kind\":\"workflow\"}\n\n")
		fmt.Fprint(w, "event: revati\ndata: {\"type\":\"event\",\"event_id\":\"e1\"}\n\n")
		fl.Flush()
	}))
	var got []map[string]any
	err := c.Tail(context.Background(), func(m map[string]any) error { got = append(got, m); return nil })
	if err != nil || len(got) != 2 || got[1]["event_id"] != "e1" {
		t.Fatalf("%v %v", err, got)
	}
	stop := errors.New("stop")
	err = c.Tail(context.Background(), func(map[string]any) error { return stop })
	if !errors.Is(err, stop) {
		t.Fatalf("callback error not returned: %v", err)
	}
}

func TestTailReportsAuthFailure(t *testing.T) {
	c, _ := client(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
	}))
	var ae *APIError
	if err := c.Tail(context.Background(), nil); !errors.As(err, &ae) || ae.Status != 401 {
		t.Fatalf("%v", err)
	}
}

func TestVerifyWebhookWrapper(t *testing.T) {
	secret, _ := webhook.NewSecret()
	body := []byte(`{"type":"event.accepted"}`)
	now := time.Now()
	sig, _ := webhook.Sign(secret, "msg_1", now, body)
	h := http.Header{}
	h.Set("webhook-id", "msg_1")
	h.Set("webhook-timestamp", fmt.Sprint(now.Unix()))
	h.Set("webhook-signature", sig)
	if err := VerifyWebhook(secret, h, body); err != nil {
		t.Fatal(err)
	}
	if VerifyWebhook(secret, h, []byte(`{}`)) == nil {
		t.Fatal("tampered body verified")
	}
}
