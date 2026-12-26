// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package verify provides telemetry-backed verification probes for Revati.
package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"io"
	"net/http"
	"strings"
	"time"
)

// Spec describes an HTTP probe that must succeed before an action is verified.
type Spec struct {
	URL          string `json:"url"`
	Method       string `json:"method,omitempty"` // GET (default) or POST
	Body         string `json:"body,omitempty"`
	ExpectStatus int    `json:"expect_status,omitempty"`
	Expect       string `json:"expect,omitempty"`    // substring that must appear in the response body
	JSONPath     string `json:"json_path,omitempty"` // simple $.a.b path; compared to Expect when both set
}

// Result is evidence captured from a successful probe.
type Result struct {
	URL          string `json:"url"`
	StatusCode   int    `json:"status_code"`
	BodySnippet  string `json:"body_snippet,omitempty"`
	MatchedPath  string `json:"matched_path,omitempty"`
	MatchedValue string `json:"matched_value,omitempty"`
}

// Probe runs Spec against the given HTTP client (or a short-timeout default).
func Probe(ctx context.Context, client *http.Client, spec Spec) (Result, error) {
	if strings.TrimSpace(spec.URL) == "" {
		return Result{}, fmt.Errorf("verification probe: url required")
	}
	method := strings.ToUpper(strings.TrimSpace(spec.Method))
	if method == "" {
		method = http.MethodGet
	}
	wantStatus := spec.ExpectStatus
	if wantStatus == 0 {
		wantStatus = http.StatusOK
	}
	var bodyReader io.Reader
	if spec.Body != "" {
		bodyReader = bytes.NewReader([]byte(spec.Body))
	}
	req, err := http.NewRequestWithContext(ctx, method, spec.URL, bodyReader)
	if err != nil {
		return Result{}, err
	}
	if bodyReader != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	trace.Inject(ctx, req.Header)
	c := client
	if c == nil {
		c = &http.Client{Timeout: 8 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("verification probe: %w", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	snippet := string(raw)
	if len(snippet) > 512 {
		snippet = snippet[:512]
	}
	out := Result{URL: spec.URL, StatusCode: resp.StatusCode, BodySnippet: snippet}
	if resp.StatusCode != wantStatus {
		return out, fmt.Errorf("verification probe: status %d want %d body=%s", resp.StatusCode, wantStatus, snippet)
	}
	if spec.JSONPath != "" {
		val, err := lookupJSONPath(raw, spec.JSONPath)
		if err != nil {
			return out, fmt.Errorf("verification probe: json_path %s: %w", spec.JSONPath, err)
		}
		out.MatchedPath = spec.JSONPath
		out.MatchedValue = val
		if spec.Expect != "" && val != spec.Expect {
			return out, fmt.Errorf("verification probe: json_path %s got %q want %q", spec.JSONPath, val, spec.Expect)
		}
		return out, nil
	}
	if spec.Expect != "" && !strings.Contains(string(raw), spec.Expect) {
		return out, fmt.Errorf("verification probe: body missing expect %q", spec.Expect)
	}
	return out, nil
}

// SpecFromEvent builds a Spec from event data.verification_probe and/or a default URL.
func SpecFromEvent(data map[string]any, defaultURL string) (Spec, bool) {
	var spec Spec
	if data != nil {
		if raw, ok := data["verification_probe"]; ok && raw != nil {
			switch v := raw.(type) {
			case string:
				if strings.TrimSpace(v) != "" {
					spec.URL = strings.TrimSpace(v)
				}
			case map[string]any:
				b, _ := json.Marshal(v)
				_ = json.Unmarshal(b, &spec)
			}
		}
	}
	if spec.URL == "" {
		spec.URL = strings.TrimSpace(defaultURL)
	}
	if spec.URL == "" {
		return Spec{}, false
	}
	return spec, true
}

func lookupJSONPath(raw []byte, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" || path == "$" {
		return strings.TrimSpace(string(raw)), nil
	}
	if !strings.HasPrefix(path, "$.") {
		return "", fmt.Errorf("unsupported path %q (use $.field.nested)", path)
	}
	parts := strings.Split(strings.TrimPrefix(path, "$."), ".")
	var cur any
	if err := json.Unmarshal(raw, &cur); err != nil {
		return "", err
	}
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return "", fmt.Errorf("not an object at %s", p)
		}
		cur, ok = m[p]
		if !ok {
			return "", fmt.Errorf("missing key %s", p)
		}
	}
	switch x := cur.(type) {
	case string:
		return x, nil
	case float64:
		if x == float64(int64(x)) {
			return fmt.Sprintf("%d", int64(x)), nil
		}
		return fmt.Sprintf("%v", x), nil
	case bool:
		return fmt.Sprintf("%v", x), nil
	case nil:
		return "", nil
	default:
		b, _ := json.Marshal(x)
		return string(b), nil
	}
}
