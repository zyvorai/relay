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

func newKey(id, tenant string, created time.Time) domain.APIKey {
	return domain.APIKey{ID: id, TenantID: tenant, Name: "k-" + id, Role: "operator", SecretHash: "h", CreatedAt: created}
}

func TestAPIKeyLifecycle(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()

	if err := st.CreateAPIKey(ctx, newKey("aaaa0001", "t1", now)); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateAPIKey(ctx, newKey("aaaa0001", "t1", now)); !errors.Is(err, store.ErrConflict) {
		t.Fatalf("duplicate id: got %v, want ErrConflict", err)
	}
	if _, err := st.GetAPIKey(ctx, "nope0000"); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("unknown id: got %v, want ErrNotFound", err)
	}

	if err := st.TouchAPIKey(ctx, "aaaa0001", now); err != nil {
		t.Fatal(err)
	}
	got, _ := st.GetAPIKey(ctx, "aaaa0001")
	if got.LastUsedAt == nil || !got.LastUsedAt.Equal(now) {
		t.Fatalf("last used not recorded: %+v", got.LastUsedAt)
	}

	if err := st.RevokeAPIKey(ctx, "t1", "aaaa0001", now); err != nil {
		t.Fatal(err)
	}
	got, _ = st.GetAPIKey(ctx, "aaaa0001")
	if got.RevokedAt == nil || got.Usable(now) {
		t.Fatal("revoked key must not be usable")
	}
	// Revoking again is idempotent and keeps the first timestamp.
	later := now.Add(time.Hour)
	if err := st.RevokeAPIKey(ctx, "t1", "aaaa0001", later); err != nil {
		t.Fatal(err)
	}
	got, _ = st.GetAPIKey(ctx, "aaaa0001")
	if !got.RevokedAt.Equal(now) {
		t.Fatalf("second revoke moved the timestamp: %v", got.RevokedAt)
	}
}

func TestAPIKeyTenantIsolation(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = st.CreateAPIKey(ctx, newKey("aaaa0001", "t1", now))
	_ = st.CreateAPIKey(ctx, newKey("bbbb0002", "t2", now.Add(time.Second)))

	if err := st.RevokeAPIKey(ctx, "t2", "aaaa0001", now); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("revoking another tenant's key: got %v, want ErrNotFound", err)
	}
	if got, _ := st.GetAPIKey(ctx, "aaaa0001"); got.RevokedAt != nil {
		t.Fatal("cross-tenant revoke must not take effect")
	}
	if l, _ := st.ListAPIKeys(ctx, "t1"); len(l) != 1 || l[0].ID != "aaaa0001" {
		t.Fatalf("t1 list: %+v", l)
	}
}

func TestAPIKeyListNewestFirst(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = st.CreateAPIKey(ctx, newKey("aaaa0001", "t1", now))
	_ = st.CreateAPIKey(ctx, newKey("aaaa0002", "t1", now.Add(time.Minute)))
	l, _ := st.ListAPIKeys(ctx, "t1")
	if len(l) != 2 || l[0].ID != "aaaa0002" {
		t.Fatalf("want newest first, got %+v", l)
	}
}

func TestPurgeAndDeleteTenantRemoveAPIKeys(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = st.PutTenant(ctx, domain.Tenant{ID: "t1", Status: "active"})
	_ = st.CreateAPIKey(ctx, newKey("aaaa0001", "t1", now))
	_ = st.CreateAPIKey(ctx, newKey("bbbb0002", "t2", now))

	if err := st.PurgeTenantData(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	if _, err := st.GetAPIKey(ctx, "aaaa0001"); !errors.Is(err, store.ErrNotFound) {
		t.Fatal("purge must delete the tenant's api keys")
	}
	if _, err := st.GetAPIKey(ctx, "bbbb0002"); err != nil {
		t.Fatal("purge must not touch other tenants' keys")
	}
}

func TestAPIKeyUsable(t *testing.T) {
	now := time.Now().UTC()
	past, future := now.Add(-time.Hour), now.Add(time.Hour)
	if !(domain.APIKey{}).Usable(now) {
		t.Fatal("a key with no expiry or revocation is usable")
	}
	if (domain.APIKey{ExpiresAt: &past}).Usable(now) {
		t.Fatal("expired key must not be usable")
	}
	if !(domain.APIKey{ExpiresAt: &future}).Usable(now) {
		t.Fatal("unexpired key must be usable")
	}
	if (domain.APIKey{RevokedAt: &past}).Usable(now) {
		t.Fatal("revoked key must not be usable")
	}
}
