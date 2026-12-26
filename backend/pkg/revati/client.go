// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package revati is the Go client for Zyvor Revati. It depends only on the standard library.
//
//	c := revati.New("https://revati.example", os.Getenv("REVATI_TOKEN"))
//	res, err := c.Accept(ctx, revati.Event{Type: "irrigation.required", Severity: "high",
//		Data: map[string]any{"zone": "A4"}})
//
// Accept is safe to retry and does so itself: the idempotency key is chosen once per call (a
// random one if you did not supply your own) and reused on every attempt, so a request that
// reached Revati but whose answer was lost cannot create a second event.
package revati

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/webhook"
)

// Event is the part of an event a client reads and writes.
type Event struct {
	ID             string            `json:"id,omitempty"`
	Type           string            `json:"type"`
	Source         string            `json:"source,omitempty"`
	Severity       string            `json:"severity,omitempty"`
	State          string            `json:"state,omitempty"`
	IdempotencyKey string            `json:"idempotency_key,omitempty"`
	CorrelationID  string            `json:"correlation_id,omitempty"`
	Data           map[string]any    `json:"data,omitempty"`
	Tags           map[string]string `json:"tags,omitempty"`
	OccurredAt     time.Time         `json:"occurred_at,omitzero"`
}

// AcceptResult is Revati's answer to Accept.
type AcceptResult struct {
	Event     Event
	Created   bool // false when the idempotency key was already known
	Duplicate bool
}

// Detail is an event with its history.
type Detail struct {
	Event         Event            `json:"event"`
	Timeline      []map[string]any `json:"timeline"`
	Notifications []map[string]any `json:"notifications"`
	Actions       []map[string]any `json:"actions"`
	Verifications []map[string]any `json:"verifications"`
	Approvals     []map[string]any `json:"approvals"`
}

// APIError is a non-2xx answer.
type APIError struct {
	Status  int
	Message string
	Body    map[string]any

	retryAfter time.Duration
}

func (e *APIError) Error() string { return fmt.Sprintf("revati: %d %s", e.Status, e.Message) }

// IsConflict reports a 409, which Revati uses for refused workflow moves.
func (e *APIError) IsConflict() bool { return e.Status == http.StatusConflict }

// Client talks to one Revati.
type Client struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
	// Retries is how many times a transient failure is retried (default 3).
	Retries int

	sleep func(time.Duration) // replaced in tests
}

// New returns a client with sensible defaults.
func New(baseURL, token string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/"), Token: token, HTTP: &http.Client{Timeout: 30 * time.Second}, Retries: 3, sleep: time.Sleep}
}

func (c *Client) retries() int {
	if c.Retries < 0 {
		return 0
	}
	if c.Retries == 0 {
		return 3
	}
	return c.Retries
}

// do sends one request. When retry is true, transport errors, 429 and 5xx are retried with
// backoff; it is only ever set for requests that are idempotent by key or by nature.
func (c *Client) do(ctx context.Context, method, path string, in, out any, retry bool) (int, error) {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return 0, err
		}
	}
	attempts := 1
	if retry {
		attempts += c.retries()
	}
	var lastErr error
	for i := 0; i < attempts; i++ {
		if i > 0 {
			wait := backoff(i)
			var ae *APIError
			if errors.As(lastErr, &ae) {
				if ae.retryAfter > 0 {
					wait = min(ae.retryAfter, 30*time.Second)
				}
			}
			s := c.sleep
			if s == nil {
				s = time.Sleep
			}
			s(wait)
		}
		status, err := c.once(ctx, method, path, body, out)
		if err == nil {
			return status, nil
		}
		lastErr = err
		if ctx.Err() != nil || !transient(err) {
			return status, err
		}
	}
	return 0, lastErr
}

func (c *Client) once(ctx context.Context, method, path string, body []byte, out any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	h := c.HTTP
	if h == nil {
		h = http.DefaultClient
	}
	resp, err := h.Do(req)
	if err != nil {
		return 0, &transportError{err}
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if resp.StatusCode/100 != 2 {
		ae := &APIError{Status: resp.StatusCode, Body: map[string]any{}}
		_ = json.Unmarshal(raw, &ae.Body)
		if m, _ := ae.Body["error"].(string); m != "" {
			ae.Message = m
		} else {
			ae.Message = http.StatusText(resp.StatusCode)
		}
		if ra, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && ra > 0 {
			ae.retryAfter = time.Duration(ra) * time.Second
		}
		return resp.StatusCode, ae
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return resp.StatusCode, fmt.Errorf("revati: unreadable response: %w", err)
		}
	}
	return resp.StatusCode, nil
}

