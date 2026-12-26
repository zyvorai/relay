// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/agent"
	"github.com/zyvorai/zyvor-revati/agentops/internal/correlation"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
	"github.com/zyvorai/zyvor-revati/agentops/internal/tools"
)

type Server struct {
	Store       *state.Store
	Correlator  *correlation.Engine
	Agent       *agent.Engine
	Registry    *tools.Registry
	AutoAnalyze bool
	APIToken    string // empty = open (dev); set = Bearer required on /v1/*
}

func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { write(w, 200, map[string]interface{}{"ok": true}) })
	m.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		write(w, 200, map[string]interface{}{"ready": true, "llm_enabled": s.Agent.LLM.Enabled()})
	})
	m.HandleFunc("POST /v1/events", s.events)
	m.HandleFunc("GET /v1/events", func(w http.ResponseWriter, r *http.Request) { write(w, 200, s.Store.Events()) })
	m.HandleFunc("GET /v1/incidents", func(w http.ResponseWriter, r *http.Request) { write(w, 200, s.Store.Incidents()) })
	m.HandleFunc("GET /v1/incidents/{id}", s.incident)
	m.HandleFunc("POST /v1/agent/run", s.agentRun)
	m.HandleFunc("GET /v1/approvals", func(w http.ResponseWriter, r *http.Request) { write(w, 200, s.Store.Approvals()) })
	m.HandleFunc("POST /v1/approvals/{id}/approve", s.approve)
	m.HandleFunc("POST /v1/approvals/{id}/reject", s.reject)
	return requestLog(requireAPIToken(s.APIToken, m))
}

// requireAPIToken protects /v1/* when token is configured. Health probes stay open.
func requireAPIToken(token string, next http.Handler) http.Handler {
	if strings.TrimSpace(token) == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		const prefix = "Bearer "
		if !strings.HasPrefix(auth, prefix) || !tokenEq(strings.TrimPrefix(auth, prefix), token) {
			write(w, 401, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func tokenEq(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	var e state.Event
	if err := decode(r, &e); err != nil {
		write(w, 400, map[string]string{"error": err.Error()})
		return
	}
	incs, err := s.Correlator.Process(e)
	if err != nil {
		write(w, 500, map[string]string{"error": err.Error()})
		return
	}
	resp := map[string]interface{}{"incidents": incs}
	if s.AutoAnalyze && len(incs) > 0 && s.Agent.LLM.Enabled() {
		ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
		defer cancel()
		a, err := s.Agent.Run(ctx, "Analyze these newly correlated incidents and update summaries/recommendations where useful: "+mustJSON(incs), agent.RunOptions{Toolsets: agent.DefaultToolsets()})
		if err != nil {
			resp["agent_error"] = err.Error()
		} else {
			resp["agent"] = a
		}
	}
	write(w, 202, resp)
}
func (s *Server) incident(w http.ResponseWriter, r *http.Request) {
	i, ok := s.Store.GetIncident(r.PathValue("id"))
	if !ok {
		write(w, 404, map[string]string{"error": "not found"})
		return
	}
	write(w, 200, i)
}
func (s *Server) agentRun(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Prompt string `json:"prompt"`
	}
	if err := decode(r, &in); err != nil || strings.TrimSpace(in.Prompt) == "" {
		write(w, 400, map[string]string{"error": "prompt required"})
		return
	}
	res, err := s.Agent.Run(r.Context(), in.Prompt, agent.RunOptions{Toolsets: agent.DefaultToolsets()})
	if err != nil {
		write(w, 502, map[string]string{"error": err.Error()})
		return
	}
	write(w, 200, res)
}
func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a, err := s.Store.TransitionApproval(id, "pending", "approved")
	if err != nil {
		write(w, approvalHTTPStatus(err), map[string]string{"error": err.Error()})
		return
	}
	res, err := s.Registry.ExecuteApproved(r.Context(), id)
	if err != nil {
		write(w, 500, map[string]interface{}{"approval": a, "error": err.Error()})
		return
	}
	write(w, 200, map[string]interface{}{"approval_id": id, "status": "executed", "result": res})
}
func (s *Server) reject(w http.ResponseWriter, r *http.Request) {
	a, err := s.Store.SetApprovalStatus(r.PathValue("id"), "rejected")
	if err != nil {
		write(w, approvalHTTPStatus(err), map[string]string{"error": err.Error()})
		return
	}
	write(w, 200, a)
}
func approvalHTTPStatus(err error) int {
	msg := err.Error()
	if strings.Contains(msg, "not found") {
		return 404
	}
	if strings.Contains(msg, "invalid approval transition") || strings.Contains(msg, "expected status") {
		return 409
	}
	return 400
}
func decode(r *http.Request, v interface{}) error {
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func write(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func mustJSON(v interface{}) string { b, _ := json.Marshal(v); return string(b) }
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
