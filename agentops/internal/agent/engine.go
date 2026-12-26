// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/zyvorai/zyvor-revati/agentops/internal/llm"
	"github.com/zyvorai/zyvor-revati/agentops/internal/skills"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
	"github.com/zyvorai/zyvor-revati/agentops/internal/tools"
)

type Engine struct {
	LLM                 *llm.Client
	Registry            *tools.Registry
	Store               *state.Store
	Skills              *skills.Store
	MaxTurns            int
	MaxDelegateChildren int
}
type RunOptions struct {
	Toolsets map[string]bool
	Depth    int
	Role     string
}
type Result struct {
	Final     string                   `json:"final"`
	Turns     int                      `json:"turns"`
	ToolTrace []map[string]interface{} `json:"tool_trace,omitempty"`
}

func DefaultToolsets() map[string]bool {
	return map[string]bool{"incidents": true, "memory": true, "skills": true, "actions": true, "connectors": true}
}
func ChildToolsets(parent map[string]bool) map[string]bool {
	out := map[string]bool{}
	for k, v := range parent {
		if !v {
			continue
		}
		if k == "actions" || k == "connectors" || k == "memory" {
			continue
		}
		out[k] = true
	}
	out["skills"] = true
	return out
}
func (e *Engine) systemPrompt(opts RunOptions) string {
	cat := e.Skills.Catalog()
	var b strings.Builder
	b.WriteString("You are the supervisor of a generic agentic operations platform. Correlate evidence, diagnose likely root causes, recommend safe actions, and use tools when needed. Never claim an action happened unless a tool result proves it. Prefer deterministic data from tools over assumptions. Side effects may be blocked by the approval gate; if approval is required, clearly report the approval_id. Keep incidents actionable: owner, impact, evidence, recommendation, verification.\n\nAvailable on-demand skills:\n")
	for _, s := range cat {
		fmt.Fprintf(&b, "- %s: %s\n", s.Name, s.Description)
	}
	if opts.Depth > 0 {
		b.WriteString("\nYou are an isolated subagent. You do not share parent conversation state. You may investigate and summarize, but child tool access is intentionally narrower and you must not attempt to widen it.\n")
	}
	return b.String()
}
func delegateDef() llm.ToolDefinition {
	return llm.ToolDefinition{Type: "function", Function: llm.FunctionDefinition{Name: "delegate_task", Description: "Delegate up to several independent reasoning tasks to isolated read-only child agents.", Parameters: map[string]interface{}{"type": "object", "properties": map[string]interface{}{"tasks": map[string]interface{}{"type": "array", "maxItems": 8, "items": map[string]interface{}{"type": "object", "properties": map[string]interface{}{"goal": map[string]interface{}{"type": "string"}, "context": map[string]interface{}{"type": "string"}}, "required": []string{"goal"}}}}, "required": []string{"tasks"}}}}
}
func (e *Engine) Run(ctx context.Context, prompt string, opts RunOptions) (Result, error) {
	if opts.Toolsets == nil {
		opts.Toolsets = DefaultToolsets()
	}
	if !e.LLM.Enabled() {
		return Result{Final: "LLM disabled. Event correlation and deterministic APIs are running; set LLM_BASE_URL to enable agent reasoning."}, nil
	}
	msgs := []llm.Message{{Role: "system", Content: e.systemPrompt(opts)}, {Role: "user", Content: prompt}}
	defs := e.Registry.Definitions(opts.Toolsets)
	if opts.Depth == 0 {
		defs = append(defs, delegateDef())
	}
	trace := []map[string]interface{}{}
	for turn := 1; turn <= e.MaxTurns; turn++ {
		m, err := e.LLM.Complete(ctx, msgs, defs)
		if err != nil {
			return Result{}, err
		}
		msgs = append(msgs, m)
		if len(m.ToolCalls) == 0 {
			return Result{Final: m.Content, Turns: turn, ToolTrace: trace}, nil
		}
		for _, tc := range m.ToolCalls {
			var res interface{}
			var xerr error
			if tc.Function.Name == "delegate_task" && opts.Depth == 0 {
				res, xerr = e.delegate(ctx, tc.Function.Arguments, opts)
			} else {
				res, xerr = e.Registry.Execute(ctx, tc.Function.Name, json.RawMessage(tc.Function.Arguments), opts.Toolsets)
			}
			payload := map[string]interface{}{"tool": tc.Function.Name, "args": json.RawMessage(tc.Function.Arguments), "result": res}
			if xerr != nil {
				payload["error"] = xerr.Error()
			}
			trace = append(trace, payload)
			rb, _ := json.Marshal(payload)
			msgs = append(msgs, llm.Message{Role: "tool", ToolCallID: tc.ID, Name: tc.Function.Name, Content: string(rb)})
		}
	}
	return Result{Final: "Agent stopped after reaching the configured turn budget.", Turns: e.MaxTurns, ToolTrace: trace}, nil
}
func (e *Engine) delegate(ctx context.Context, args string, parent RunOptions) (interface{}, error) {
	var in struct {
		Tasks []struct {
			Goal    string `json:"goal"`
			Context string `json:"context"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal([]byte(args), &in); err != nil {
		return nil, err
	}
	if len(in.Tasks) == 0 {
		return nil, fmt.Errorf("no tasks")
	}
	limit := e.MaxDelegateChildren
	if limit < 1 {
		limit = 1
	}
	sem := make(chan struct{}, limit)
	out := make([]map[string]interface{}, len(in.Tasks))
	var wg sync.WaitGroup
	for i, t := range in.Tasks {
		wg.Add(1)
		go func(i int, t struct {
			Goal    string `json:"goal"`
			Context string `json:"context"`
		}) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				out[i] = map[string]interface{}{"error": ctx.Err().Error()}
				return
			}
			defer func() { <-sem }()
			r, err := e.Run(ctx, "GOAL: "+t.Goal+"\nCONTEXT: "+t.Context, RunOptions{Toolsets: ChildToolsets(parent.Toolsets), Depth: parent.Depth + 1, Role: "leaf"})
			if err != nil {
				out[i] = map[string]interface{}{"goal": t.Goal, "error": err.Error()}
			} else {
				out[i] = map[string]interface{}{"goal": t.Goal, "summary": r.Final, "turns": r.Turns}
			}
		}(i, t)
	}
	wg.Wait()
	return out, nil
}
