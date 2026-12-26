// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

func TestScenarioCRUD(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()

	if _, err := st.GetScenario(ctx, "t", "missing"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	sc := domain.Scenario{
		ID: "custom-1", TenantID: "t", Label: "Custom scenario", Type: "hvac.filter.dirty",
		Severity: "high", Source: "console", SampleData: map[string]any{"foo": "bar"},
		Enabled: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.PutScenario(ctx, sc); err != nil {
		t.Fatal(err)
	}

	got, err := st.GetScenario(ctx, "t", "custom-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Label != "Custom scenario" || got.Type != "hvac.filter.dirty" || got.SampleData["foo"] != "bar" {
		t.Fatalf("got %#v", got)
	}

	// Tenant isolation.
	if _, err := st.GetScenario(ctx, "other-tenant", "custom-1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound for other tenant, got %v", err)
	}

	list, err := st.ListScenarios(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != "custom-1" {
		t.Fatalf("got %#v", list)
	}

	if err := st.DeleteScenario(ctx, "t", "custom-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetScenario(ctx, "t", "custom-1"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound after delete, got %v", err)
	}
}
