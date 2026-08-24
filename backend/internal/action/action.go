package action

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/domain"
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
	Targets map[string]string
	Client  *http.Client
}

func (h *HTTPExecutor) Name() string { return "http-action-gateway" }
func (h *HTTPExecutor) Execute(ctx context.Context, a domain.ActionIntent) (Result, error) {
	u := h.Targets[a.Target]
	if u == "" {
		return Result{State: "failed"}, fmt.Errorf("unknown action target %q", a.Target)
	}
	if strings.HasPrefix(u, "mock://") {
		return Result{ProviderID: domain.NewID("mockact"), State: "executed", Evidence: map[string]any{"mode": "mock", "target": a.Target}}, nil
	}
	b, _ := json.Marshal(map[string]any{"action_id": a.ID, "event_id": a.EventID, "command": a.Command, "payload": a.Payload})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", a.IdempotencyKey)
	c := h.Client
	if c == nil {
		c = &http.Client{Timeout: 12 * time.Second}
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
// Relay process restarts and ambiguous network timeouts.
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
	if r, ok := i.results[a.IdempotencyKey]; ok {
		i.mu.Unlock()
		return r, nil
	}
	i.mu.Unlock()
	r, err := i.Next.Execute(ctx, a)
	if err != nil {
		return r, err
	}
	i.mu.Lock()
	i.results[a.IdempotencyKey] = r
	i.mu.Unlock()
	return r, nil
}