type transportError struct{ error }

func (t *transportError) Unwrap() error { return t.error }

func transient(err error) bool {
	var te *transportError
	if errors.As(err, &te) {
		return true
	}
	var ae *APIError
	if errors.As(err, &ae) {
		return ae.Status == 429 || ae.Status >= 500
	}
	return false
}

func backoff(attempt int) time.Duration {
	d := 200 * time.Millisecond << min(attempt-1, 5)
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d/2 + time.Duration(mrand.Int64N(int64(d/2)+1))
}

func newKey() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return "sdk-" + hex.EncodeToString(b)
}

// Accept submits an event. It retries transient failures (network errors, 429, 5xx) with the
// same idempotency key. If ev.IdempotencyKey is empty a random one is generated once and used
// for every attempt, so a retry can never create a second event; to deduplicate across separate
// calls, supply your own stable key.
func (c *Client) Accept(ctx context.Context, ev Event) (AcceptResult, error) {
	if ev.Type == "" {
		return AcceptResult{}, errors.New("revati: event type is required")
	}
	if ev.IdempotencyKey == "" {
		ev.IdempotencyKey = newKey()
	}
	var out struct {
		Event     Event `json:"event"`
		Created   bool  `json:"created"`
		Duplicate bool  `json:"duplicate"`
	}
	if _, err := c.do(ctx, http.MethodPost, "/v1/events", ev, &out, true); err != nil {
		return AcceptResult{}, err
	}
	return AcceptResult{Event: out.Event, Created: out.Created, Duplicate: out.Duplicate}, nil
}

// Event fetches one event with its notifications, actions, verifications and timeline.
func (c *Client) Event(ctx context.Context, id string) (Detail, error) {
	var d Detail
	_, err := c.do(ctx, http.MethodGet, "/v1/events/"+url.PathEscape(id), nil, &d, true)
	return d, err
}

// Events lists recent events, newest first.
func (c *Client) Events(ctx context.Context, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = 100
	}
	var out struct {
		Items []Event `json:"items"`
	}
	_, err := c.do(ctx, http.MethodGet, "/v1/events?limit="+strconv.Itoa(limit), nil, &out, true)
	return out.Items, err
}

// Ack records a decision on an event: "acknowledge" (the default), "approve" or "reject".
func (c *Client) Ack(ctx context.Context, id, decision, note string) error {
	// An acknowledgement is idempotent per event and actor, so retrying it is safe.
	_, err := c.do(ctx, http.MethodPost, "/v1/events/"+url.PathEscape(id)+"/ack", map[string]string{"decision": decision, "note": note}, nil, true)
	return err
}

// Replay re-drives an event: stage "notify" or "restart", with a reason. Not retried
// automatically, because a lost answer would be ambiguous; check the event before repeating.
func (c *Client) Replay(ctx context.Context, id, stage, reason string) (map[string]any, error) {
	out := map[string]any{}
	_, err := c.do(ctx, http.MethodPost, "/v1/events/"+url.PathEscape(id)+"/replay", map[string]string{"stage": stage, "reason": reason}, &out, false)
	return out, err
}

// Tail streams live updates (Server-Sent Events) to fn until ctx ends or fn returns an error.
func (c *Client) Tail(ctx context.Context, fn func(map[string]any) error) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/v1/stream", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	h := *http.DefaultClient
	if c.HTTP != nil {
		h = *c.HTTP
	}
	h.Timeout = 0 // a stream has no overall deadline; the context ends it
	resp, err := h.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		ae := &APIError{Status: resp.StatusCode, Body: map[string]any{}}
		_ = json.Unmarshal(raw, &ae.Body)
		ae.Message, _ = ae.Body["error"].(string)
		return ae
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	var evName string
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			evName = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: ") && evName == "revati":
			var m map[string]any
			if json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &m) == nil {
				if err := fn(m); err != nil {
					return err
				}
			}
		case line == "":
			evName = ""
		}
	}
	if ctx.Err() != nil {
		return nil
	}
	return sc.Err()
}

// VerifyWebhook checks the Standard Webhooks headers of a request Revati sent you. Pass the raw
// body bytes, before any JSON parsing.
func VerifyWebhook(secret string, headers http.Header, body []byte) error {
	return webhook.Verify(secret, headers, body, time.Now())
}
