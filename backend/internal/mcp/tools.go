// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/pkg/revati"
)

func toolDefs() []map[string]any {
	obj := func(props map[string]any, required ...string) map[string]any {
		s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
		if len(required) > 0 {
			s["required"] = required
		}
		return s
	}
	str := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	return []map[string]any{
		{
			"name":        "accept_event",
			"description": "Propose an event to Revati, optionally with a recommended action. Revati accepts it durably and notifies the right people. An action is NEVER run on your say-so: a person must approve it first. Safe to retry with the same idempotency_key.",
			"inputSchema": obj(map[string]any{
				"type":     str("Event type, e.g. irrigation.required. Must match a policy to be notified."),
				"severity": map[string]any{"type": "string", "enum": []string{"info", "warning", "high", "critical"}, "description": "How urgent it is."},
				"summary":  str("One sentence a person can read to decide."),
				"data":     map[string]any{"type": "object", "description": "Structured facts about the event (max 64 KB). Must satisfy the policy's schema if it has one."},
				"recommended_action": obj(map[string]any{
					"target":  str("Action Gateway target name, as configured in Revati."),
					"command": str("Command the gateway should run, e.g. irrigation.start."),
					"payload": map[string]any{"type": "object"},
				}, "target", "command"),
				"idempotency_key": str("A stable key for this occurrence so a retry never creates a second event. Strongly recommended."),
			}, "type"),
		},
		{
			"name":        "get_event_status",
			"description": "Show what happened to an event: its state, who approved, the actions that ran and whether their outcome was verified, and the latest timeline entries.",
			"inputSchema": obj(map[string]any{"event_id": str("The event id returned by accept_event.")}, "event_id"),
		},
		{
			"name":        "list_pending_approvals",
			"description": "List events that carry a recommended action and are still waiting for a person (not yet approved, run or finished). Read-only; you cannot approve them.",
			"inputSchema": obj(map[string]any{"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": maxListLimit}}),
		},
		{
			"name":        "list_events",
			"description": "List recent events, newest first, optionally only those in one state.",
			"inputSchema": obj(map[string]any{
				"state": str("e.g. awaiting_ack, acknowledged, verified, failed."),
				"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": maxListLimit},
			}),
		},
	}
}

type toolResult struct {
	Content []map[string]any `json:"content"`
	IsError bool             `json:"isError,omitempty"`
}

func text(v any, isErr bool) toolResult {
	b, _ := json.MarshalIndent(v, "", "  ")
	return toolResult{Content: []map[string]any{{"type": "text", "text": string(b)}}, IsError: isErr}
}

func problem(msg string) toolResult { return text(map[string]any{"error": msg}, true) }

// wrapUntrusted labels event-derived content so the reader knows what it is.
func wrapUntrusted(v any) map[string]any {
	return map[string]any{"notice": untrustedNote, "event_content": v}
}

func (s *Server) callTool(ctx context.Context, name string, raw json.RawMessage) (toolResult, bool) {
	args := map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return problem("arguments must be a JSON object"), true
		}
	}
	switch name {
	case "accept_event":
		return s.acceptEvent(ctx, args), true
	case "get_event_status":
		return s.eventStatus(ctx, args), true
	case "list_pending_approvals":
		return s.listEvents(ctx, args, true), true
	case "list_events":
		return s.listEvents(ctx, args, false), true
	}
	return toolResult{}, false
}

func argString(a map[string]any, k string) string { v, _ := a[k].(string); return strings.TrimSpace(v) }

func argLimit(a map[string]any) int {
	n := 20
	if f, ok := a["limit"].(float64); ok && f >= 1 {
		n = int(f)
	}
	return min(n, maxListLimit)
}

