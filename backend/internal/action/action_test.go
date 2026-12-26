// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package action

import (
	"context"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"testing"
)

func TestMockExecutorEffectivelyOnce(t *testing.T) {
	m := NewMock()
	a := domain.ActionIntent{ID: "a1", IdempotencyKey: "same", Target: "controller", Command: "start"}
	r1, e1 := m.Execute(context.Background(), a)
	r2, e2 := m.Execute(context.Background(), a)
	if e1 != nil || e2 != nil {
		t.Fatal(e1, e2)
	}
	if r1.ProviderID != r2.ProviderID {
		t.Fatalf("expected cached result, got %s %s", r1.ProviderID, r2.ProviderID)
	}
	if len(m.Seen) != 1 {
		t.Fatalf("expected one side effect, got %d", len(m.Seen))
	}
}
func TestIdempotentWrapper(t *testing.T) {
	base := NewMock()
	g := NewIdempotent(base)
	a := domain.ActionIntent{ID: "a2", IdempotencyKey: "persist-me", Target: "c", Command: "start"}
	r1, e1 := g.Execute(context.Background(), a)
	r2, e2 := g.Execute(context.Background(), a)
	if e1 != nil || e2 != nil {
		t.Fatal(e1, e2)
	}
	if r1.ProviderID != r2.ProviderID || len(base.Seen) != 1 {
		t.Fatal("wrapper did not suppress duplicate")
	}
}
