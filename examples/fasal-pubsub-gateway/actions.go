// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// actionGateway implements Revati's Action Gateway HTTP contract
// (docs/ACTION_GATEWAY_CONTRACT.md): Revati POSTs an action here, we durably
// enqueue it as a Pub/Sub message on the actions subscription and return 2xx
// immediately. A 2xx means "accepted," not "physically executed" — per the
// contract, verification is Revati's separate telemetry-probe step and is
// unaffected by this gateway.
type actionGateway struct {
	mu    sync.Mutex
	byKey map[string]actionResult

	gw  *Gateway
	sub string // full subscription name messages are enqueued onto
}

type actionIn struct {
	ActionID string         `json:"action_id"`
	EventID  string         `json:"event_id"`
	Command  string         `json:"command"`
	Payload  map[string]any `json:"payload"`
}

type actionResult struct {
	ProviderID string         `json:"provider_id"`
	State      string         `json:"state"`
	Evidence   map[string]any `json:"evidence,omitempty"`
	At         time.Time      `json:"at"`
}

func newActionGateway(gw *Gateway, sub string) *actionGateway {
	return &actionGateway{byKey: map[string]actionResult{}, gw: gw, sub: sub}
}

func (a *actionGateway) handle(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, `{"error":"Idempotency-Key required"}`, http.StatusBadRequest)
		return
	}

	a.mu.Lock()
	if existing, ok := a.byKey[key]; ok {
		a.mu.Unlock()
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		writeJSON(w, http.StatusOK, existing)
		return
	}
	a.mu.Unlock()

	var in actionIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid body"}`, http.StatusBadRequest)
		return
	}

	body, _ := json.Marshal(map[string]any{
		"command": in.Command, "payload": in.Payload, "action_id": in.ActionID, "event_id": in.EventID,
	})
	attrs := map[string]string{
		"idempotency_key": key, "action_id": in.ActionID, "event_id": in.EventID, "command": in.Command,
	}
	if err := a.gw.enqueue(a.sub, body, attrs); err != nil {
		http.Error(w, `{"error":`+jsonString(err.Error())+`}`, http.StatusBadGateway)
		return
	}

	res := actionResult{
		ProviderID: "fpg_" + key,
		State:      "queued",
		Evidence:   map[string]any{"adapter": "fasal-pubsub-gateway", "subscription": a.sub, "action_id": in.ActionID, "event_id": in.EventID},
		At:         time.Now().UTC(),
	}

	a.mu.Lock()
	if existing, ok := a.byKey[key]; ok {
		a.mu.Unlock()
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		writeJSON(w, http.StatusOK, existing)
		return
	}
	a.byKey[key] = res
	a.mu.Unlock()

	w.Header().Set("X-Action-ID", res.ProviderID)
	writeJSON(w, http.StatusOK, res)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func jsonString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
