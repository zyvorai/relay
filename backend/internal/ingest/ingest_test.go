// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package ingest

import (
	"encoding/json"
	"testing"
	"time"
)

const amBody = `{
 "version":"4","status":"firing","receiver":"revati",
 "alerts":[
  {"status":"firing","labels":{"alertname":"HighTemp","severity":"critical","instance":"plc-7","site":"north"},
   "annotations":{"summary":"Cold room 3 above 8C"},"startsAt":"2026-11-04T10:00:00Z","endsAt":"0001-01-01T00:00:00Z",
   "generatorURL":"http://prom/graph","fingerprint":"abc123"},
  {"status":"resolved","labels":{"alertname":"HighTemp","severity":"critical","instance":"plc-7"},
   "annotations":{},"startsAt":"2026-11-04T10:00:00Z","endsAt":"2026-11-04T10:30:00Z","fingerprint":"abc123"}
 ]}`

func parse(t *testing.T, s string) Payload {
	t.Helper()
	var p Payload
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAlertmanagerMapping(t *testing.T) {
	evs := Events(Alertmanager, parse(t, amBody))
	if len(evs) != 2 {
		t.Fatalf("got %d events", len(evs))
	}
	f, r := evs[0], evs[1]
	if f.Type != "alert.HighTemp" || f.Source != "alertmanager" || f.Severity != "critical" {
		t.Fatalf("firing mapped wrong: %+v", f)
	}
	if f.Data["body"] != "Cold room 3 above 8C" || f.Tags["instance"] != "plc-7" || f.Tags["site"] != "north" {
		t.Fatalf("data/tags wrong: %+v %+v", f.Data, f.Tags)
	}
	if r.Severity != "info" {
		t.Fatalf("resolution must be info, got %q", r.Severity)
	}
	if f.IdempotencyKey == r.IdempotencyKey {
		t.Fatal("firing and resolved must have different keys")
	}
	if f.CorrelationID != r.CorrelationID {
		t.Fatal("firing and resolved should share a correlation id")
	}
	if !r.OccurredAt.Equal(time.Date(2026, 11, 4, 10, 30, 0, 0, time.UTC)) {
		t.Fatalf("resolution should occur at endsAt, got %v", r.OccurredAt)
	}
	if f.Data["generator_url"] != "http://prom/graph" {
		t.Fatal("generator url lost")
	}
}

func TestKeysAreDeterministicAndEpisodeAware(t *testing.T) {
	a := Events(Alertmanager, parse(t, amBody))
	b := Events(Alertmanager, parse(t, amBody))
	if a[0].IdempotencyKey != b[0].IdempotencyKey {
		t.Fatal("same alert must give the same key (retries must dedupe)")
	}
	p := parse(t, amBody)
	p.Alerts[0].StartsAt = p.Alerts[0].StartsAt.Add(time.Hour)
	c := Events(Alertmanager, p)
	if c[0].IdempotencyKey == a[0].IdempotencyKey {
		t.Fatal("a re-fired alert (new startsAt) must be a new event")
	}
	g := Events(Grafana, parse(t, amBody))
	if g[0].IdempotencyKey == a[0].IdempotencyKey {
		t.Fatal("sources must not collide")
	}
}

func TestSeverityMapping(t *testing.T) {
	cases := map[string]string{
		"critical": "critical", "PAGE": "critical", "p1": "critical",
		"warning": "warning", "p2": "warning", "info": "info", "none": "info",
		"": "critical", "weird": "warning",
	}
	for in, want := range cases {
		if got := severity(map[string]string{"severity": in}, false); got != want {
			t.Errorf("severity %q = %q, want %q", in, got, want)
		}
	}
	if severity(map[string]string{"severity": "critical"}, true) != "info" {
		t.Error("resolved must be info")
	}
}

func TestFingerprintFallbackIsStableAndOrderIndependent(t *testing.T) {
	a := Alert{Labels: map[string]string{"a": "1", "b": "2"}}
	b := Alert{Labels: map[string]string{"b": "2", "a": "1"}}
	if fingerprint(a) != fingerprint(b) {
		t.Fatal("fingerprint depends on map order")
	}
	if fingerprint(a) == fingerprint(Alert{Labels: map[string]string{"a": "1", "b": "3"}}) {
		t.Fatal("different labels collided")
	}
}

func TestGrafanaExtras(t *testing.T) {
	p := parse(t, `{"status":"firing","alerts":[{"status":"firing","labels":{"alertname":"DiskFull","severity":"warning"},
	  "annotations":{"summary":"disk"},"startsAt":"2026-11-04T09:00:00Z","fingerprint":"f1",
	  "dashboardURL":"http://g/d/1","panelURL":"http://g/d/1?viewPanel=2","silenceURL":"http://g/s","values":{"B":93.5}}]}`)
	e := Events(Grafana, p)[0]
	if e.Source != "grafana" || e.Severity != "warning" {
		t.Fatalf("%+v", e)
	}
	for _, k := range []string{"dashboard_url", "panel_url", "silence_url", "values"} {
		if _, ok := e.Data[k]; !ok {
			t.Errorf("missing %s", k)
		}
	}
}

func TestMissingAlertnameAndStatus(t *testing.T) {
	e := Events(Alertmanager, parse(t, `{"status":"resolved","alerts":[{"labels":{},"startsAt":"2026-11-04T09:00:00Z"}]}`))[0]
	if e.Type != "alert.unknown" || e.Data["alert_status"] != "resolved" || e.Severity != "info" {
		t.Fatalf("%+v", e)
	}
}
