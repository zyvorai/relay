// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/ratelimit"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

type keyEnv struct {
	t       *testing.T
	srv     *Server
	handler http.Handler
	st      *memory.Store
	admin   string // JWT for an admin of t1
}

// newKeyEnv builds a server with the default (production) rate limits.
func newKeyEnv(t *testing.T) *keyEnv { return newKeyEnvLimit(t, 0) }

// newKeyEnvLimit is newKeyEnv with the export limit raised to exportPerMin (0 keeps the default).
func newKeyEnvLimit(t *testing.T, exportPerMin int) *keyEnv {
	t.Helper()
	st := memory.New()
	svc := service.New(st, notify.NewRouter(notify.NewMock("fcm")), bus.MockPublisher{}, action.NewMock(), "events")
	srv := New(config.Config{JWTSecret: "test-secret", Tenant: "t1"}, svc, nil)
	if exportPerMin > 0 {
		srv.exportLimiter = ratelimit.New(exportPerMin, time.Minute)
	}
	for _, id := range []string{"t1", "t2"} {
		if err := st.PutTenant(t.Context(), domain.Tenant{ID: id, Status: "active"}); err != nil {
			t.Fatal(err)
		}
	}
	admin, _ := srv.Auth.Issue("alice", "t1", "admin", time.Hour)
	return &keyEnv{t: t, srv: srv, handler: srv.Handler(), st: st, admin: admin}
}

func (e *keyEnv) do(method, path, token string, body any) (int, map[string]any) {
	e.t.Helper()
	var rd *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	} else {
		rd = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, rd)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	out := map[string]any{}
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// mint creates a key as the admin and returns its token and id.
func (e *keyEnv) mint(name, role string, days int) (string, string) {
	e.t.Helper()
	code, out := e.do("POST", "/v1/api-keys", e.admin, map[string]any{"name": name, "role": role, "expires_in_days": days})
	if code != 201 {
		e.t.Fatalf("create key: %d %v", code, out)
	}
	return out["key"].(string), out["api_key"].(map[string]any)["id"].(string)
}

func TestAPIKeyAuthenticatesWithItsRole(t *testing.T) {
	e := newKeyEnv(t)
	viewer, _ := e.mint("grafana", "viewer", 0)

	if code, _ := e.do("GET", "/v1/events", viewer, nil); code != 200 {
		t.Fatalf("viewer key GET /v1/events = %d, want 200", code)
	}
	// A viewer key must not be able to write events.
	code, out := e.do("POST", "/v1/events", viewer, map[string]any{"type": "x", "idempotency_key": "k1"})
	if code != 403 {
		t.Fatalf("viewer key POST /v1/events = %d %v, want 403", code, out)
	}
}

func TestOperatorKeyCanAcceptEventsAndCreationIsAudited(t *testing.T) {
	e := newKeyEnv(t)
	op, _ := e.mint("sensor-gw", "operator", 0)
	if code, out := e.do("POST", "/v1/events", op, map[string]any{"type": "irrigation.required", "severity": "high", "idempotency_key": "audit-1"}); code != 202 {
		t.Fatalf("operator key accept = %d %v, want 202", code, out)
	}
	entries, err := e.st.ListAdminAudit(t.Context(), "t1", 10)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, a := range entries {
		if a.Action == "apikey.create" && a.Actor == "alice" {
			found = true
			if _, leaked := a.Details["key"]; leaked {
				t.Fatal("audit details must not contain the secret")
			}
		}
	}
	if !found {
		t.Fatalf("expected an apikey.create audit entry by alice, got %+v", entries)
	}
}

func TestAPIKeyCannotManageKeys(t *testing.T) {
	e := newKeyEnv(t)
	adminKey, id := e.mint("ci-admin", "admin", 0)

	for _, tc := range []struct{ method, path string }{
		{"GET", "/v1/api-keys"}, {"POST", "/v1/api-keys"}, {"DELETE", "/v1/api-keys/" + id},
	} {
		code, _ := e.do(tc.method, tc.path, adminKey, map[string]any{"name": "x", "role": "viewer"})
		if code != 403 {
			t.Errorf("admin-role key %s %s = %d, want 403", tc.method, tc.path, code)
		}
	}
}

func TestAPIKeyRevocationAndExpiry(t *testing.T) {
	e := newKeyEnv(t)
	tok, id := e.mint("temp", "viewer", 0)
	if code, _ := e.do("GET", "/v1/events", tok, nil); code != 200 {
		t.Fatalf("fresh key = %d", code)
	}
	if code, _ := e.do("DELETE", "/v1/api-keys/"+id, e.admin, nil); code != 200 {
		t.Fatalf("revoke = %d", code)
	}
	if code, _ := e.do("GET", "/v1/events", tok, nil); code != 401 {
		t.Fatalf("revoked key = %d, want 401", code)
	}

	// Expired: store a key whose expiry is already in the past.
	tok2, id2, hash2, err := auth.NewAPIKey()
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	if err := e.st.CreateAPIKey(t.Context(), domain.APIKey{ID: id2, TenantID: "t1", Name: "stale", Role: "viewer", SecretHash: hash2, CreatedAt: past.Add(-time.Hour), ExpiresAt: &past}); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.do("GET", "/v1/events", tok2, nil); code != 401 {
		t.Fatalf("expired key = %d, want 401", code)
	}
}

