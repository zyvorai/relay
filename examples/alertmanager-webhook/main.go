// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Alertmanager webhook → Revati Accept adapter.
// Spec: https://prometheus.io/docs/alerting/latest/configuration/#webhook_config

type amPayload struct {
	Version string    `json:"version"`
	Status  string    `json:"status"`
	Alerts  []amAlert `json:"alerts"`
}

type amAlert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	StartsAt     time.Time         `json:"startsAt"`
	EndsAt       time.Time         `json:"endsAt"`
	Fingerprint  string            `json:"fingerprint"`
	GeneratorURL string            `json:"generatorURL"`
}

type revatiEvent struct {
	Type           string         `json:"type"`
	Source         string         `json:"source"`
	Severity       string         `json:"severity"`
	IdempotencyKey string         `json:"idempotency_key"`
	Data           map[string]any `json:"data"`
}

func mapAlert(a amAlert, groupStatus string) revatiEvent {
	name := a.Labels["alertname"]
	if name == "" {
		name = "unknown"
	}
	sev := strings.ToLower(a.Labels["severity"])
	if sev == "" {
		sev = strings.ToLower(a.Labels["Severity"])
	}
	status := a.Status
	if status == "" {
		status = groupStatus
	}
	if sev == "" {
		if strings.EqualFold(status, "resolved") {
			sev = "info"
		} else {
			sev = "critical"
		}
	}
	fp := a.Fingerprint
	if fp == "" {
		h := sha1.Sum([]byte(fmt.Sprintf("%v|%v", a.Labels, a.StartsAt)))
		fp = hex.EncodeToString(h[:8])
	}
	summary := a.Annotations["summary"]
	if summary == "" {
		summary = a.Annotations["description"]
	}
	if summary == "" {
		summary = name
	}
	// Include StartsAt so a re-firing alert (firing -> resolved -> firing) gets a
	// new key instead of being dropped as a duplicate of the earlier episode.
	idem := "am/" + fp + "/" + status
	if !a.StartsAt.IsZero() {
		idem += "/" + strconv.FormatInt(a.StartsAt.Unix(), 10)
	}
	return revatiEvent{
		Type:           "alert." + name,
		Source:         "alertmanager",
		Severity:       sev,
		IdempotencyKey: idem,
		Data: map[string]any{
			"recipient":        env("REVATI_DEFAULT_RECIPIENT", "demo-device-token"),
			"body":             summary,
			"alert_status":     status,
			"labels":           a.Labels,
			"annotations":      a.Annotations,
			"generator_url":    a.GeneratorURL,
			"am_fingerprint":   fp,
		},
	}
}

func postEvent(client *http.Client, base, token string, ev revatiEvent) error {
	b, _ := json.Marshal(ev)
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(base, "/")+"/v1/events", bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("revati %s: %s", resp.Status, string(raw))
	}
	return nil
}

func handleWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var payload amPayload
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&payload); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	base := env("REVATI_BASE_URL", "http://127.0.0.1:8080")
	token := os.Getenv("REVATI_TOKEN")
	client := &http.Client{Timeout: 15 * time.Second}
	accepted := 0
	for _, a := range payload.Alerts {
		ev := mapAlert(a, payload.Status)
		if err := postEvent(client, base, token, ev); err != nil {
			log.Printf("accept failed fingerprint=%s: %v", a.Fingerprint, err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		accepted++
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "accepted": accepted})
}

func main() {
	addr := env("LISTEN_ADDR", ":9099")
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok", "product": "alertmanager-webhook"})
	})
	mux.HandleFunc("POST /webhook", handleWebhook)
	log.Printf("alertmanager-webhook listening on %s → %s", addr, env("REVATI_BASE_URL", "http://127.0.0.1:8080"))
	log.Fatal(http.ListenAndServe(addr, mux))
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
