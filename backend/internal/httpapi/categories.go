// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package httpapi

import (
	"context"
	"net/http"
	"strings"
	"time"
)

// applyCategoryClient is used for best-effort relay-edge seed/config calls;
// short timeout since this must never block the API response for long.
var applyCategoryClient = &http.Client{Timeout: 5 * time.Second}

// applyCategory upserts the category's Policy, merges its action target into
// TenantSettings, and — when the category names a relay-edge family and the
// tenant has a RelayEdgeBaseURL configured — best-effort seeds/enables that
// family. Each of the three steps is independently attempted and reported,
// so a relay-edge outage never blocks the Policy/action-target steps.
func (s *Server) applyCategory(w http.ResponseWriter, r *http.Request) {
	t := tenant(r)
	cat, err := s.Service.Store.GetCategory(r.Context(), t, r.PathValue("id"))
	if err != nil {
		jsonOut(w, 404, map[string]any{"error": "category not found"})
		return
	}

	result := map[string]any{}

	policy := cat.PolicyTemplate
	policy.TenantID = t
	if policy.ID == "" {
		policy.ID = cat.ID + "-policy"
	}
	policy.UpdatedAt = time.Now().UTC()
	if policy.CreatedAt.IsZero() {
		policy.CreatedAt = policy.UpdatedAt
	}
	if err := s.Service.Store.PutPolicy(r.Context(), policy); err != nil {
		result["policy"] = "error: " + err.Error()
	} else {
		result["policy"] = "ok"
	}

	relayEdgeBase := ""
	if cat.ActionTargetKey == "" {
		result["action_target"] = "skipped: no action target on this category"
	} else if s.Settings == nil {
		result["action_target"] = "skipped: settings unavailable"
	} else {
		cur, err := s.Settings.Get(r.Context(), t)
		if err != nil {
			result["action_target"] = "error: " + err.Error()
		} else {
			relayEdgeBase = cur.Editable.RelayEdgeBaseURL
			targets := map[string]string{}
			for k, v := range cur.Editable.ActionTargets {
				targets[k] = v
			}
			if _, exists := targets[cat.ActionTargetKey]; !exists {
				targets[cat.ActionTargetKey] = cat.ActionTargetURLPlaceholder
			}
			in := cur.Editable
			in.ActionTargets = targets
			if _, err := s.Settings.Put(r.Context(), t, in, actor(r)); err != nil {
				result["action_target"] = "error: " + err.Error()
			} else {
				result["action_target"] = "ok"
			}
		}
	}

	if cat.RelayEdgeFamily == "" {
		result["relay_edge"] = "skipped: not applicable"
	} else if relayEdgeBase == "" {
		result["relay_edge"] = "skipped: no relay-edge base url configured"
	} else {
		result["relay_edge"] = applyRelayEdgeFamily(r.Context(), relayEdgeBase, cat.RelayEdgeFamily)
	}

	jsonOut(w, 200, result)
}

// applyRelayEdgeFamily best-effort calls a relay-edge instance's /seed (if
// present — only firewater has one today, a 404 there means "not
// applicable" rather than failure) then /config to enable publishing.
func applyRelayEdgeFamily(ctx context.Context, base, family string) string {
	base = strings.TrimRight(base, "/")

	seedReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/"+family+"/seed", nil)
	if seedResp, err := applyCategoryClient.Do(seedReq); err == nil {
		_ = seedResp.Body.Close()
		if seedResp.StatusCode >= 500 {
			return "error: seed failed (" + seedResp.Status + ")"
		}
	}

	cfgBody := strings.NewReader(`{"publish":true}`)
	cfgReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/"+family+"/config", cfgBody)
	cfgReq.Header.Set("content-type", "application/json")
	cfgResp, err := applyCategoryClient.Do(cfgReq)
	if err != nil {
		return "error: " + err.Error()
	}
	defer cfgResp.Body.Close()
	if cfgResp.StatusCode == 404 {
		return "error: family not found on relay-edge (is EDGE_ENABLED_FAMILIES configured?)"
	}
	if cfgResp.StatusCode >= 300 {
		return "error: config failed (" + cfgResp.Status + ")"
	}
	return "ok"
}
