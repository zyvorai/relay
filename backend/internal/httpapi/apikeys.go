// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

const (
	maxActiveAPIKeys   = 50
	maxAPIKeyNameLen   = 64
	maxAPIKeyExpiryDay = 3650
	// lastUsedGranularity bounds how often authentication writes last_used_at.
	lastUsedGranularity = 5 * time.Minute
)

// apiKeyClaims authenticates a bearer API key (zrk_<id>_<secret>). ok is false
// for every failure — unknown id, wrong secret, revoked, expired, tenant gone —
// and the caller answers a uniform 401 so nothing leaks about which one it was.
func (s *Server) apiKeyClaims(ctx context.Context, token string) (auth.Claims, bool) {
	id, secret, err := auth.ParseAPIKey(token)
	if err != nil {
		return auth.Claims{}, false
	}
	key, err := s.Service.Store.GetAPIKey(ctx, id)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			s.Logger.Error("api key lookup failed", "error", err)
		}
		// Burn a comparison anyway so unknown ids and wrong secrets take similar time.
		auth.VerifyAPIKeySecret(secret, auth.HashAPIKeySecret("x"))
		return auth.Claims{}, false
	}
	now := time.Now().UTC()
	if !auth.VerifyAPIKeySecret(secret, key.SecretHash) || !key.Usable(now) || !s.tenantUsable(ctx, key.TenantID) {
		return auth.Claims{}, false
	}
	if key.LastUsedAt == nil || now.Sub(*key.LastUsedAt) > lastUsedGranularity {
		if err := s.Service.Store.TouchAPIKey(ctx, key.ID, now); err != nil {
			s.Logger.Error("api key touch failed", "key", key.ID, "error", err)
		}
	}
	return auth.Claims{Sub: "key:" + key.Name, Tenant: key.TenantID, Role: key.Role, Exp: now.Add(time.Minute).Unix(), KeyID: key.ID}, true
}

// interactiveOnly rejects API-key-authenticated requests: a leaked key must
// not be able to mint or revoke other keys.
func interactiveOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if claims(r).KeyID != "" {
			jsonOut(w, 403, map[string]any{"error": "api keys cannot manage api keys; sign in as a user"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) listAPIKeys(w http.ResponseWriter, r *http.Request) {
	keys, err := s.Service.Store.ListAPIKeys(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": keys})
}

func (s *Server) createAPIKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name          string `json:"name"`
		Role          string `json:"role"`
		ExpiresInDays int    `json:"expires_in_days"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > maxAPIKeyNameLen {
		jsonOut(w, 400, map[string]any{"error": "name is required (max 64 characters)"})
		return
	}
	if !auth.ValidAPIKeyRole(in.Role) {
		jsonOut(w, 400, map[string]any{"error": "role must be viewer, agent, operator or admin"})
		return
	}
	if in.ExpiresInDays < 0 || in.ExpiresInDays > maxAPIKeyExpiryDay {
		jsonOut(w, 400, map[string]any{"error": "expires_in_days must be between 0 (never) and 3650"})
		return
	}
	t := tenant(r)
	existing, err := s.Service.Store.ListAPIKeys(r.Context(), t)
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	now := time.Now().UTC()
	active := 0
	for _, k := range existing {
		if k.Usable(now) {
			active++
		}
	}
	if active >= maxActiveAPIKeys {
		jsonOut(w, 409, map[string]any{"error": "too many active api keys; revoke one first"})
		return
	}
	token, id, hash, err := auth.NewAPIKey()
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": "could not generate key"})
		return
	}
	key := domain.APIKey{ID: id, TenantID: t, Name: name, Role: in.Role, SecretHash: hash, CreatedBy: actor(r), CreatedAt: now}
	if in.ExpiresInDays > 0 {
		exp := now.Add(time.Duration(in.ExpiresInDays) * 24 * time.Hour)
		key.ExpiresAt = &exp
	}
	if err := s.Service.Store.CreateAPIKey(r.Context(), key); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.logAdminAudit(r, "apikey.create", t, id, map[string]any{"name": name, "role": in.Role})
	// The secret is returned exactly once and never stored or logged.
	jsonOut(w, 201, map[string]any{"key": token, "api_key": key})
}

func (s *Server) revokeAPIKey(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	t := tenant(r)
	if err := s.Service.Store.RevokeAPIKey(r.Context(), t, id, time.Now().UTC()); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonOut(w, 404, map[string]any{"error": "api key not found"})
			return
		}
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.logAdminAudit(r, "apikey.revoke", t, id, nil)
	jsonOut(w, 200, map[string]any{"revoked": true})
}
