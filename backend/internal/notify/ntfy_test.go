// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zyvorai/relay/backend/internal/domain"
)

func TestNtfyProvider(t *testing.T) {
	var gotTitle, gotBody, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotTitle = r.Header.Get("Title")
		raw, _ := io.ReadAll(r.Body)
		gotBody = string(raw)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	p := NewNtfy("t", srv.URL)
	p.Client = srv.Client()
	r, err := p.Send(context.Background(), domain.NotificationAttempt{
		TenantID: "t", Recipient: "farm-alerts", IdempotencyKey: "k1",
		Variables: map[string]string{"title": "Irrigate", "body": "Zone A4"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.State != "accepted_by_provider" {
		t.Fatalf("%+v", r)
	}
	if gotPath != "/farm-alerts" || gotTitle != "Irrigate" || gotBody != "Zone A4" {
		t.Fatalf("path=%s title=%s body=%q", gotPath, gotTitle, gotBody)
	}
}

func TestNtfyUnconfigured(t *testing.T) {
	p := &NtfyProvider{}
	if _, err := p.Send(context.Background(), domain.NotificationAttempt{}); err == nil {
		t.Fatal("expected error")
	}
}
