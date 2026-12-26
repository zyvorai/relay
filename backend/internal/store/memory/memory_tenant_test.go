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

func TestTenantRegistryAndPurge(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()

	if _, err := st.GetTenant(ctx, "acme"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	if err := st.PutTenant(ctx, domain.Tenant{ID: "acme", Name: "Acme", Status: "active", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutTenant(ctx, domain.Tenant{ID: "beta", Name: "Beta", Status: "active", CreatedAt: now, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}

	list, err := st.ListTenants(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "acme" || list[1].ID != "beta" {
		t.Fatalf("got %#v", list)
	}

	// Seed cross-tenant data to verify purge only touches the target tenant.
	mustPutPolicy := func(tenant, id string) {
		if err := st.PutPolicy(ctx, domain.Policy{ID: id, TenantID: tenant, Name: id, Enabled: true, CreatedAt: now, UpdatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	mustPutPolicy("acme", "pol-acme-1")
	mustPutPolicy("beta", "pol-beta-1")
	if err := st.PutTenantSettings(ctx, domain.TenantSettings{TenantID: "acme", Demo: true, DemoUser: "demo", DemoPassword: "secret"}); err != nil {
		t.Fatal(err)
	}

	if err := st.PurgeTenantData(ctx, "acme"); err != nil {
		t.Fatal(err)
	}

	acmePolicies, err := st.ListPolicies(ctx, "acme")
	if err != nil {
		t.Fatal(err)
	}
	if len(acmePolicies) != 0 {
		t.Fatalf("want acme policies purged, got %#v", acmePolicies)
	}
	if _, err := st.GetTenantSettings(ctx, "acme"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("want acme settings purged")
	}
	betaPolicies, err := st.ListPolicies(ctx, "beta")
	if err != nil {
		t.Fatal(err)
	}
	if len(betaPolicies) != 1 {
		t.Fatalf("beta policies must survive acme's purge, got %#v", betaPolicies)
	}
	if _, err := st.GetTenant(ctx, "acme"); err != nil {
		t.Fatalf("registry row must survive purge, got %v", err)
	}

	if err := st.DeleteTenant(ctx, "beta"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetTenant(ctx, "beta"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("want beta registry row gone after delete")
	}
	betaPolicies, err = st.ListPolicies(ctx, "beta")
	if err != nil {
		t.Fatal(err)
	}
	if len(betaPolicies) != 0 {
		t.Fatalf("want beta policies gone after delete, got %#v", betaPolicies)
	}
	if _, err := st.GetTenant(ctx, "acme"); err != nil {
		t.Fatalf("acme registry row must survive beta's delete, got %v", err)
	}
}
