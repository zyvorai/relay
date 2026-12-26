// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package action

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Affected is one thing a gateway says an action would change.
type Affected struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	Change string `json:"change,omitempty"`
}

// DryRunResult is what a gateway reports it WOULD do, without doing it.
type DryRunResult struct {
	// DryRun must be true in the gateway's response. It is how Revati knows the endpoint really
	// is a dry run and not an action endpoint that happened to answer: a response without it is
	// discarded.
	DryRun       bool       `json:"dry_run"`
	WouldExecute bool       `json:"would_execute"`
	Summary      string     `json:"summary,omitempty"`
	Affected     []Affected `json:"affected,omitempty"`
	Warnings     []string   `json:"warnings,omitempty"`
}

// DryRunner is implemented by executors that can preview an action. Previewing never
// actuates anything and never touches the action's idempotency key.
type DryRunner interface {
	DryRun(ctx context.Context, a domain.ActionIntent) (DryRunResult, error)
}

// ErrDryRunUnsupported means the target has no dry-run endpoint (or is not one Revati will
// preview). It is an expected answer, not a failure: older gateways simply do not have one.
var ErrDryRunUnsupported = errors.New("this action target does not support dry-run")

// dryRunURL maps an action target URL to its dry-run URL. Only the documented contract
// shape, <base>/v1/actions, is previewed; anything else is refused so a preview can never be
// sent to an endpoint that might treat it as a real request.
func dryRunURL(target string) (string, error) {
	u, err := url.Parse(target)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", ErrDryRunUnsupported
	}
	if !strings.HasSuffix(strings.TrimRight(u.Path, "/"), "/v1/actions") {
		return "", ErrDryRunUnsupported
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/dry-run"
	return u.String(), nil
}

func mockDryRun(a domain.ActionIntent) DryRunResult {
	return DryRunResult{
		DryRun: true, WouldExecute: true,
		Summary:  fmt.Sprintf("mock target %q would run %q (nothing is sent anywhere)", a.Target, a.Command),
		Affected: []Affected{{Kind: "target", ID: a.Target, Change: a.Command}},
	}
}

// DryRun previews a against the action gateway without executing it.
func (h *HTTPExecutor) DryRun(ctx context.Context, a domain.ActionIntent) (DryRunResult, error) {
	h.mu.RLock()
	u := h.Targets[a.TenantID][a.Target]
	h.mu.RUnlock()
	if u == "" {
		return DryRunResult{}, fmt.Errorf("unknown action target %q", a.Target)
	}
	if strings.HasPrefix(u, "mock://") {
		return mockDryRun(a), nil
	}
	endpoint, err := dryRunURL(u)
	if err != nil {
		return DryRunResult{}, err
	}
	body, _ := json.Marshal(map[string]any{"action_id": a.ID, "event_id": a.EventID, "command": a.Command, "payload": a.Payload, "dry_run": true})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return DryRunResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Revati-Dry-Run", "true")
	trace.Inject(ctx, req.Header)
	c := h.client()
	resp, err := c.Do(req)
	if err != nil {
		return DryRunResult{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	switch resp.StatusCode {
	case http.StatusNotFound, http.StatusMethodNotAllowed, http.StatusNotImplemented:
		return DryRunResult{}, ErrDryRunUnsupported
	}
	if resp.StatusCode/100 != 2 {
		return DryRunResult{}, fmt.Errorf("target %s dry-run: %s %s", a.Target, resp.Status, strings.TrimSpace(string(raw)))
	}
	var out DryRunResult
	if err := json.Unmarshal(raw, &out); err != nil {
		return DryRunResult{}, fmt.Errorf("target %s dry-run: unreadable response: %w", a.Target, err)
	}
	if !out.DryRun {
		return DryRunResult{}, fmt.Errorf("target %s did not confirm a dry run (no \"dry_run\": true in the response); the answer was ignored", a.Target)
	}
	return out, nil
}

// client returns the configured HTTP client or a short-timeout default.
func (h *HTTPExecutor) client() *http.Client {
	if h.Client != nil {
		return h.Client
	}
	if h.TLSInsecure {
		return NewHTTPExecutor("", nil, true).Client
	}
	return &http.Client{Timeout: 12 * time.Second}
}

// DryRun for the mock never records the action as seen.
func (m *Mock) DryRun(_ context.Context, a domain.ActionIntent) (DryRunResult, error) {
	return mockDryRun(a), nil
}

// DryRun passes through; previewing does not touch the idempotency cache.
func (i *Idempotent) DryRun(ctx context.Context, a domain.ActionIntent) (DryRunResult, error) {
	if d, ok := i.Next.(DryRunner); ok {
		return d.DryRun(ctx, a)
	}
	return DryRunResult{}, ErrDryRunUnsupported
}

// DryRun passes through without going through (or affecting) the circuit breaker: a preview
// must not trip the breaker that protects real actions.
func (g *Guarded) DryRun(ctx context.Context, a domain.ActionIntent) (DryRunResult, error) {
	if d, ok := g.Next.(DryRunner); ok {
		return d.DryRun(ctx, a)
	}
	return DryRunResult{}, ErrDryRunUnsupported
}