func (s *Server) acceptEvent(ctx context.Context, a map[string]any) toolResult {
	typ := argString(a, "type")
	if typ == "" {
		return problem("type is required")
	}
	sev := strings.ToLower(argString(a, "severity"))
	switch sev {
	case "", "info", "warning", "high", "critical":
	default:
		return problem("severity must be info, warning, high or critical")
	}
	data := map[string]any{}
	if d, ok := a["data"].(map[string]any); ok {
		for k, v := range d {
			data[k] = v
		}
	} else if a["data"] != nil {
		return problem("data must be an object")
	}
	if sum := argString(a, "summary"); sum != "" {
		data["body"] = sum
	}
	if ra, ok := a["recommended_action"].(map[string]any); ok {
		if argString(ra, "target") == "" || argString(ra, "command") == "" {
			return problem("recommended_action needs a target and a command")
		}
		data["recommended_action"] = ra
	} else if a["recommended_action"] != nil {
		return problem("recommended_action must be an object")
	}
	if b, _ := json.Marshal(data); len(b) > maxDataBytes {
		return problem(fmt.Sprintf("event data is larger than %d KB", maxDataBytes>>10))
	}
	src := "agent"
	if s.Name != "" {
		src = "agent:" + s.Name
	}
	res, err := s.B.Accept(ctx, revati.Event{Type: typ, Severity: sev, Source: src, IdempotencyKey: argString(a, "idempotency_key"), Data: data})
	if err != nil {
		return problem(errText(err))
	}
	note := "Proposed. Revati will notify the people the policy names."
	if _, has := data["recommended_action"]; has {
		note += " The action will not run unless a person approves it."
	}
	if !res.Created {
		note = "This idempotency_key was already used: nothing new was created."
	}
	return text(map[string]any{"event_id": res.Event.ID, "state": res.Event.State, "created": res.Created, "note": note}, false)
}

func (s *Server) eventStatus(ctx context.Context, a map[string]any) toolResult {
	id := argString(a, "event_id")
	if id == "" {
		return problem("event_id is required")
	}
	d, err := s.B.Event(ctx, id)
	if err != nil {
		return problem(errText(err))
	}
	pick := func(rows []map[string]any, keys ...string) []map[string]any {
		out := make([]map[string]any, 0, len(rows))
		for _, r := range rows {
			o := map[string]any{}
			for _, k := range keys {
				if v, ok := r[k]; ok {
					o[k] = v
				}
			}
			out = append(out, o)
		}
		return out
	}
	tl := d.Timeline
	if len(tl) > 10 {
		tl = tl[len(tl)-10:]
	}
	return text(wrapUntrusted(map[string]any{
		"event_id": d.Event.ID, "type": d.Event.Type, "severity": d.Event.Severity, "state": d.Event.State,
		"approvals":     pick(d.Approvals, "actor", "created_at"),
		"actions":       pick(d.Actions, "command", "target", "state", "error"),
		"verifications": pick(d.Verifications, "state", "verifier", "observed_at"),
		"timeline":      pick(tl, "at", "kind", "state", "actor", "message"),
	}), false)
}

// waiting is true for an event that is still in front of a person: it has a recommended action
// and has neither run it nor finished.
func waiting(e revati.Event) bool {
	if _, has := e.Data["recommended_action"]; !has {
		return false
	}
	switch e.State {
	case "accepted", "notifying", "awaiting_ack", "acknowledged", "awaiting_decision":
		return true
	}
	return false
}

func (s *Server) listEvents(ctx context.Context, a map[string]any, pendingOnly bool) toolResult {
	limit := argLimit(a)
	fetch := limit
	if pendingOnly {
		fetch = maxListLimit * 4 // most recent events are not all waiting; look further back
	}
	evs, err := s.B.Events(ctx, fetch)
	if err != nil {
		return problem(errText(err))
	}
	want := strings.ToLower(argString(a, "state"))
	rows := []map[string]any{}
	for _, e := range evs {
		if pendingOnly && !waiting(e) {
			continue
		}
		if want != "" && e.State != want {
			continue
		}
		row := map[string]any{"event_id": e.ID, "type": e.Type, "severity": e.Severity, "state": e.State, "source": e.Source}
		if ra, ok := e.Data["recommended_action"].(map[string]any); ok {
			row["recommended_action"] = map[string]any{"target": ra["target"], "command": ra["command"]}
		}
		rows = append(rows, row)
		if len(rows) >= limit {
			break
		}
	}
	return text(wrapUntrusted(map[string]any{"count": len(rows), "events": rows}), false)
}
