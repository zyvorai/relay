// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// FasalJet-compatible Action Gateway adapter.
// MODE=stub (default): records commands locally for PoV/staging.
// MODE=live: proxies to FASALJET_API_BASE_URL with customer credentials (Week-2).

type result struct {
	ProviderID string         `json:"provider_id"`
	State      string         `json:"state"`
	Evidence   map[string]any `json:"evidence,omitempty"`
	Command    string         `json:"command,omitempty"`
	At         time.Time      `json:"at"`
}

type stub struct {
	mu       sync.Mutex
	byKey    map[string]result
	keyLocks map[string]*sync.Mutex // serialises concurrent requests sharing an Idempotency-Key
	commands []map[string]any
	zones    map[string]string
	live     *liveClient
	mode     string
}

func newStub() *stub {
	mode := env("FASALJET_MODE", "stub")
	s := &stub{
		byKey: map[string]result{},
		keyLocks: map[string]*sync.Mutex{},
		zones: map[string]string{"A4": "idle", "B1": "idle"},
		mode:  mode,
	}
	if mode == "live" {
		s.live = newLiveClient()
		if s.live == nil {
			log.Fatal("FASALJET_MODE=live requires FASALJET_API_BASE_URL")
		}
	}
	return s
}

func (s *stub) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{
		"status": "ok", "product": "fasaljet-adapter", "mode": s.mode,
		"live_configured": s.live != nil,
	})
}

func (s *stub) actions(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, `{"error":"Idempotency-Key required"}`, http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	kl := s.keyLocks[key]
	if kl == nil {
		kl = &sync.Mutex{}
		s.keyLocks[key] = kl
	}
	s.mu.Unlock()
	// Hold the per-key lock across check and side effect so concurrent
	// duplicates cannot both execute.
	kl.Lock()
	defer kl.Unlock()

	s.mu.Lock()
	if existing, ok := s.byKey[key]; ok {
		s.mu.Unlock()
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		writeJSON(w, 200, existing)
		return
	}
	s.mu.Unlock()

	var in actionIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"invalid JSON body"}`, http.StatusBadRequest)
		return
	}
	zone := "A4"
	if in.Payload != nil {
		if z, ok := in.Payload["zone"].(string); ok && z != "" {
			zone = z
		}
	}

	var res result
	var err error
	if s.live != nil {
		res, err = s.live.execute(key, in)
		if err != nil {
			http.Error(w, `{"error":`+jsonString(err.Error())+`}`, http.StatusBadGateway)
			return
		}
	} else {
		switch in.Command {
		case "irrigation.start", "fertigation.start":
			s.mu.Lock()
			s.zones[zone] = "irrigating"
			s.mu.Unlock()
		case "irrigation.stop":
			s.mu.Lock()
			s.zones[zone] = "idle"
			s.mu.Unlock()
		default:
			s.mu.Lock()
			s.zones[zone] = "acted"
			s.mu.Unlock()
		}
		res = result{
			ProviderID: "fjstub_" + key,
			State:      "executed",
			Command:    in.Command,
			Evidence: map[string]any{
				"adapter": "fasaljet-stub", "action_id": in.ActionID, "event_id": in.EventID,
				"zone": zone, "payload": in.Payload,
			},
			At: time.Now().UTC(),
		}
	}

	s.mu.Lock()
	if existing, ok := s.byKey[key]; ok {
		s.mu.Unlock()
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		writeJSON(w, 200, existing)
		return
	}
	s.byKey[key] = res
	s.commands = append(s.commands, map[string]any{
		"idempotency_key": key, "command": in.Command, "zone": zone, "mode": s.mode, "at": res.At,
	})
	s.mu.Unlock()

	w.Header().Set("X-Action-ID", res.ProviderID)
	writeJSON(w, 200, res)
}

func (s *stub) listCommands(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"commands": s.commands, "count": len(s.commands), "mode": s.mode})
}

func (s *stub) telemetry(w http.ResponseWriter, r *http.Request) {
	zone := r.PathValue("zone")
	if zone == "" {
		zone = "A4"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, ok := s.zones[zone]
	if !ok {
		st = "unknown"
	}
	writeJSON(w, 200, map[string]any{"zone": zone, "state": st, "source": "fasaljet-adapter", "mode": s.mode})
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

func main() {
	addr := env("FASALJET_STUB_ADDR", ":8091")
	s := newStub()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /v1/actions", s.actions)
	mux.HandleFunc("GET /v1/commands", s.listCommands)
	mux.HandleFunc("GET /v1/telemetry/{zone}", s.telemetry)
	log.Printf("fasaljet-adapter listening on %s mode=%s", addr, s.mode)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
