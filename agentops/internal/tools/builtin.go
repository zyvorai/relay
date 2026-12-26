// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/skills"
	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
)

func objectProps(props map[string]interface{}, required ...string) map[string]interface{} {
	m := map[string]interface{}{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}
func RegisterBuiltins(r *Registry, s *state.Store, sk *skills.Store, allowedHosts []string) {
	r.Register(Tool{Name: "incident_list", Description: "List current incidents.", Risk: "read", Toolset: "incidents", Parameters: objectProps(map[string]interface{}{}), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) { return s.Incidents(), nil }})
	r.Register(Tool{Name: "incident_get", Description: "Get one incident by ID.", Risk: "read", Toolset: "incidents", Parameters: objectProps(map[string]interface{}{"id": map[string]interface{}{"type": "string"}}, "id"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		i, ok := s.GetIncident(a.ID)
		if !ok {
			return nil, fmt.Errorf("incident not found")
		}
		return i, nil
	}})
	r.Register(Tool{Name: "incident_update", Description: "Update incident status, owner, summary or recommended actions.", Risk: "write", Toolset: "incidents", Parameters: objectProps(map[string]interface{}{"id": map[string]interface{}{"type": "string"}, "status": map[string]interface{}{"type": "string"}, "owner": map[string]interface{}{"type": "string"}, "summary": map[string]interface{}{"type": "string"}, "recommended_actions": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}}}, "id"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct {
			ID, Status, Owner, Summary string
			RecommendedActions         []string `json:"recommended_actions"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		i, ok := s.GetIncident(a.ID)
		if !ok {
			return nil, fmt.Errorf("incident not found")
		}
		if a.Status != "" {
			i.Status = a.Status
		}
		if a.Owner != "" {
			i.Owner = a.Owner
		}
		if a.Summary != "" {
			i.Summary = a.Summary
		}
		if a.RecommendedActions != nil {
			i.RecommendedActions = a.RecommendedActions
		}
		i.Audit = append(i.Audit, state.AuditEntry{At: time.Now().UTC(), Actor: "agent", Action: "incident.updated"})
		if err := s.PutIncident(i); err != nil {
			return nil, err
		}
		return i, nil
	}})
	r.Register(Tool{Name: "memory_get", Description: "Read a durable operational memory value.", Risk: "read", Toolset: "memory", Parameters: objectProps(map[string]interface{}{"key": map[string]interface{}{"type": "string"}}, "key"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct {
			Key string `json:"key"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		v, ok := s.MemoryGet(a.Key)
		if !ok {
			return map[string]interface{}{"found": false}, nil
		}
		return v, nil
	}})
	r.Register(Tool{Name: "memory_put", Description: "Store a concise durable operational fact or learned procedure pointer.", Risk: "write", Toolset: "memory", Parameters: objectProps(map[string]interface{}{"key": map[string]interface{}{"type": "string"}, "value": map[string]interface{}{"type": "string"}}, "key", "value"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct{ Key, Value string }
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		if len(a.Value) > 2000 {
			return nil, fmt.Errorf("memory value exceeds 2000 characters")
		}
		if err := s.MemoryPut(a.Key, a.Value); err != nil {
			return nil, err
		}
		return map[string]interface{}{"stored": true, "key": a.Key}, nil
	}})
	r.Register(Tool{Name: "skill_load", Description: "Load an on-demand procedural skill by name.", Risk: "read", Toolset: "skills", Parameters: objectProps(map[string]interface{}{"name": map[string]interface{}{"type": "string"}}, "name"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct {
			Name string `json:"name"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		return sk.Load(a.Name)
	}})
	r.Register(Tool{Name: "webhook_post", Description: "POST a JSON payload to an allowlisted external webhook or action endpoint.", Risk: "external", Toolset: "actions", Parameters: objectProps(map[string]interface{}{"url": map[string]interface{}{"type": "string"}, "payload": map[string]interface{}{"type": "object"}}, "url", "payload"), Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
		var a struct {
			URL     string                 `json:"url"`
			Payload map[string]interface{} `json:"payload"`
		}
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, err
		}
		u, err := url.Parse(a.URL)
		if err != nil {
			return nil, fmt.Errorf("invalid URL")
		}
		if err := validateOutboundURL(u, allowedHosts); err != nil {
			return nil, err
		}
		if _, err := resolvePublicIPs(ctx, u.Hostname()); err != nil {
			return nil, err
		}
		b, _ := json.Marshal(a.Payload)
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.URL, bytes.NewReader(b))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := safeHTTPClient(allowedHosts).Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		rb, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return map[string]interface{}{"status": resp.StatusCode, "body": string(rb)}, nil
	}})
}
func hostAllowed(host string, allowed []string) bool {
	if len(allowed) == 0 {
		return false
	}
	host = strings.ToLower(host)
	for _, a := range allowed {
		a = strings.ToLower(strings.TrimSpace(a))
		if host == a || strings.HasSuffix(host, "."+a) {
			return true
		}
	}
	return false
}
