// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package gateway

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIdempotentReplay(t *testing.T) {
	s := NewServer(NewMemoryStore())
	body := []byte(`{"action_id":"a1","event_id":"e1","command":"irrigation.start","payload":{"zone":"A4"}}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/actions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "irrigation/farm-184/A4/e1")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d", rr.Code)
	}
	var first Result
	_ = json.Unmarshal(rr.Body.Bytes(), &first)
	if first.State != "executed" || first.ProviderID == "" {
		t.Fatalf("bad first result %#v", first)
	}

	req2 := httptest.NewRequest(http.MethodPost, "/v1/actions", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Idempotency-Key", "irrigation/farm-184/A4/e1")
	rr2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr2, req2)
	if rr2.Header().Get("X-Idempotent-Replay") != "true" {
		t.Fatal("expected idempotent replay header")
	}
	var second Result
	_ = json.Unmarshal(rr2.Body.Bytes(), &second)
	if second.ProviderID != first.ProviderID {
		t.Fatalf("replay changed provider id %s vs %s", second.ProviderID, first.ProviderID)
	}
}

func TestMissingIdempotencyKeyRejected(t *testing.T) {
	s := NewServer(NewMemoryStore())
	req := httptest.NewRequest(http.MethodPost, "/v1/actions", bytes.NewReader([]byte(`{}`)))
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", rr.Code)
	}
}

func TestDryRunNeverExecutesOrReservesAKey(t *testing.T) {
	store := NewMemoryStore()
	s := NewServer(store)
	body := []byte(`{"action_id":"a1","command":"irrigation.start","payload":{"zone":"A4"}}`)

	req := httptest.NewRequest(http.MethodPost, "/v1/actions/dry-run", bytes.NewReader(body))
	req.Header.Set("Idempotency-Key", "k1")
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("status %d", rr.Code)
	}
	var out struct {
		DryRun       bool             `json:"dry_run"`
		WouldExecute bool             `json:"would_execute"`
		Affected     []map[string]any `json:"affected"`
	}
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	if !out.DryRun || !out.WouldExecute || len(out.Affected) != 1 || out.Affected[0]["kind"] != "zone" || out.Affected[0]["id"] != "A4" {
		t.Fatalf("response: %s", rr.Body.String())
	}
	if _, found, _ := store.Get("k1"); found {
		t.Fatal("a dry run must not reserve the idempotency key")
	}

	// A real request with the same key afterwards still executes for the first time.
	real := httptest.NewRequest(http.MethodPost, "/v1/actions", bytes.NewReader(body))
	real.Header.Set("Idempotency-Key", "k1")
	rr2 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr2, real)
	if rr2.Header().Get("X-Idempotent-Replay") == "true" {
		t.Fatal("the real request was treated as a replay of the dry run")
	}

	// And now a dry run warns that the key already ran.
	again := httptest.NewRequest(http.MethodPost, "/v1/actions/dry-run", bytes.NewReader(body))
	again.Header.Set("Idempotency-Key", "k1")
	rr3 := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr3, again)
	if !bytes.Contains(rr3.Body.Bytes(), []byte("already executed")) {
		t.Fatalf("expected a replay warning: %s", rr3.Body.String())
	}
}

func TestDryRunWithoutACommandSaysNothingWouldRun(t *testing.T) {
	rr := httptest.NewRecorder()
	NewServer(NewMemoryStore()).Handler().ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/v1/actions/dry-run", bytes.NewReader([]byte(`{}`))))
	var out map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &out)
	if out["would_execute"] != false || out["dry_run"] != true {
		t.Fatalf("got %v", out)
	}
}
