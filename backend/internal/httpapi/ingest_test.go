// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"fmt"
	"testing"
)

func amAlerts(n int) map[string]any {
	var alerts []map[string]any
	for i := 0; i < n; i++ {
		alerts = append(alerts, map[string]any{
			"status": "firing", "fingerprint": fmt.Sprintf("fp%d", i),
			"labels":      map[string]string{"alertname": "HighTemp", "severity": "critical"},
			"annotations": map[string]string{"summary": "hot"}, "startsAt": "2026-11-04T10:00:00Z",
		})
	}
	return map[string]any{"status": "firing", "alerts": alerts}
}

func TestIngestAlertmanagerAcceptsThenDedupes(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("POST", "/v1/ingest/alertmanager", e.admin, amAlerts(3))
	if code != 200 || out["accepted"].(float64) != 3 {
		t.Fatalf("first: %d %v", code, out)
	}
	// Alertmanager retries the whole batch; nothing may be duplicated.
	code, out = e.do("POST", "/v1/ingest/alertmanager", e.admin, amAlerts(3))
	if code != 200 || out["accepted"].(float64) != 0 || out["duplicates"].(float64) != 3 {
		t.Fatalf("retry: %d %v", code, out)
	}
	evs, _ := e.st.ListEvents(t.Context(), "t1", 50)
	if len(evs) != 3 {
		t.Fatalf("want 3 events, got %d", len(evs))
	}
}

func TestIngestGrafanaSourceAndTenant(t *testing.T) {
	e := newKeyEnv(t)
	if code, _ := e.do("POST", "/v1/ingest/grafana", e.admin, amAlerts(1)); code != 200 {
		t.Fatalf("code %d", code)
	}
	evs, _ := e.st.ListEvents(t.Context(), "t1", 10)
	if len(evs) != 1 || evs[0].Source != "grafana" || evs[0].TenantID != "t1" {
		t.Fatalf("%+v", evs)
	}
	if other, _ := e.st.ListEvents(t.Context(), "t2", 10); len(other) != 0 {
		t.Fatal("leaked into another tenant")
	}
}

func TestIngestAuthAndRole(t *testing.T) {
	e := newKeyEnv(t)
	if code, _ := e.do("POST", "/v1/ingest/alertmanager", "", amAlerts(1)); code != 401 {
		t.Fatalf("anonymous = %d", code)
	}
	viewer, _ := e.srv.Auth.Issue("v", "t1", "viewer", 3600e9)
	if code, _ := e.do("POST", "/v1/ingest/alertmanager", viewer, amAlerts(1)); code != 403 {
		t.Fatalf("viewer = %d", code)
	}
	// A machine key with the operator role is exactly what Alertmanager should hold.
	tok, _ := e.mint("alertmanager", "operator", 30)
	if code, _ := e.do("POST", "/v1/ingest/alertmanager", tok, amAlerts(1)); code != 200 {
		t.Fatalf("operator key = %d", code)
	}
}

func TestIngestRejectsBadAndOversized(t *testing.T) {
	e := newKeyEnv(t)
	if code, _ := e.do("POST", "/v1/ingest/alertmanager", e.admin, "not an object"); code != 400 {
		t.Fatalf("bad json = %d", code)
	}
	if code, _ := e.do("POST", "/v1/ingest/alertmanager", e.admin, amAlerts(501)); code != 413 {
		t.Fatalf("oversized = %d", code)
	}
}

func TestIngestReportsPolicyRefusalWithoutRetrying(t *testing.T) {
	e := newKeyEnv(t)
	// The policy demands data.site; the mapper does not provide it, so every alert is refused.
	pol := map[string]any{"name": "Alerts", "event_types": []string{"alert.HighTemp"}, "severities": []string{}, "initial_channels": []string{"fcm"},
		"ack_required": true, "ack_timeout_seconds": 60, "max_attempts": 3, "enabled": true,
		"payload_schema": map[string]any{"type": "object", "required": []string{"site"}}}
	if code, out := e.do("PUT", "/v1/policies/alerts", e.admin, pol); code != 200 {
		t.Fatalf("policy: %d %v", code, out)
	}
	code, out := e.do("POST", "/v1/ingest/alertmanager", e.admin, amAlerts(2))
	if code != 200 || out["retry"] != false {
		t.Fatalf("a refusal must not ask the sender to retry: %d %v", code, out)
	}
	rej, _ := out["rejected"].([]any)
	if len(rej) != 2 {
		t.Fatalf("want 2 rejected, got %v", out)
	}
}
