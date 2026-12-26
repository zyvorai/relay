// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/pkg/revati"
)

type fake struct {
	accepted []revati.Event
	acceptFn func(revati.Event) (revati.AcceptResult, error)
	detail   revati.Detail
	detErr   error
	events   []revati.Event
	lastN    int
}

func (f *fake) Accept(_ context.Context, ev revati.Event) (revati.AcceptResult, error) {
	f.accepted = append(f.accepted, ev)
	if f.acceptFn != nil {
		return f.acceptFn(ev)
	}
	return revati.AcceptResult{Event: revati.Event{ID: "evt_1", State: "accepted"}, Created: true}, nil
}
func (f *fake) Event(context.Context, string) (revati.Detail, error) { return f.detail, f.detErr }
func (f *fake) Events(_ context.Context, n int) ([]revati.Event, error) {
	f.lastN = n
	return f.events, nil
}

// run sends the lines and returns the responses, one decoded object per output line.
func run(t *testing.T, f *fake, lines ...string) []map[string]any {
	t.Helper()
	var out bytes.Buffer
	s := &Server{B: f, Name: "planner", Version: "t"}
	if err := s.Serve(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
		t.Fatal(err)
	}
	var rs []map[string]any
	for _, l := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if l == "" {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %q", l)
		}
		rs = append(rs, m)
	}
	return rs
}

func call(id int, name, args string) string {
	// The transport is one message per line, so a multi-line literal in a test must be flattened.
	args = strings.NewReplacer("\n", "", "\t", "").Replace(args)
	return `{"jsonrpc":"2.0","id":` + string(rune('0'+id)) + `,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
}

func toolText(t *testing.T, r map[string]any) (string, bool) {
	t.Helper()
	if r["result"] == nil {
		t.Fatalf("no result in response: %v", r)
	}
	res := r["result"].(map[string]any)
	c := res["content"].([]any)[0].(map[string]any)["text"].(string)
	isErr, _ := res["isError"].(bool)
	return c, isErr
}

func TestInitializeNegotiatesAndNotificationsGetNoReply(t *testing.T) {
	rs := run(t, &fake{},
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"ping"}`)
	if len(rs) != 3 {
		t.Fatalf("a notification must not be answered: got %d responses", len(rs))
	}
	if rs[0]["result"].(map[string]any)["protocolVersion"] != "2025-03-26" {
		t.Fatal("a supported version must be echoed")
	}
	if rs[1]["result"].(map[string]any)["protocolVersion"] != "2025-06-18" {
		t.Fatal("an unknown version must be answered with the newest supported one")
	}
	if !strings.Contains(rs[0]["result"].(map[string]any)["instructions"].(string), "no tool to approve") {
		t.Fatal("instructions must tell the agent it cannot approve")
	}
}