func TestWrongOrUnknownAPIKeysAreRejected(t *testing.T) {
	e := newKeyEnv(t)
	tok, id := e.mint("real", "viewer", 0)
	wrongSecret := tok[:len(tok)-3] + "AAA"
	unknownID := "zrk_deadbeef_" + strings.Repeat("A", 43)
	for name, bad := range map[string]string{"wrong secret": wrongSecret, "unknown id": unknownID, "garbage": "zrk_x", "right id, empty secret": "zrk_" + id + "_"} {
		if code, _ := e.do("GET", "/v1/events", bad, nil); code != 401 {
			t.Errorf("%s = %d, want 401", name, code)
		}
	}
}

func TestAPIKeyIsBoundToItsTenant(t *testing.T) {
	e := newKeyEnv(t)
	tok, id := e.mint("t1-key", "viewer", 0)
	// Suspending (purging) the tenant stops its keys working.
	if err := e.st.PutTenant(t.Context(), domain.Tenant{ID: "t1", Status: "purged"}); err != nil {
		t.Fatal(err)
	}
	if code, _ := e.do("GET", "/v1/events", tok, nil); code != 401 {
		t.Fatalf("key of a purged tenant = %d, want 401", code)
	}
	_ = id

	// A t2 admin cannot see or revoke t1's keys.
	e2 := newKeyEnv(t)
	_, id1 := e2.mint("t1-key", "viewer", 0)
	admin2, _ := e2.srv.Auth.Issue("bob", "t2", "admin", time.Hour)
	code, out := e2.do("GET", "/v1/api-keys", admin2, nil)
	if code != 200 || len(out["items"].([]any)) != 0 {
		t.Fatalf("t2 list = %d %v, want empty", code, out)
	}
	if code, _ := e2.do("DELETE", "/v1/api-keys/"+id1, admin2, nil); code != 404 {
		t.Fatalf("cross-tenant revoke = %d, want 404", code)
	}
}

func TestAPIKeyListNeverExposesSecrets(t *testing.T) {
	e := newKeyEnv(t)
	tok, _ := e.mint("listed", "operator", 30)
	req := httptest.NewRequest("GET", "/v1/api-keys", nil)
	req.Header.Set("Authorization", "Bearer "+e.admin)
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	body := rec.Body.String()
	// The secret is base64url and may itself contain "_", so take it from the parsed key.
	_, secret, err := auth.ParseAPIKey(tok)
	if err != nil || len(secret) < 20 {
		t.Fatalf("could not parse the minted key: %v", err)
	}
	for _, forbidden := range []string{secret, "secret_hash", "SecretHash", tok} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("list response leaked %q: %s", forbidden, body)
		}
	}
	if !strings.Contains(body, `"expires_at"`) || !strings.Contains(body, `"listed"`) {
		t.Fatalf("list response missing metadata: %s", body)
	}
}

func TestCreateAPIKeyValidation(t *testing.T) {
	e := newKeyEnv(t)
	for name, body := range map[string]map[string]any{
		"empty name":         {"name": "  ", "role": "viewer"},
		"long name":          {"name": strings.Repeat("a", 65), "role": "viewer"},
		"super admin role":   {"name": "x", "role": "super_admin"},
		"unknown role":       {"name": "x", "role": "root"},
		"negative expiry":    {"name": "x", "role": "viewer", "expires_in_days": -1},
		"expiry over 10 yrs": {"name": "x", "role": "viewer", "expires_in_days": 4000},
	} {
		if code, _ := e.do("POST", "/v1/api-keys", e.admin, body); code != 400 {
			t.Errorf("%s = %d, want 400", name, code)
		}
	}
	// Non-admins cannot create keys at all.
	op, _ := e.srv.Auth.Issue("carol", "t1", "operator", time.Hour)
	if code, _ := e.do("POST", "/v1/api-keys", op, map[string]any{"name": "x", "role": "viewer"}); code != 403 {
		t.Errorf("operator create = %d, want 403", code)
	}
}

func TestActiveAPIKeyLimit(t *testing.T) {
	e := newKeyEnv(t)
	for i := 0; i < maxActiveAPIKeys; i++ {
		e.mint("k", "viewer", 0)
	}
	if code, _ := e.do("POST", "/v1/api-keys", e.admin, map[string]any{"name": "one-too-many", "role": "viewer"}); code != 409 {
		t.Fatalf("over the limit = %d, want 409", code)
	}
}

func TestAPIKeyLastUsedIsRecorded(t *testing.T) {
	e := newKeyEnv(t)
	tok, id := e.mint("tracked", "viewer", 0)
	if k, _ := e.st.GetAPIKey(t.Context(), id); k.LastUsedAt != nil {
		t.Fatal("a never-used key must have no last_used_at")
	}
	if code, _ := e.do("GET", "/v1/events", tok, nil); code != 200 {
		t.Fatal("use failed")
	}
	if k, _ := e.st.GetAPIKey(t.Context(), id); k.LastUsedAt == nil {
		t.Fatal("last_used_at must be set after use")
	}
}
