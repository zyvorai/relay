// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package ingest translates the webhook payloads of other alerting systems into Revati events,
// so Prometheus Alertmanager and Grafana can point straight at Revati with no adapter process.
//
// The mapping is pure (no I/O) so it can be tested exhaustively. Every alert becomes one event
// with a deterministic idempotency key, so a sender that retries a whole batch after a partial
// failure cannot create duplicates.
package ingest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// Sources the package understands.
const (
	Alertmanager = "alertmanager"
	Grafana      = "grafana"
)

// MaxAlerts bounds one request so a runaway sender cannot pin the accept path.
const MaxAlerts = 500

// Payload is the shared webhook body. Grafana unified alerting deliberately mirrors
// Alertmanager's webhook format and adds a few links and values.
type Payload struct {
	Version  string  `json:"version"`
	Status   string  `json:"status"`
	Receiver string  `json:"receiver"`
	Title    string  `json:"title"`
	Message  string  `json:"message"`
	Alerts   []Alert `json:"alerts"`
}

// Alert is one firing or resolved alert.
type Alert struct {
	Status       string             `json:"status"`
	Labels       map[string]string  `json:"labels"`
	Annotations  map[string]string  `json:"annotations"`
	StartsAt     time.Time          `json:"startsAt"`
	EndsAt       time.Time          `json:"endsAt"`
	Fingerprint  string             `json:"fingerprint"`
	GeneratorURL string             `json:"generatorURL"`
	SilenceURL   string             `json:"silenceURL"`
	DashboardURL string             `json:"dashboardURL"`
	PanelURL     string             `json:"panelURL"`
	Values       map[string]float64 `json:"values"`
}

// Events maps a payload to Revati events. source must be Alertmanager or Grafana.
func Events(source string, p Payload) []domain.Event {
	out := make([]domain.Event, 0, len(p.Alerts))
	for _, a := range p.Alerts {
		out = append(out, event(source, a, p.Status))
	}
	return out
}

func event(source string, a Alert, groupStatus string) domain.Event {
	name := firstNonEmpty(a.Labels["alertname"], "unknown")
	status := strings.ToLower(firstNonEmpty(a.Status, groupStatus, "firing"))
	resolved := status == "resolved"

	data := map[string]any{
		"alert_status": status,
		"labels":       a.Labels,
		"annotations":  a.Annotations,
		"body":         firstNonEmpty(a.Annotations["summary"], a.Annotations["description"], a.Annotations["message"], name),
	}
	put := func(k, v string) {
		if v != "" {
			data[k] = v
		}
	}
	put("generator_url", a.GeneratorURL)
	put("silence_url", a.SilenceURL)
	put("dashboard_url", a.DashboardURL)
	put("panel_url", a.PanelURL)
	if len(a.Values) > 0 {
		data["values"] = a.Values
	}

	fp := firstNonEmpty(a.Fingerprint, fingerprint(a))
	data["fingerprint"] = fp

	// The start time is part of the key so an alert that fires, resolves and fires again is a
	// new episode rather than a duplicate; the status is part of it so the resolution is its
	// own event.
	key := fmt.Sprintf("%s/%s/%s", source, fp, status)
	if !a.StartsAt.IsZero() {
		key += "/" + strconv.FormatInt(a.StartsAt.Unix(), 10)
	}

	tags := map[string]string{"alertname": name}
	for _, k := range []string{"instance", "job", "namespace", "service", "cluster", "device", "site"} {
		if v := a.Labels[k]; v != "" {
			tags[k] = v
		}
	}

	e := domain.Event{
		Type:           "alert." + name,
		Source:         source,
		Severity:       severity(a.Labels, resolved),
		IdempotencyKey: key,
		// Alerts for the same fingerprint share a correlation id so firing and resolved events
		// group together in the console.
		CorrelationID: source + "-" + fp,
		Data:          data,
		Tags:          tags,
	}
	if !a.StartsAt.IsZero() {
		e.OccurredAt = a.StartsAt
	}
	if resolved && !a.EndsAt.IsZero() && a.EndsAt.Year() > 1 {
		e.OccurredAt = a.EndsAt
	}
	return e
}

// severity reads the conventional label. Resolutions are informational; an alert with no
// severity label is treated as critical so that an unlabelled alert is never silently quiet.
func severity(labels map[string]string, resolved bool) string {
	if resolved {
		return "info"
	}
	switch s := strings.ToLower(firstNonEmpty(labels["severity"], labels["Severity"], labels["priority"])); s {
	case "critical", "page", "p1", "high":
		return "critical"
	case "warning", "warn", "p2", "medium":
		return "warning"
	case "info", "none", "p3", "p4", "low":
		return "info"
	case "":
		return "critical"
	default:
		return "warning"
	}
}

// fingerprint is a stable hash of the labels, used when the sender supplied none.
func fingerprint(a Alert) string {
	keys := make([]string, 0, len(a.Labels))
	for k := range a.Labels {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k + "=" + a.Labels[k] + "\x00"))
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