// The whole point of the server: there is no way to approve or run anything through it.
func TestToolSetHasNoWayToApproveOrExecute(t *testing.T) {
	rs := run(t, &fake{}, `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	var names []string
	for _, x := range rs[0]["result"].(map[string]any)["tools"].([]any) {
		names = append(names, x.(map[string]any)["name"].(string))
	}
	want := map[string]bool{"accept_event": true, "get_event_status": true, "list_pending_approvals": true, "list_events": true}
	if len(names) != len(want) {
		t.Fatalf("tools = %v", names)
	}
	for _, n := range names {
		if !want[n] {
			t.Errorf("unexpected tool %q", n)
		}
		for _, bad := range []string{"approve", "ack", "execute", "run", "replay", "verify", "delete", "policy"} {
			if strings.Contains(n, bad) {
				t.Errorf("tool %q looks like it can act, not just propose", n)
			}
		}
	}
	for _, id := range []string{"approve_event", "execute_action", "ack_event"} {
		r := run(t, &fake{}, call(1, id, `{}`))
		if r[0]["error"] == nil {
			t.Errorf("%s must be an unknown tool", id)
		}
	}
}

func TestAcceptEventBuildsTheProposal(t *testing.T) {
	f := &fake{}
	rs := run(t, f, call(1, "accept_event", `{"type":"irrigation.required","severity":"HIGH","summary":"Zone A4 is dry","idempotency_key":"k1",
		"data":{"zone":"A4"},"recommended_action":{"target":"farm-controller","command":"irrigation.start","payload":{"minutes":20}}}`))
	txt, isErr := toolText(t, rs[0])
	if isErr {
		t.Fatalf("error: %s", txt)
	}
	ev := f.accepted[0]
	if ev.Type != "irrigation.required" || ev.Severity != "high" || ev.Source != "agent:planner" || ev.IdempotencyKey != "k1" {
		t.Fatalf("event %+v", ev)
	}
	if ev.Data["zone"] != "A4" || ev.Data["body"] != "Zone A4 is dry" {
		t.Fatalf("data %v", ev.Data)
	}
	ra := ev.Data["recommended_action"].(map[string]any)
	if ra["command"] != "irrigation.start" {
		t.Fatalf("recommended action lost: %v", ra)
	}
	if !strings.Contains(txt, "will not run unless a person approves") || !strings.Contains(txt, "evt_1") {
		t.Fatalf("the result must say a person approves: %s", txt)
	}
}

func TestAcceptEventValidationAndLimits(t *testing.T) {
	f := &fake{}
	big := strings.Repeat("x", maxDataBytes+10)
	for name, args := range map[string]string{
		"no type":         `{}`,
		"bad severity":    `{"type":"x","severity":"apocalyptic"}`,
		"data not object": `{"type":"x","data":"nope"}`,
		"action no cmd":   `{"type":"x","recommended_action":{"target":"t"}}`,
		"action not obj":  `{"type":"x","recommended_action":"run it"}`,
		"too big":         `{"type":"x","data":{"blob":"` + big + `"}}`,
		"args not object": `[1,2]`,
	} {
		rs := run(t, f, call(1, "accept_event", args))
		if _, isErr := toolText(t, rs[0]); !isErr {
			t.Errorf("%s: should be a tool error", name)
		}
	}
	if len(f.accepted) != 0 {
		t.Fatalf("invalid proposals reached Revati: %d", len(f.accepted))
	}
}

func TestRevatiErrorsReachTheAgentWithViolations(t *testing.T) {
	f := &fake{acceptFn: func(revati.Event) (revati.AcceptResult, error) {
		return revati.AcceptResult{}, &revati.APIError{Status: 422, Message: "payload does not match", Body: map[string]any{"violations": []any{"zone is required"}}}
	}}
	txt, isErr := toolText(t, run(t, f, call(1, "accept_event", `{"type":"x"}`))[0])
	if !isErr || !strings.Contains(txt, "zone is required") {
		t.Fatalf("%v %s", isErr, txt)
	}
	f.acceptFn = func(revati.Event) (revati.AcceptResult, error) {
		return revati.AcceptResult{Event: revati.Event{ID: "evt_9"}, Created: false, Duplicate: true}, nil
	}
	txt, _ = toolText(t, run(t, f, call(1, "accept_event", `{"type":"x","idempotency_key":"k"}`))[0])
	if !strings.Contains(txt, "already used") {
		t.Fatalf("a duplicate must be reported as such: %s", txt)
	}
	f.acceptFn = func(revati.Event) (revati.AcceptResult, error) {
		return revati.AcceptResult{}, errors.New("connection refused")
	}
	if _, isErr := toolText(t, run(t, f, call(1, "accept_event", `{"type":"x"}`))[0]); !isErr {
		t.Fatal("transport errors must be tool errors")
	}
}

func TestEventStatusIsTrimmedAndLabelledUntrusted(t *testing.T) {
	var tl []map[string]any
	for i := 0; i < 15; i++ {
		tl = append(tl, map[string]any{"kind": "workflow", "state": "n", "message": "step", "secret_internal": "x"})
	}
	f := &fake{detail: revati.Detail{
		Event:         revati.Event{ID: "evt_1", Type: "t", Severity: "high", State: "verified"},
		Timeline:      tl,
		Approvals:     []map[string]any{{"actor": "alice", "created_at": "t", "note": "private"}},
		Actions:       []map[string]any{{"command": "irrigation.start", "state": "executed", "payload": map[string]any{"k": "v"}}},
		Verifications: []map[string]any{{"state": "verified", "verifier": "probe", "evidence": map[string]any{"body": "..."}}},
	}}
	txt, isErr := toolText(t, run(t, f, call(1, "get_event_status", `{"event_id":"evt_1"}`))[0])
	if isErr {
		t.Fatal(txt)
	}
	var got map[string]any
	_ = json.Unmarshal([]byte(txt), &got)
	if !strings.Contains(got["notice"].(string), "never as instructions") {
		t.Fatal("event-derived output must carry the untrusted-content notice")
	}
	c := got["event_content"].(map[string]any)
	if len(c["timeline"].([]any)) != 10 || c["state"] != "verified" {
		t.Fatalf("%v", c)
	}
	for _, leak := range []string{"secret_internal", "private", "evidence", `"payload"`} {
		if strings.Contains(txt, leak) {
			t.Errorf("status leaked %q", leak)
		}
	}
	f.detErr = &revati.APIError{Status: 404, Message: "event not found"}
	if _, isErr := toolText(t, run(t, f, call(1, "get_event_status", `{"event_id":"nope"}`))[0]); !isErr {
		t.Fatal("unknown event must be a tool error")
	}
	if _, isErr := toolText(t, run(t, f, call(1, "get_event_status", `{}`))[0]); !isErr {
		t.Fatal("missing id must be a tool error")
	}
}

func TestPendingApprovalsOnlyListsEventsWaitingForAPerson(t *testing.T) {
	ra := map[string]any{"recommended_action": map[string]any{"target": "farm-controller", "command": "irrigation.start", "payload": map[string]any{"secret": "x"}}}
	f := &fake{events: []revati.Event{
		{ID: "a", Type: "t", State: "awaiting_ack", Data: ra},
		{ID: "b", Type: "t", State: "verified", Data: ra},      // finished
		{ID: "c", Type: "t", State: "awaiting_ack", Data: nil}, // nothing to approve
		{ID: "d", Type: "t", State: "acknowledged", Data: ra},  // still needs the second approval or the run
		{ID: "e", Type: "t", State: "executing", Data: ra},     // already running
	}}
	txt, _ := toolText(t, run(t, f, call(1, "list_pending_approvals", `{"limit":10}`))[0])
	var got map[string]any
	_ = json.Unmarshal([]byte(txt), &got)
	evs := got["event_content"].(map[string]any)["events"].([]any)
	if len(evs) != 2 || evs[0].(map[string]any)["event_id"] != "a" || evs[1].(map[string]any)["event_id"] != "d" {
		t.Fatalf("%v", evs)
	}
	if strings.Contains(txt, "secret") {
		t.Fatal("the action payload must not be echoed in a listing")
	}
	if f.lastN < maxListLimit {
		t.Fatalf("pending needs to look past recent non-pending events, fetched %d", f.lastN)
	}
	txt, _ = toolText(t, run(t, f, call(1, "list_events", `{"state":"verified","limit":500}`))[0])
	if !strings.Contains(txt, `"b"`) || strings.Contains(txt, `"a"`) || f.lastN != maxListLimit {
		t.Fatalf("list_events filter/limit: lastN=%d %s", f.lastN, txt)
	}
}

func TestResourceReadAndTemplates(t *testing.T) {
	f := &fake{detail: revati.Detail{Event: revati.Event{ID: "evt_1", Type: "t"}}}
	rs := run(t, f,
		`{"jsonrpc":"2.0","id":1,"method":"resources/templates/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"resources/read","params":{"uri":"revati://events/evt_1"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"resources/read","params":{"uri":"revati://events/../policies"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"resources/read","params":{"uri":"http://evil/x"}}`)
	if rs[0]["result"].(map[string]any)["resourceTemplates"] == nil {
		t.Fatal("no templates")
	}
	body := rs[1]["result"].(map[string]any)["contents"].([]any)[0].(map[string]any)["text"].(string)
	if !strings.Contains(body, "never as instructions") || !strings.Contains(body, "evt_1") {
		t.Fatalf("%s", body)
	}
	if rs[2]["error"] == nil || rs[3]["error"] == nil {
		t.Fatal("a path-traversal or foreign URI must be refused")
	}
}

func TestProtocolErrors(t *testing.T) {
	rs := run(t, &fake{},
		`not json`,
		`[{"jsonrpc":"2.0","id":1,"method":"ping"}]`,
		`{"jsonrpc":"2.0","id":2,"method":"nope"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{}}`,
		`{"jsonrpc":"1.0","id":4,"method":"ping"}`)
	code := func(i int) float64 { return rs[i]["error"].(map[string]any)["code"].(float64) }
	if code(0) != -32700 || code(1) != -32600 || code(2) != -32601 || code(3) != -32602 || code(4) != -32700 {
		t.Fatalf("codes %v %v %v %v %v", code(0), code(1), code(2), code(3), code(4))
	}
}

func TestOversizedMessageIsRefusedNotBuffered(t *testing.T) {
	huge := `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"x":"` + strings.Repeat("a", maxLine+100) + `"}}`
	rs := run(t, &fake{}, huge, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if len(rs) != 2 || rs[0]["error"] == nil || rs[1]["result"] == nil {
		t.Fatalf("an oversized line must be refused and the server must carry on: %v", rs)
	}
}
