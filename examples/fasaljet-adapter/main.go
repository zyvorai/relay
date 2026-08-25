package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// FasalJet-compatible Action Gateway stub for Relay PoV / staging.
// Honors Idempotency-Key and records commands; no live FasalJet credentials.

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
	commands []map[string]any
	zones    map[string]string // zone → telemetry state
}

func newStub() *stub {
	return &stub{
		byKey: map[string]result{},
		zones: map[string]string{"A4": "idle", "B1": "idle"},
	}
}

func (s *stub) healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, 200, map[string]any{"status": "ok", "product": "fasaljet-adapter-stub"})
}

func (s *stub) actions(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, `{"error":"Idempotency-Key required"}`, http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.byKey[key]; ok {
		w.Header().Set("X-Action-ID", existing.ProviderID)
		w.Header().Set("X-Idempotent-Replay", "true")
		writeJSON(w, 200, existing)
		return
	}
	var in struct {
		ActionID string         `json:"action_id"`
		EventID  string         `json:"event_id"`
		Command  string         `json:"command"`
		Payload  map[string]any `json:"payload"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	zone := "A4"
	if in.Payload != nil {
		if z, ok := in.Payload["zone"].(string); ok && z != "" {
			zone = z
		}
	}
	state := "executed"
	switch in.Command {
	case "irrigation.start", "fertigation.start":
		s.zones[zone] = "irrigating"
	case "irrigation.stop":
		s.zones[zone] = "idle"
	default:
		s.zones[zone] = "acted"
	}
	res := result{
		ProviderID: "fjstub_" + key,
		State:      state,
		Command:    in.Command,
		Evidence: map[string]any{
			"adapter":   "fasaljet-stub",
			"action_id": in.ActionID,
			"event_id":  in.EventID,
			"zone":      zone,
			"payload":   in.Payload,
		},
		At: time.Now().UTC(),
	}
	s.byKey[key] = res
	s.commands = append(s.commands, map[string]any{
		"idempotency_key": key, "command": in.Command, "zone": zone, "at": res.At,
	})
	w.Header().Set("X-Action-ID", res.ProviderID)
	writeJSON(w, 200, res)
}

func (s *stub) listCommands(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, 200, map[string]any{"commands": s.commands, "count": len(s.commands)})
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
	writeJSON(w, 200, map[string]any{"zone": zone, "state": st, "source": "fasaljet-stub"})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	addr := env("FASALJET_STUB_ADDR", ":8091")
	s := newStub()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /v1/actions", s.actions)
	mux.HandleFunc("GET /v1/commands", s.listCommands)
	mux.HandleFunc("GET /v1/telemetry/{zone}", s.telemetry)
	log.Printf("fasaljet-adapter stub listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
