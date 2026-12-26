// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"regexp"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/catalog"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

var tenantIDPattern = regexp.MustCompile(`^[a-z0-9-]{2,40}$`)

var reservedTenantIDs = map[string]bool{"default": true, "system": true, "admin": true}

func genPassword() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "changeme"
	}
	return hex.EncodeToString(b)
}

func builtinTenantTemplate(id string) (domain.Tenant, bool) {
	for _, t := range catalog.BuiltinTenants() {
		if t.TemplateID == id {
			return t, true
		}
	}
	return domain.Tenant{}, false
}

func (s *Server) tenants(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListTenants(r.Context())
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x, "templates": catalog.BuiltinTenants()})
}

// adminAudit lists platform/admin actions (tenant CRUD, category
// apply/purge, Settings changes) — see domain.AdminAuditEntry. Optional
// ?tenant= filters to one tenant; omitted lists across all tenants.
func (s *Server) adminAudit(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListAdminAudit(r.Context(), r.URL.Query().Get("tenant"), intQ(r, "limit", 100))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}

// putTenant creates or modifies a tenant registry row. When template_id
// names a built-in template on a brand-new tenant, it also provisions
// starter demo-login settings and seeds the built-in category catalog —
// mirroring applyCategory's "best-effort, independently reported" shape
// isn't needed here since these two steps can't meaningfully fail
// independently of each other (PutTenant already succeeded by this point).
func (s *Server) putTenant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !tenantIDPattern.MatchString(id) || reservedTenantIDs[id] {
		jsonOut(w, 400, map[string]any{"error": "tenant id must match [a-z0-9-]{2,40} and not be a reserved word"})
		return
	}
	var in struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		TemplateID  string `json:"template_id"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	existing, err := s.Service.Store.GetTenant(r.Context(), id)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	isNew := errors.Is(err, store.ErrNotFound)
	now := time.Now().UTC()
	t := existing
	t.ID = id
	// Sparse PUT semantics: an omitted/empty field on modify keeps the
	// existing value rather than wiping it — a partial-body PUT (e.g. just
	// {"description": "..."}) must not silently clear name/template_id.
	if in.Name != "" {
		t.Name = in.Name
	} else if t.Name == "" {
		t.Name = id
	}
	if in.Description != "" {
		t.Description = in.Description
	}
	if in.TemplateID != "" {
		t.TemplateID = in.TemplateID
	}
	if t.Status == "" {
		t.Status = "active"
	}
	t.UpdatedAt = now
	if isNew {
		t.CreatedAt = now
	}
	if err := s.Service.Store.PutTenant(r.Context(), t); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	generatedPassword := ""
	if isNew && in.TemplateID != "" {
		if _, ok := builtinTenantTemplate(in.TemplateID); ok && s.Settings != nil {
			generatedPassword = genPassword()
			starter := domain.TenantSettings{
				TenantID: id, Demo: true, DemoUser: "demo", DemoPassword: generatedPassword,
			}
			if _, err := s.Settings.Put(r.Context(), id, starter, "system"); err != nil {
				jsonOut(w, 500, map[string]any{"error": "tenant created but starter settings failed: " + err.Error()})
				return
			}
		}
	}
	if isNew {
		if err := catalog.SeedIfEmpty(r.Context(), s.Service.Store, id); err != nil {
			jsonOut(w, 500, map[string]any{"error": "tenant created but category seed failed: " + err.Error()})
			return
		}
	}
	out := map[string]any{
		"id": t.ID, "name": t.Name, "description": t.Description, "status": t.Status,
		"builtin": t.Builtin, "template_id": t.TemplateID, "created_at": t.CreatedAt, "updated_at": t.UpdatedAt,
	}
	if generatedPassword != "" {
		// Shown once, at creation, since Settings masks it forever after —
		// this is the only chance an admin has to see the demo login.
		out["demo_user"] = "demo"
		out["demo_password"] = generatedPassword
	}
	action := "tenant.modify"
	if isNew {
		action = "tenant.create"
	}
	s.logAdminAudit(r, action, id, id, map[string]any{"template_id": in.TemplateID})
	jsonOut(w, 200, out)
}

// confirmBody requires the request body {"confirm": id} to match the path's
// tenant id — cheap protection against an accidental bare curl/click on a
// destructive verb.
func confirmBody(r *http.Request, id string) bool {
	var in struct {
		Confirm string `json:"confirm"`
	}
	if err := decode(r, &in); err != nil {
		return false
	}
	return in.Confirm == id
}

func (s *Server) purgeTenant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !confirmBody(r, id) {
		jsonOut(w, 400, map[string]any{"error": "request body must be {\"confirm\": \"" + id + "\"}"})
		return
	}
	if claims(r).Tenant == id {
		jsonOut(w, 400, map[string]any{"error": "switch tenant before purging it"})
		return
	}
	if err := s.Service.Store.PurgeTenantData(r.Context(), id); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.logAdminAudit(r, "tenant.purge", id, id, nil)
	jsonOut(w, 200, map[string]any{"purged": true})
}

func (s *Server) deleteTenant(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !confirmBody(r, id) {
		jsonOut(w, 400, map[string]any{"error": "request body must be {\"confirm\": \"" + id + "\"}"})
		return
	}
	if claims(r).Tenant == id {
		jsonOut(w, 400, map[string]any{"error": "switch tenant before deleting it"})
		return
	}
	if err := s.Service.Store.DeleteTenant(r.Context(), id); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.logAdminAudit(r, "tenant.delete", id, id, nil)
	jsonOut(w, 200, map[string]any{"deleted": true})
}
