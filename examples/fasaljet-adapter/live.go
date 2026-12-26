// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// liveClient calls a customer FasalJet / controller HTTP API.
// Command mapping is configurable; credentials never leave this process.
type liveClient struct {
	baseURL    string
	apiKey     string
	apiKeyHdr  string
	http       *http.Client
	cmdPaths   map[string]string // command → path template under base
}

func newLiveClient() *liveClient {
	base := strings.TrimRight(env("FASALJET_API_BASE_URL", ""), "/")
	if base == "" {
		return nil
	}
	hdr := env("FASALJET_API_KEY_HEADER", "Authorization")
	key := env("FASALJET_API_KEY", "")
	if key != "" && strings.EqualFold(hdr, "Authorization") && !strings.HasPrefix(strings.ToLower(key), "bearer ") {
		key = "Bearer " + key
	}
	return &liveClient{
		baseURL:   base,
		apiKey:    key,
		apiKeyHdr: hdr,
		http:      &http.Client{Timeout: 20 * time.Second},
		cmdPaths: map[string]string{
			"irrigation.start":  env("FASALJET_PATH_IRRIGATION_START", "/v1/irrigation/start"),
			"irrigation.stop":   env("FASALJET_PATH_IRRIGATION_STOP", "/v1/irrigation/stop"),
			"fertigation.start": env("FASALJET_PATH_FERTIGATION_START", "/v1/fertigation/start"),
			"inspection.create": env("FASALJET_PATH_INSPECTION", "/v1/inspections"),
		},
	}
}

func (c *liveClient) execute(idemKey string, in actionIn) (result, error) {
	path := c.cmdPaths[in.Command]
	if path == "" {
		path = env("FASALJET_PATH_DEFAULT", "/v1/commands")
	}
	body := map[string]any{
		"command":         in.Command,
		"payload":         in.Payload,
		"action_id":       in.ActionID,
		"event_id":        in.EventID,
		"idempotency_key": idemKey,
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", idemKey)
	if c.apiKey != "" {
		req.Header.Set(c.apiKeyHdr, c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return result{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode/100 != 2 {
		return result{}, fmt.Errorf("fasaljet %s: %s", resp.Status, string(raw))
	}
	providerID := resp.Header.Get("X-Action-ID")
	if providerID == "" {
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		if id, ok := out["id"].(string); ok {
			providerID = id
		}
	}
	if providerID == "" {
		providerID = "fj_" + idemKey
	}
	return result{
		ProviderID: providerID,
		State:      "executed",
		Command:    in.Command,
		Evidence: map[string]any{
			"adapter": "fasaljet-live",
			"path":    path,
			"body":    json.RawMessage(raw),
		},
		At: time.Now().UTC(),
	}, nil
}

type actionIn struct {
	ActionID string         `json:"action_id"`
	EventID  string         `json:"event_id"`
	Command  string         `json:"command"`
	Payload  map[string]any `json:"payload"`
}
