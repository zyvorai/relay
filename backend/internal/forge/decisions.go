// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package forge is a thin HTTP client for Forge Decision Records.
// AI recommends; a human freezes/attests — Relay never auto-acts from an Open record.
package forge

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
)

// Record is the Decision Record shape returned by Forge Zeus (snake_case __dict__).
type Record struct {
	ID                  string `json:"id"`
	Phase               string `json:"phase"`
	Decision            string `json:"decision"`
	Summary             string `json:"summary"`
	RecommendationText  string `json:"recommendation_text"`
	ActionType          string `json:"action_type"`
	ClientRequestID     string `json:"client_request_id"`
	Rationale           string `json:"rationale"`
}

// CreateRequest maps to POST /api/zeus/decisions (camelCase body).
type CreateRequest struct {
	Agent              string           `json:"agent"`
	Origin             string           `json:"origin"`
	Summary            string           `json:"summary"`
	RecommendationText string           `json:"recommendationText"`
	Evidence           []map[string]any `json:"evidence"`
	ActionType         string           `json:"actionType"`
	ClientRequestID    string           `json:"clientRequestId"`
}

// Decisions is the subset Relay needs from Forge.
type Decisions interface {
	Create(ctx context.Context, req CreateRequest) (Record, error)
	Get(ctx context.Context, id string) (Record, error)
}

// Client talks to Forge API gateway Decision Record routes.
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	User       string // X-Forge-User identity when gateway expects it via API key principal
}

// NewClient builds a client; BaseURL must be non-empty (e.g. http://forge-gateway:8000).
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		User: "zyvor-relay",
	}
}

// Configured reports whether Forge decisions can be used (fail-closed when false).
func (c *Client) Configured() bool {
	return c != nil && c.BaseURL != ""
}

func (c *Client) Create(ctx context.Context, req CreateRequest) (Record, error) {
	if !c.Configured() {
		return Record{}, fmt.Errorf("forge decisions: RELAY_FORGE_BASE_URL not configured")
	}
	if req.Agent == "" {
		req.Agent = "zyvor-relay"
	}
	if req.Origin == "" {
		req.Origin = "ApprovalGated"
	}
	if req.ActionType == "" {
		req.ActionType = "relay.act"
	}
	body, err := json.Marshal(req)
	if err != nil {
		return Record{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/zeus/decisions", bytes.NewReader(body))
	if err != nil {
		return Record{}, err
	}
	c.setHeaders(httpReq)
	httpReq.Header.Set("Content-Type", "application/json")
	return c.doRecord(httpReq)
}

func (c *Client) Get(ctx context.Context, id string) (Record, error) {
	if !c.Configured() {
		return Record{}, fmt.Errorf("forge decisions: RELAY_FORGE_BASE_URL not configured")
	}
	if id == "" {
		return Record{}, fmt.Errorf("forge decisions: empty record id")
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/zeus/decisions/"+url.PathEscape(id), nil)
	if err != nil {
		return Record{}, err
	}
	c.setHeaders(httpReq)
	return c.doRecord(httpReq)
}

func (c *Client) setHeaders(r *http.Request) {
	if c.APIKey != "" {
		r.Header.Set("Authorization", "Bearer "+c.APIKey)
	}
	if c.User != "" {
		r.Header.Set("X-Forge-User", c.User)
	}
}

func (c *Client) doRecord(req *http.Request) (Record, error) {
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return Record{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Record{}, fmt.Errorf("forge decisions: %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var rec Record
	if err := json.Unmarshal(raw, &rec); err != nil {
		return Record{}, err
	}
	if rec.ID == "" {
		return Record{}, fmt.Errorf("forge decisions: response missing id")
	}
	return rec, nil
}

// Approved reports whether a frozen record authorizes Relay to act.
func (r Record) Approved() bool {
	return strings.EqualFold(r.Phase, "Frozen") && strings.EqualFold(r.Decision, "Approved")
}

// Rejected reports whether a frozen record forbids action (Rejected or any other non-Approved freeze).
func (r Record) Rejected() bool {
	return strings.EqualFold(r.Phase, "Frozen") && !strings.EqualFold(r.Decision, "Approved")
}
