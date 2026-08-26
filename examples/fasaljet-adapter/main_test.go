// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIdempotentActions(t *testing.T) {
	s := newStub()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/actions", s.actions)
	mux.HandleFunc("GET /v1/commands", s.listCommands)
	mux.HandleFunc("GET /v1/telemetry/{zone}", s.telemetry)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	body := []byte(`{"action_id":"a1","event_id":"e1","command":"irrigation.start","payload":{"zone":"A4"}}`)
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/actions", bytes.NewReader(body))
	req.Header.Set("Idempotency-Key", "key-1")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("status %d", resp.StatusCode)
	}
	var first result
	_ = json.NewDecoder(resp.Body).Decode(&first)

	req2, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/actions", bytes.NewReader(body))
	req2.Header.Set("Idempotency-Key", "key-1")
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.Header.Get("X-Idempotent-Replay") != "true" {
		t.Fatal("expected replay header")
	}
	var second result
	_ = json.NewDecoder(resp2.Body).Decode(&second)
	if first.ProviderID != second.ProviderID {
		t.Fatalf("provider mismatch %s vs %s", first.ProviderID, second.ProviderID)
	}

	creq, _ := http.NewRequest(http.MethodGet, srv.URL+"/v1/commands", nil)
	cresp, err := http.DefaultClient.Do(creq)
	if err != nil {
		t.Fatal(err)
	}
	defer cresp.Body.Close()
	var listed struct {
		Count int `json:"count"`
	}
	_ = json.NewDecoder(cresp.Body).Decode(&listed)
	if listed.Count != 1 {
		t.Fatalf("want 1 command recorded, got %d", listed.Count)
	}

	tresp, err := http.Get(srv.URL + "/v1/telemetry/A4")
	if err != nil {
		t.Fatal(err)
	}
	defer tresp.Body.Close()
	var tel map[string]any
	_ = json.NewDecoder(tresp.Body).Decode(&tel)
	if tel["state"] != "irrigating" {
		t.Fatalf("telemetry %#v", tel)
	}
}

func TestMissingIdempotencyKey(t *testing.T) {
	s := newStub()
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/actions", s.actions)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	resp, err := http.Post(srv.URL+"/v1/actions", "application/json", bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400 got %d", resp.StatusCode)
	}
}
