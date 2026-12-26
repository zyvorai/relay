// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package tools

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/zyvorai/zyvor-revati/agentops/internal/policy"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
)

func TestExternalToolApprovalAndExecute(t *testing.T) {
	s, _ := state.New("")
	r := New(s, policy.Engine{AutonomyLevel: 1})
	called := false
	r.Register(Tool{Name: "x", Description: "x", Risk: "external", Toolset: "actions", Parameters: objectProps(map[string]interface{}{}), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		called = true
		return map[string]bool{"ok": true}, nil
	}})
	res, err := r.Execute(context.Background(), "x", json.RawMessage(`{"a":1}`), map[string]bool{"actions": true})
	if err != nil {
		t.Fatal(err)
	}
	m := res.(map[string]interface{})
	id, _ := m["approval_id"].(string)
	if id == "" || called {
		t.Fatalf("expected pending approval without execution")
	}
	if _, err := s.SetApprovalStatus(id, "approved"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ExecuteApproved(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatalf("expected approved tool execution")
	}
}
