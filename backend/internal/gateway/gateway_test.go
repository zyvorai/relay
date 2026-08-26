// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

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
