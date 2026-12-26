// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// onCallErr maps service errors to HTTP answers.
func onCallErr(w http.ResponseWriter, err error) {
	var inUse *service.InUseError
	switch {
	case errors.Is(err, store.ErrNotFound):
		jsonOut(w, 404, map[string]any{"error": "not found"})
	case errors.Is(err, service.ErrOnCallInvalid):
		jsonOut(w, 400, map[string]any{"error": strings.TrimPrefix(err.Error(), service.ErrOnCallInvalid.Error()+": ")})
	case errors.As(err, &inUse):
		jsonOut(w, 409, map[string]any{"error": inUse.Error(), "used_by": inUse.Refs})
	default:
		jsonOut(w, 500, map[string]any{"error": err.Error()})
	}
}

// maskAddr hides most of an address (a phone number, an email, a device token) from callers who
// only read configuration. Admins see the whole thing.
func maskAddr(a string) string {
	if len(a) <= 4 {
		return "••••"
	}
	return "••••" + a[len(a)-3:]
}

func canSeeAddresses(r *http.Request) bool { return auth.Can(claims(r).Role, auth.PermWritePolicies) }

func redactContact(c domain.Contact) domain.Contact {
	m := make(map[string]string, len(c.Channels))
	for k, v := range c.Channels {
		m[k] = maskAddr(v)
	}
	c.Channels = m
	return c
}

func (s *Server) listContacts(w http.ResponseWriter, r *http.Request) {
	cs, err := s.Service.ListContacts(r.Context(), tenant(r))
	if err != nil {
		onCallErr(w, err)
		return
	}
	if !canSeeAddresses(r) {
		for i := range cs {
			cs[i] = redactContact(cs[i])
		}
	}
	jsonOut(w, 200, map[string]any{"items": cs})
}

