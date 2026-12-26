// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestMapAlertCriticalFiring(t *testing.T) {
	ev := mapAlert(amAlert{
		Status: "firing",
		Labels: map[string]string{"alertname": "HighSoilDryness", "severity": "critical"},
		Annotations: map[string]string{"summary": "Zone A4 dry"},
		Fingerprint: "abc123",
	}, "firing")
	if ev.Type != "alert.HighSoilDryness" || ev.Severity != "critical" {
		t.Fatalf("%+v", ev)
	}
	if ev.IdempotencyKey != "am/abc123/firing" {
		t.Fatalf("key %s", ev.IdempotencyKey)
	}
}

func TestMapAlertResolvedInfo(t *testing.T) {
	ev := mapAlert(amAlert{
		Status: "resolved",
		Labels: map[string]string{"alertname": "DiskFull"},
		Fingerprint: "x",
	}, "resolved")
	if ev.Severity != "info" {
		t.Fatalf("%+v", ev)
	}
}

func TestWebhookPostsToRevati(t *testing.T) {
	var got revatiEvent
	revati := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/events" {
			t.Fatalf("path %s", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"duplicate":false}`))
	}))
	t.Cleanup(revati.Close)
	t.Setenv("REVATI_BASE_URL", revati.URL)
	t.Setenv("REVATI_TOKEN", "tok")

	body := amPayload{
		Status: "firing",
		Alerts: []amAlert{{
			Status: "firing", Labels: map[string]string{"alertname": "PumpDown", "severity": "high"},
			Annotations: map[string]string{"summary": "pump offline"}, Fingerprint: "fp1", StartsAt: time.Now(),
		}},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(b))
	rr := httptest.NewRecorder()
	handleWebhook(rr, req)
	if rr.Code != 200 {
		t.Fatalf("code %d body %s", rr.Code, rr.Body.String())
	}
	if got.Type != "alert.PumpDown" || got.Severity != "high" {
		t.Fatalf("%+v", got)
	}
}

func TestMapAlertRefiringGetsNewKey(t *testing.T) {
	a := amAlert{Status: "firing", Labels: map[string]string{"alertname": "X"}, Fingerprint: "fp",
		StartsAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	b := a
	b.StartsAt = a.StartsAt.Add(time.Hour)
	if mapAlert(a, "firing").IdempotencyKey == mapAlert(b, "firing").IdempotencyKey {
		t.Fatal("re-fired alert must not reuse the idempotency key")
	}
	if mapAlert(a, "firing").IdempotencyKey != mapAlert(a, "firing").IdempotencyKey {
		t.Fatal("same episode must keep a stable key")
	}
}
