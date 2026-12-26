// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package tools

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/llm"
	"github.com/zyvorai/zyvor-revati/agentops/internal/policy"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
)

type Handler func(context.Context, json.RawMessage) (interface{}, error)
type Tool struct {
	Name, Description, Risk, Toolset string
	Parameters                       map[string]interface{}
	Handler                          Handler
}
type Registry struct {
	mu     sync.RWMutex
	tools  map[string]Tool
	Policy policy.Engine
	Store  *state.Store
}

func New(s *state.Store, p policy.Engine) *Registry {
	return &Registry{tools: map[string]Tool{}, Policy: p, Store: s}
}
func (r *Registry) Register(t Tool) { r.mu.Lock(); defer r.mu.Unlock(); r.tools[t.Name] = t }
func (r *Registry) Definitions(allowed map[string]bool) []llm.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.tools))
	for n := range r.tools {
		names = append(names, n)
	}
	sort.Strings(names)
	out := []llm.ToolDefinition{}
	for _, n := range names {
		t := r.tools[n]
		if allowed != nil && !allowed[t.Toolset] {
			continue
		}
		out = append(out, llm.ToolDefinition{Type: "function", Function: llm.FunctionDefinition{Name: t.Name, Description: t.Description, Parameters: t.Parameters}})
	}
	return out
}
func (r *Registry) Execute(ctx context.Context, name string, args json.RawMessage, allowed map[string]bool) (interface{}, error) {
	r.mu.RLock()
	t, ok := r.tools[name]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown tool %s", name)
	}
	if allowed != nil && !allowed[t.Toolset] {
		return nil, fmt.Errorf("toolset %s is not available", t.Toolset)
	}
	d := r.Policy.Evaluate(t.Risk)
	if d.Allow {
		return t.Handler(ctx, args)
	}
	if d.RequireApproval {
		id := randomID("apr")
		a := state.Approval{ID: id, Tool: name, Args: append([]byte{}, args...), Risk: t.Risk, Reason: d.Reason, Status: "pending", CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
		if err := r.Store.PutApproval(a); err != nil {
			return nil, err
		}
		return map[string]interface{}{"status": "approval_required", "approval_id": id, "tool": name, "reason": d.Reason}, nil
	}
	return nil, fmt.Errorf("tool blocked: %s", d.Reason)
}
func (r *Registry) ExecuteApproved(ctx context.Context, id string) (interface{}, error) {
	if _, err := r.Store.TransitionApproval(id, "approved", "executing"); err != nil {
		return nil, err
	}
	a, ok := r.Store.GetApproval(id)
	if !ok {
		return nil, fmt.Errorf("approval not found")
	}
	r.mu.RLock()
	t, ok := r.tools[a.Tool]
	r.mu.RUnlock()
	if !ok {
		_, _ = r.Store.TransitionApproval(id, "executing", "failed")
		return nil, fmt.Errorf("tool no longer exists")
	}
	res, err := t.Handler(ctx, json.RawMessage(a.Args))
	if err != nil {
		_, _ = r.Store.TransitionApproval(id, "executing", "failed")
		return res, err
	}
	if _, terr := r.Store.TransitionApproval(id, "executing", "executed"); terr != nil {
		return res, terr
	}
	return res, nil
}
func randomID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
