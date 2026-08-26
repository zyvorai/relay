// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// RelayEvent mirrors backend/internal/domain.Event's JSON shape for POST /v1/events
// (see docs/FASAL_ACCOMMODATION.md #5 Step A).
type RelayEvent struct {
	Type           string         `json:"type"`
	Source         string         `json:"source,omitempty"`
	Severity       string         `json:"severity,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
	Data           map[string]any `json:"data,omitempty"`
}

// relayClient calls Relay's real, event-lifecycle-shaped API. POST /v1/events requires
// auth (backend/internal/httpapi/server.go:110-126): a Bearer token verified via OIDC,
// or in demo mode the literal "?token=demo-token" query param.
type relayClient struct {
	baseURL string
	token   string
	http    *http.Client
}

func (c *relayClient) AcceptEvent(ctx context.Context, e RelayEvent) error {
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	url := c.baseURL + "/v1/events"
	if c.token == "demo-token" {
		url += "?token=demo-token"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" && c.token != "demo-token" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("relay %s: %s", resp.Status, string(raw))
	}
	return nil
}
