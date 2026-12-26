// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"net/http"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/suppress"
)

// silenceView adds whether the silence is in force right now.
type silenceView struct {
	domain.Silence
	Active bool `json:"active"`
}

func (s *Server) listSilences(w http.ResponseWriter, r *http.Request) {
	sils, err := s.Service.ListSilences(r.Context(), tenant(r))
	if err != nil {
		onCallErr(w, err)
		return
	}
	now := s.Service.Now()
	out := make([]silenceView, 0, len(sils))
	for _, x := range sils {
		out = append(out, silenceView{Silence: x, Active: suppress.SilenceActive(x, now)})
	}
	jsonOut(w, 200, map[string]any{"items": out})
}

func (s *Server) createSilence(w http.ResponseWriter, r *http.Request) {
	var in domain.Silence
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	in.TenantID, in.CreatedBy = tenant(r), actor(r)
	out, err := s.Service.CreateSilence(r.Context(), in)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "silence.create", out.TenantID, out.ID, map[string]any{"name": out.Name, "reason": out.Reason, "from": out.From, "to": out.To, "matchers": out.Matchers})
	jsonOut(w, 201, silenceView{Silence: out, Active: suppress.SilenceActive(out, s.Service.Now())})
}

func (s *Server) expireSilence(w http.ResponseWriter, r *http.Request) {
	out, err := s.Service.ExpireSilence(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "silence.expire", out.TenantID, out.ID, nil)
	jsonOut(w, 200, silenceView{Silence: out, Active: suppress.SilenceActive(out, s.Service.Now())})
}

func (s *Server) previewSilence(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Matchers []domain.Matcher `json:"matchers"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	out, err := s.Service.PreviewSilence(r.Context(), tenant(r), in.Matchers)
	if err != nil {
		onCallErr(w, err)
		return
	}
	jsonOut(w, 200, out)
}

func (s *Server) listInhibitions(w http.ResponseWriter, r *http.Request) {
	rs, err := s.Service.ListInhibitions(r.Context(), tenant(r))
	if err != nil {
		onCallErr(w, err)
		return
	}
	jsonOut(w, 200, map[string]any{"items": rs})
}

func (s *Server) putInhibition(w http.ResponseWriter, r *http.Request) {
	var in struct {
		domain.InhibitRule
		Enabled *bool `json:"enabled"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	rule := in.InhibitRule
	rule.ID, rule.TenantID = r.PathValue("id"), tenant(r)
	rule.Enabled = in.Enabled == nil || *in.Enabled
	out, err := s.Service.PutInhibition(r.Context(), rule)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "inhibition.put", out.TenantID, out.ID, map[string]any{"name": out.Name, "enabled": out.Enabled})
	jsonOut(w, 200, out)
}

func (s *Server) deleteInhibition(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteInhibition(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "inhibition.delete", tenant(r), r.PathValue("id"), nil)
	jsonOut(w, 200, map[string]any{"deleted": r.PathValue("id")})
}
