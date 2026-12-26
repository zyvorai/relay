// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// applyCategoryClient is used for best-effort relay-edge seed/config calls;
// short timeout since this must never block the API response for long.
var applyCategoryClient = &http.Client{Timeout: 5 * time.Second}

// applyCategory upserts the category's Policy, merges its action target into
// TenantSettings, and — when the category names a relay-edge family and the
// tenant has a RevatiEdgeBaseURL configured — best-effort seeds/enables that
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

	revatiEdgeBase := ""
	if cat.ActionTargetKey == "" {
		result["action_target"] = "skipped: no action target on this category"
	} else if s.Settings == nil {
		result["action_target"] = "skipped: settings unavailable"
	} else {
		cur, err := s.Settings.Get(r.Context(), t)
		if err != nil {
			result["action_target"] = "error: " + err.Error()
		} else {
			revatiEdgeBase = cur.Editable.RevatiEdgeBaseURL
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

	if cat.RevatiEdgeFamily == "" {
		result["relay_edge"] = "skipped: not applicable"
	} else if revatiEdgeBase == "" {
		result["relay_edge"] = "skipped: no relay-edge base url configured"
	} else {
		result["relay_edge"] = configureRevatiEdgeFamily(r.Context(), revatiEdgeBase, cat.RevatiEdgeFamily, true)
	}

	s.logAdminAudit(r, "category.apply", t, cat.ID, result)
	jsonOut(w, 200, result)
}

// purgeCategory reverses applyCategory's effect for this one category only,
// leaving every other category, the tenant's other events, and its
// settings untouched: deletes the bundled Policy, deletes every event
// matching that policy's event types (plus jobs/notifications/actions/
// verifications referencing them — see store.DeleteEventsByType), and
// best-effort disables the relay-edge family if one is configured. Requires
// {"confirm": "<id>"} matching the path id, like tenant purge/delete.
func (s *Server) purgeCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !confirmBody(r, id) {
		jsonOut(w, 400, map[string]any{"error": "request body must be {\"confirm\": \"" + id + "\"}"})
		return
	}
	t := tenant(r)
	cat, err := s.Service.Store.GetCategory(r.Context(), t, id)
	if err != nil {
		jsonOut(w, 404, map[string]any{"error": "category not found"})
		return
	}

	result := map[string]any{}

	policyID := cat.PolicyTemplate.ID
	if policyID == "" {
		policyID = cat.ID + "-policy"
	}
	if err := s.Service.Store.DeletePolicy(r.Context(), t, policyID); err != nil {
		result["policy"] = "error: " + err.Error()
	} else {
		result["policy"] = "ok"
	}

	if len(cat.PolicyTemplate.EventTypes) == 0 {
		result["events_deleted"] = 0
	} else if n, err := s.Service.Store.DeleteEventsByType(r.Context(), t, cat.PolicyTemplate.EventTypes); err != nil {
		result["events_deleted"] = "error: " + err.Error()
	} else {
		result["events_deleted"] = n
	}

	if cat.RevatiEdgeFamily == "" {
		result["relay_edge"] = "skipped: not applicable"
	} else if s.Settings == nil {
		result["relay_edge"] = "skipped: settings unavailable"
	} else if cur, err := s.Settings.Get(r.Context(), t); err != nil || cur.Editable.RevatiEdgeBaseURL == "" {
		result["relay_edge"] = "skipped: no relay-edge base url configured"
	} else {
		result["relay_edge"] = configureRevatiEdgeFamily(r.Context(), cur.Editable.RevatiEdgeBaseURL, cat.RevatiEdgeFamily, false)
	}

	s.logAdminAudit(r, "category.purge", t, cat.ID, result)
	jsonOut(w, 200, result)
}

// configureRevatiEdgeFamily best-effort calls a relay-edge instance's /seed
// (if present — only firewater has one today, a 404 there means "not
// applicable" rather than failure; skipped when disabling) then /config to
// enable or disable publishing.
func configureRevatiEdgeFamily(ctx context.Context, base, family string, publish bool) string {
	base = strings.TrimRight(base, "/")

	if publish {
		seedReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/"+family+"/seed", nil)
		if seedResp, err := applyCategoryClient.Do(seedReq); err == nil {
			_ = seedResp.Body.Close()
			if seedResp.StatusCode >= 500 {
				return "error: seed failed (" + seedResp.Status + ")"
			}
		}
	}

	cfgBody := strings.NewReader(fmt.Sprintf(`{"publish":%t}`, publish))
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