func (s *Server) putContact(w http.ResponseWriter, r *http.Request) {
	// "enabled" defaults to true: a contact you just added should be reachable unless you say not.
	var in struct {
		domain.Contact
		Enabled *bool `json:"enabled"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	c := in.Contact
	c.Enabled = in.Enabled == nil || *in.Enabled
	c.ID, c.TenantID = r.PathValue("id"), tenant(r)
	out, err := s.Service.PutContact(r.Context(), c)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "contact.put", out.TenantID, out.ID, map[string]any{"name": out.Name, "enabled": out.Enabled})
	jsonOut(w, 200, redactContact(out))
}

func (s *Server) deleteContact(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteContact(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "contact.delete", tenant(r), r.PathValue("id"), nil)
	jsonOut(w, 200, map[string]any{"deleted": r.PathValue("id")})
}

func (s *Server) listTeams(w http.ResponseWriter, r *http.Request) {
	ts, err := s.Service.ListTeams(r.Context(), tenant(r))
	if err != nil {
		onCallErr(w, err)
		return
	}
	jsonOut(w, 200, map[string]any{"items": ts})
}

func (s *Server) putTeam(w http.ResponseWriter, r *http.Request) {
	var t domain.Team
	if err := decode(r, &t); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	t.ID, t.TenantID = r.PathValue("id"), tenant(r)
	out, err := s.Service.PutTeam(r.Context(), t)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "team.put", out.TenantID, out.ID, map[string]any{"name": out.Name, "members": len(out.Members)})
	jsonOut(w, 200, out)
}

func (s *Server) deleteTeam(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteTeam(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "team.delete", tenant(r), r.PathValue("id"), nil)
	jsonOut(w, 200, map[string]any{"deleted": r.PathValue("id")})
}

func (s *Server) listSchedules(w http.ResponseWriter, r *http.Request) {
	ss, err := s.Service.ListSchedules(r.Context(), tenant(r))
	if err != nil {
		onCallErr(w, err)
		return
	}
	jsonOut(w, 200, map[string]any{"items": ss})
}

func (s *Server) putSchedule(w http.ResponseWriter, r *http.Request) {
	var sc domain.Schedule
	if err := decode(r, &sc); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	sc.ID, sc.TenantID = r.PathValue("id"), tenant(r)
	out, err := s.Service.PutSchedule(r.Context(), sc)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "schedule.put", out.TenantID, out.ID, map[string]any{"name": out.Name, "layers": len(out.Layers)})
	jsonOut(w, 200, out)
}

func (s *Server) deleteSchedule(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteSchedule(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "schedule.delete", tenant(r), r.PathValue("id"), nil)
	jsonOut(w, 200, map[string]any{"deleted": r.PathValue("id")})
}

func parseWhen(q, def string, fallback time.Time) (time.Time, error) {
	v := q
	if v == "" {
		v = def
	}
	if v == "" {
		return fallback, nil
	}
	return time.Parse(time.RFC3339, v)
}

// whoIsOnCall answers "who is on call at ?at= (default now)", with the contact's name but never
// their addresses.
func (s *Server) whoIsOnCall(w http.ResponseWriter, r *http.Request) {
	at, err := parseWhen(r.URL.Query().Get("at"), "", s.Service.Now())
	if err != nil {
		jsonOut(w, 400, map[string]any{"error": "at must be an RFC 3339 time"})
		return
	}
	sh, ok, err := s.Service.OnCallAt(r.Context(), tenant(r), r.PathValue("id"), at)
	if err != nil {
		onCallErr(w, err)
		return
	}
	if !ok {
		jsonOut(w, 200, map[string]any{"at": at, "on_call": nil})
		return
	}
	name := sh.Contact
	if c, err := s.Service.GetContact(r.Context(), tenant(r), sh.Contact); err == nil {
		name = c.Name
	}
	jsonOut(w, 200, map[string]any{"at": at, "on_call": map[string]any{"contact": sh.Contact, "name": name, "source": sh.Source}})
}

// scheduleShifts previews who is on call over a range (default: the next 14 days; at most 90).
func (s *Server) scheduleShifts(w http.ResponseWriter, r *http.Request) {
	now := s.Service.Now()
	from, err1 := parseWhen(r.URL.Query().Get("from"), "", now)
	to, err2 := parseWhen(r.URL.Query().Get("to"), "", from.Add(14*24*time.Hour))
	if err1 != nil || err2 != nil {
		jsonOut(w, 400, map[string]any{"error": "from and to must be RFC 3339 times"})
		return
	}
	if !to.After(from) || to.Sub(from) > 90*24*time.Hour {
		jsonOut(w, 400, map[string]any{"error": "to must be after from, and the range at most 90 days"})
		return
	}
	shifts, err := s.Service.ShiftsBetween(r.Context(), tenant(r), r.PathValue("id"), from, to)
	if err != nil {
		onCallErr(w, err)
		return
	}
	names := map[string]string{}
	if cs, err := s.Service.ListContacts(r.Context(), tenant(r)); err == nil {
		for _, c := range cs {
			names[c.ID] = c.Name
		}
	}
	out := make([]map[string]any, 0, len(shifts))
	for _, sh := range shifts {
		out = append(out, map[string]any{"contact": sh.Contact, "name": names[sh.Contact], "source": sh.Source, "from": sh.From, "to": sh.To})
	}
	jsonOut(w, 200, map[string]any{"from": from, "to": to, "shifts": out})
}

func (s *Server) listOverrides(w http.ResponseWriter, r *http.Request) {
	if _, err := s.Service.GetSchedule(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		onCallErr(w, err)
		return
	}
	os, err := s.Service.ListOverrides(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		onCallErr(w, err)
		return
	}
	jsonOut(w, 200, map[string]any{"items": os})
}

func (s *Server) addOverride(w http.ResponseWriter, r *http.Request) {
	var o domain.Override
	if err := decode(r, &o); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	o.TenantID, o.ScheduleID, o.CreatedBy = tenant(r), r.PathValue("id"), actor(r)
	out, err := s.Service.AddOverride(r.Context(), o)
	if err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "schedule.override", out.TenantID, out.ScheduleID, map[string]any{"override": out.ID, "contact": out.Contact, "from": out.From, "to": out.To})
	jsonOut(w, 201, out)
}

func (s *Server) deleteOverride(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteOverride(r.Context(), tenant(r), r.PathValue("id"), r.PathValue("oid")); err != nil {
		onCallErr(w, err)
		return
	}
	s.logAdminAudit(r, "schedule.override_delete", tenant(r), r.PathValue("id"), map[string]any{"override": r.PathValue("oid")})
	jsonOut(w, 200, map[string]any{"deleted": r.PathValue("oid")})
}
