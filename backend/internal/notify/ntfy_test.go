// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package notify

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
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

func TestAckLinksAppearAsEachChannelRendersThem(t *testing.T) {
	const page, post = "https://revati.test/r/ack?t=abc.def", "https://revati.test/v1/reply/ack?t=abc.def"
	vars := map[string]string{"title": "Pump", "body": "pump.fault at site-a", "ack_url": page, "ack_post_url": post}

	var ntfyActions string
	ns := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { ntfyActions = r.Header.Get("Actions") }))
	defer ns.Close()
	n := NewNtfy("t", ns.URL)
	n.Client = ns.Client()
	if _, err := n.Send(context.Background(), domain.NotificationAttempt{TenantID: "t", Recipient: "x", Variables: vars}); err != nil {
		t.Fatal(err)
	}
	if want := "http, Acknowledge, " + post + ", method=POST, clear=true"; ntfyActions != want {
		t.Fatalf("ntfy Actions = %q", ntfyActions)
	}

	var slackBody string
	ss := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		slackBody = string(b)
	}))
	defer ss.Close()
	sl := NewSlack("t", ss.URL)
	sl.Client = ss.Client()
	if _, err := sl.Send(context.Background(), domain.NotificationAttempt{TenantID: "t", Variables: vars}); err != nil {
		t.Fatal(err)
	}
	// The Slack button is a link (opens the confirm page), never a callback that acts on its own.
	if !strings.Contains(slackBody, `"type":"button"`) || !strings.Contains(slackBody, `"url":"`+page+`"`) {
		t.Fatalf("slack payload lacks the link button: %s", slackBody)
	}

	// Without links nothing extra is added.
	ntfyActions = "unset"
	if _, err := n.Send(context.Background(), domain.NotificationAttempt{TenantID: "t", Recipient: "x", Variables: map[string]string{"body": "b"}}); err != nil {
		t.Fatal(err)
	}
	if ntfyActions != "" {
		t.Fatalf("ntfy Actions = %q without links", ntfyActions)
	}
}
