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
	"os"
	"strings"
)

type Connector struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	URL         string                 `json:"url"`
	Method      string                 `json:"method"`
	Risk        string                 `json:"risk"`
	Toolset     string                 `json:"toolset"`
	Parameters  map[string]interface{} `json:"parameters"`
}
type connectorFile struct {
	Connectors []Connector `json:"connectors"`
}

func RegisterConnectors(r *Registry, path string, allowedHosts []string) error {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var f connectorFile
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	for _, c := range f.Connectors {
		c := c
		u, err := url.Parse(c.URL)
		if err != nil || !hostAllowed(u.Hostname(), allowedHosts) {
			return fmt.Errorf("connector %s host not allowlisted", c.Name)
		}
		if c.Risk == "" {
			c.Risk = "external"
		}
		if c.Toolset == "" {
			c.Toolset = "connectors"
		}
		if c.Method == "" {
			c.Method = http.MethodPost
		}
		if c.Parameters == nil {
			c.Parameters = objectProps(map[string]interface{}{"payload": map[string]interface{}{"type": "object"}})
		}
		r.Register(Tool{Name: c.Name, Description: c.Description, Risk: c.Risk, Toolset: c.Toolset, Parameters: c.Parameters, Handler: func(ctx context.Context, args json.RawMessage) (interface{}, error) {
			u, err := url.Parse(c.URL)
			if err != nil {
				return nil, err
			}
			if err := validateOutboundURL(u, allowedHosts); err != nil {
				return nil, err
			}
			if _, err := resolvePublicIPs(ctx, u.Hostname()); err != nil {
				return nil, err
			}
			req, err := http.NewRequestWithContext(ctx, strings.ToUpper(c.Method), c.URL, bytes.NewReader(args))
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
	return nil
}
