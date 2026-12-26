// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/oncall"
	"github.com/zyvorai/zyvor-revati/backend/internal/replylink"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

func (s *Server) listReviews(w http.ResponseWriter, r *http.Request) {
	items, err := s.Service.ListReviews(r.Context(), tenant(r), r.URL.Query().Get("status"))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": items})
}

func (s *Server) reviewEvent(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Verdict string `json:"verdict"`
		Note    string `json:"note"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	if len(in.Note) > 2000 {
		jsonOut(w, 400, map[string]any{"error": "note can be at most 2000 characters"})
		return
	}
	out, err := s.Service.RecordReview(r.Context(), tenant(r), r.PathValue("id"), claims(r).Sub, in.Verdict, in.Note)
	switch {
	case errors.Is(err, service.ErrReviewVerdict):
		jsonOut(w, 400, map[string]any{"error": err.Error()})
	case errors.Is(err, store.ErrNotFound):
		jsonOut(w, 404, map[string]any{"error": "this event is not waiting for review"})
	case err != nil:
		jsonOut(w, 500, map[string]any{"error": err.Error()})
	default:
		jsonOut(w, 200, out)
	}
}

// calendarLink gives a signed address a calendar app can subscribe to.
func (s *Server) calendarLink(w http.ResponseWriter, r *http.Request) {
	secret := []byte(s.Cfg.JWTSecret)
	if !replylink.Usable(secret) {
		jsonOut(w, 409, map[string]any{"error": "set REVATI_JWT_SECRET (at least 16 characters) to use calendar feeds"})
		return
	}
	sc, err := s.Service.GetSchedule(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		onCallErr(w, err)
		return
	}
	token, err := replylink.SignCalendar(secret, replylink.Calendar{Tenant: tenant(r), Schedule: sc.ID, Created: sc.CreatedAt.Unix()})
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"url": strings.TrimRight(s.Cfg.PublicBaseURL, "/") + "/v1/calendar/" + token + ".ics"})
}

// calendarFeed is public: the signed token is the credential.
func (s *Server) calendarFeed(w http.ResponseWriter, r *http.Request) {
	secret := []byte(s.Cfg.JWTSecret)
	gone := func() { jsonOut(w, 404, map[string]any{"error": "not found"}) }
	if !replylink.Usable(secret) {
		gone()
		return
	}
	c, err := replylink.VerifyCalendar(secret, strings.TrimSuffix(r.PathValue("token"), ".ics"))
	if err != nil {
		gone()
		return
	}
	sc, err := s.Service.GetSchedule(r.Context(), c.Tenant, c.Schedule)
	if err != nil || sc.CreatedAt.Unix() != c.Created {
		gone()
		return
	}
	now := s.Service.Now()
	shifts, err := s.Service.ShiftsBetween(r.Context(), c.Tenant, sc.ID, now.Add(-7*24*time.Hour), now.Add(60*24*time.Hour))
	if err != nil {
		onCallErr(w, err)
		return
	}
	names := map[string]string{}
	if cs, err := s.Service.ListContacts(r.Context(), c.Tenant); err == nil {
		for _, ct := range cs {
			names[ct.ID] = ct.Name
		}
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Cache-Control", "private, max-age=300")
	_, _ = io.WriteString(w, oncall.ICal(sc.Name, sc.ID, shifts, names, now))
}
