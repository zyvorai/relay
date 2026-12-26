// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"errors"
	"net/http"

	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// replayEvent re-drives an event from a stage: "notify" sends the notification again,
// "restart" accepts a fresh linked event. See service.ReplayEvent for the rules.
func (s *Server) replayEvent(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Stage  string `json:"stage"`
		Reason string `json:"reason"`
	}
	if err := decode(r, &b); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	res, err := s.Service.ReplayEvent(r.Context(), tenant(r), r.PathValue("id"), b.Stage, b.Reason, actor(r))
	switch {
	case err == nil:
		status := 202
		if res.Duplicate {
			status = 200
		}
		jsonOut(w, status, res)
	case errors.Is(err, store.ErrNotFound):
		jsonOut(w, 404, map[string]any{"error": "event not found"})
	case errors.Is(err, service.ErrReplayRefused):
		jsonOut(w, 409, map[string]any{"error": err.Error()})
	default:
		acceptError(w, err, 422, 500)
	}
}
