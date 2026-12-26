// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package verify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbeOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"state": "open", "zone": "A4"})
	}))
	defer srv.Close()
	res, err := Probe(context.Background(), srv.Client(), Spec{
		URL: srv.URL, JSONPath: "$.state", Expect: "open",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.MatchedValue != "open" {
		t.Fatalf("got %q", res.MatchedValue)
	}
}

func TestProbeFailStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"err":"down"}`))
	}))
	defer srv.Close()
	if _, err := Probe(context.Background(), srv.Client(), Spec{URL: srv.URL}); err == nil {
		t.Fatal("expected error")
	}
}

func TestProbeExpectContains(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`telemetry ok zone=A4`))
	}))
	defer srv.Close()
	if _, err := Probe(context.Background(), srv.Client(), Spec{URL: srv.URL, Expect: "zone=A4"}); err != nil {
		t.Fatal(err)
	}
	if _, err := Probe(context.Background(), srv.Client(), Spec{URL: srv.URL, Expect: "missing"}); err == nil {
		t.Fatal("expected miss")
	}
}

func TestSpecFromEvent(t *testing.T) {
	s, ok := SpecFromEvent(map[string]any{
		"verification_probe": map[string]any{"url": "http://x", "expect": "ok"},
	}, "")
	if !ok || s.URL != "http://x" || s.Expect != "ok" {
		t.Fatalf("%+v ok=%v", s, ok)
	}
	s, ok = SpecFromEvent(nil, "http://default")
	if !ok || s.URL != "http://default" {
		t.Fatalf("%+v", s)
	}
	if _, ok = SpecFromEvent(nil, ""); ok {
		t.Fatal("expected unset")
	}
}
