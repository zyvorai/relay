// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/webhook"
)

// redacted returns w without its secret, which is shown only when created or rotated.
func redacted(w domain.Webhook) domain.Webhook {
	w.Secret = ""
	return w
}

func (s *Server) listWebhooks(w http.ResponseWriter, r *http.Request) {
	hooks, err := s.Service.Store.ListWebhooks(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	for i := range hooks {
		hooks[i] = redacted(hooks[i])
	}
	jsonOut(w, 200, map[string]any{"webhooks": hooks, "topics": webhook.Topics})
}

type webhookBody struct {
	Name    string   `json:"name"`
	URL     string   `json:"url"`
	Events  []string `json:"events"`
	Enabled *bool    `json:"enabled"`
}

func (b webhookBody) validate() string {
	if strings.TrimSpace(b.Name) == "" {
		return "name required"
	}
	if err := webhook.ValidateURL(b.URL); err != nil {
		return err.Error()
	}
	if err := webhook.ValidatePatterns(b.Events); err != nil {
		return err.Error()
	}
	return ""
}

func (s *Server) createWebhook(w http.ResponseWriter, r *http.Request) {
	var b webhookBody
	if err := decode(r, &b); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	if msg := b.validate(); msg != "" {
		jsonOut(w, 400, map[string]any{"error": msg})
		return
	}
	secret, err := webhook.NewSecret()
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	now := s.Service.Now()
	h := domain.Webhook{
		ID: domain.NewID("wh"), TenantID: tenant(r), Name: strings.TrimSpace(b.Name), URL: b.URL, Secret: secret,
		Events: b.Events, Enabled: b.Enabled == nil || *b.Enabled, CreatedBy: actor(r), CreatedAt: now, UpdatedAt: now,
	}
	if err := s.Service.Store.PutWebhook(r.Context(), h); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.Service.InvalidateWebhooks(h.TenantID)
	s.logAdminAudit(r, "webhook.create", h.TenantID, h.ID, map[string]any{"name": h.Name, "url": h.URL, "events": h.Events})
	// The secret is in this response and nowhere else again.
	jsonOut(w, 201, h)
}

func (s *Server) updateWebhook(w http.ResponseWriter, r *http.Request) {
	var b webhookBody
	if err := decode(r, &b); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
		return
	}
	if msg := b.validate(); msg != "" {
		jsonOut(w, 400, map[string]any{"error": msg})
		return
	}
	h, err := s.Service.Store.GetWebhook(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		webhookErr(w, err)
		return
	}
	h.Name, h.URL, h.Events, h.UpdatedAt = strings.TrimSpace(b.Name), b.URL, b.Events, s.Service.Now()
	if b.Enabled != nil {
		h.Enabled = *b.Enabled
	}
	if err := s.Service.Store.PutWebhook(r.Context(), h); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.Service.InvalidateWebhooks(h.TenantID)
	s.logAdminAudit(r, "webhook.update", h.TenantID, h.ID, map[string]any{"name": h.Name, "url": h.URL, "events": h.Events, "enabled": h.Enabled})
	jsonOut(w, 200, redacted(h))
}

func (s *Server) rotateWebhookSecret(w http.ResponseWriter, r *http.Request) {
	h, err := s.Service.Store.GetWebhook(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		webhookErr(w, err)
		return
	}
	secret, err := webhook.NewSecret()
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	h.Secret, h.UpdatedAt = secret, s.Service.Now()
	if err := s.Service.Store.PutWebhook(r.Context(), h); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.Service.InvalidateWebhooks(h.TenantID)
	s.logAdminAudit(r, "webhook.rotate_secret", h.TenantID, h.ID, nil)
	jsonOut(w, 200, h)
}

func (s *Server) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.Service.Store.DeleteWebhook(r.Context(), tenant(r), id); err != nil {
		webhookErr(w, err)
		return
	}
	s.Service.InvalidateWebhooks(tenant(r))
	s.logAdminAudit(r, "webhook.delete", tenant(r), id, nil)
	jsonOut(w, 200, map[string]any{"deleted": id})
}

func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	msg, err := s.Service.SendTestWebhook(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		webhookErr(w, err)
		return
	}
	jsonOut(w, 202, map[string]any{"queued": true, "message_id": msg})
}

func (s *Server) webhookDeliveries(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if _, err := s.Service.Store.GetWebhook(r.Context(), tenant(r), id); err != nil {
		webhookErr(w, err)
		return
	}
	ds, err := s.Service.Store.ListWebhookDeliveries(r.Context(), tenant(r), id, intQ(r, "limit", 100))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"deliveries": ds})
}

func webhookErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		jsonOut(w, 404, map[string]any{"error": "webhook not found"})
		return
	}
	jsonOut(w, 500, map[string]any{"error": err.Error()})
}
