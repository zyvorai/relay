// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package action

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/circuit"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

type Result struct {
	ProviderID string         `json:"provider_id"`
	State      string         `json:"state"`
	Evidence   map[string]any `json:"evidence,omitempty"`
}
type Executor interface {
	Execute(context.Context, domain.ActionIntent) (Result, error)
	Name() string
}

type Mock struct {
	mu   sync.Mutex
	Seen map[string]Result
	Fail bool
}

func NewMock() *Mock         { return &Mock{Seen: map[string]Result{}} }
func (m *Mock) Name() string { return "mock-controller" }
func (m *Mock) Execute(_ context.Context, a domain.ActionIntent) (Result, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r, ok := m.Seen[a.IdempotencyKey]; ok {
		return r, nil
	}
	if m.Fail {
		return Result{State: "failed"}, errors.New("simulated controller failure")
	}
	r := Result{ProviderID: domain.NewID("ctrl"), State: "executed", Evidence: map[string]any{"target": a.Target, "command": a.Command}}
	m.Seen[a.IdempotencyKey] = r
	return r, nil
}

type HTTPExecutor struct {
	mu          sync.RWMutex
	Targets     map[string]map[string]string // tenant -> target key -> url
	Client      *http.Client
	TLSInsecure bool
}

// NewHTTPExecutor builds an action gateway client. When tlsInsecure is true,
// HTTPS action targets skip certificate verification (lab self-signed only).
// defaultTenant/defaultTargets seed the process's own tenant's targets so a
// freshly booted single-tenant deployment works before any Settings save.
func NewHTTPExecutor(defaultTenant string, defaultTargets map[string]string, tlsInsecure bool) *HTTPExecutor {
	h := &HTTPExecutor{Targets: map[string]map[string]string{}, TLSInsecure: tlsInsecure}
	if defaultTenant != "" {
		h.SetTargetsForTenant(defaultTenant, defaultTargets)
	}
	if tlsInsecure {
		h.Client = &http.Client{
			Timeout: 12 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // lab PoV only
			},
		}
	}
	return h
}

func (h *HTTPExecutor) Name() string { return "http-action-gateway" }

// SetTargetsForTenant replaces tenant's action target map (admin settings
// UX). Copies input so later mutation of the caller's map is inert.
func (h *HTTPExecutor) SetTargetsForTenant(tenant string, t map[string]string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	next := map[string]string{}
	for k, v := range t {
		if k != "" && v != "" {
			next[k] = v
		}
	}
	h.Targets[tenant] = next
}

func (h *HTTPExecutor) Execute(ctx context.Context, a domain.ActionIntent) (Result, error) {
	h.mu.RLock()
	u := h.Targets[a.TenantID][a.Target]
	h.mu.RUnlock()
	if u == "" {
		return Result{State: "failed"}, fmt.Errorf("unknown action target %q", a.Target)
	}
	if strings.HasPrefix(u, "mock://") {
		return Result{ProviderID: domain.NewID("mockact"), State: "executed", Evidence: map[string]any{"mode": "mock", "target": a.Target}}, nil
	}
	body := map[string]any{"action_id": a.ID, "event_id": a.EventID, "command": a.Command, "payload": a.Payload}
	if a.Kind != "" {
		// A rollback tells the gateway what it is undoing; forward actions keep the original body.
		body["kind"] = a.Kind
		body["compensates_action_id"] = a.CompensatesActionID
	}
	b, _ := json.Marshal(body)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", a.IdempotencyKey)
	trace.Inject(ctx, req.Header)
	c := h.Client
	if c == nil {
		if h.TLSInsecure {
			c = &http.Client{
				Timeout: 12 * time.Second,
				Transport: &http.Transport{
					TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // lab PoV only
				},
			}
		} else {
			c = &http.Client{Timeout: 12 * time.Second}
		}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Result{State: "failed"}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode/100 != 2 {
		return Result{State: "failed"}, fmt.Errorf("target %s: %s %s", a.Target, resp.Status, string(raw))
	}
	var out Result
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	if out.State == "" {
		out.State = "executed"
	}
	if out.ProviderID == "" {
		out.ProviderID = resp.Header.Get("X-Action-ID")
	}
	return out, nil
}

// Idempotent wraps an executor with process-local duplicate suppression. In production,
// the downstream Action Gateway must also persist the Idempotency-Key so safety survives
// Revati process restarts and ambiguous network timeouts.
type Idempotent struct {
	Next    Executor
	mu      sync.Mutex
	results map[string]Result
}

func NewIdempotent(next Executor) *Idempotent {
	return &Idempotent{Next: next, results: map[string]Result{}}
}
func (i *Idempotent) Name() string { return "idempotent(" + i.Next.Name() + ")" }
func (i *Idempotent) Execute(ctx context.Context, a domain.ActionIntent) (Result, error) {
	i.mu.Lock()
	defer i.mu.Unlock()
	if r, ok := i.results[a.IdempotencyKey]; ok {
		return r, nil
	}
	r, err := i.Next.Execute(ctx, a)
	if err != nil {
		return r, err
	}
	i.results[a.IdempotencyKey] = r
	return r, nil
}

// Guarded wraps an Executor with a circuit breaker.
type Guarded struct {
	Next Executor
	CB   *circuit.Breaker
}

func NewGuarded(next Executor, threshold int, cooldown time.Duration) *Guarded {
	return &Guarded{Next: next, CB: circuit.New("action", threshold, cooldown)}
}
func (g *Guarded) Name() string { return "circuit(" + g.Next.Name() + ")" }
func (g *Guarded) Execute(ctx context.Context, a domain.ActionIntent) (Result, error) {
	if err := g.CB.Allow(); err != nil {
		return Result{State: "failed"}, fmt.Errorf("%w: action", err)
	}
	r, err := g.Next.Execute(ctx, a)
	if err != nil {
		g.CB.Failure()
		return r, err
	}
	g.CB.Success()
	return r, nil
}
