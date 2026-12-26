// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

type OIDCConfig struct {
	Issuer         string
	ClientID       string
	ClientSecret   string
	RedirectURI    string
	Scopes         string
	RoleClaim      string
	AdminGroups    []string
	OperatorGroups []string
	Tenant         string
	HTTP           *http.Client
}

type OIDC struct {
	cfg    OIDCConfig
	mu     sync.RWMutex
	keys   map[string]*rsa.PublicKey
	loaded time.Time
	meta   oidcMeta
}

type oidcMeta struct {
	AuthorizationEndpoint string
	TokenEndpoint         string
	JWKSURI               string
	loaded                time.Time
}

func NewOIDC(cfg OIDCConfig) *OIDC {
	if cfg.RoleClaim == "" {
		cfg.RoleClaim = "groups"
	}
	if cfg.Scopes == "" {
		cfg.Scopes = "openid profile email"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = http.DefaultClient
	}
	return &OIDC{cfg: cfg, keys: map[string]*rsa.PublicKey{}}
}

func (o *OIDC) Enabled() bool {
	return o.cfg.Issuer != "" && o.cfg.ClientID != ""
}

// Reconfigure replaces OIDC settings and clears cached discovery/JWKS (admin Settings UX).
func (o *OIDC) Reconfigure(cfg OIDCConfig) {
	if cfg.RoleClaim == "" {
		cfg.RoleClaim = "groups"
	}
	if cfg.Scopes == "" {
		cfg.Scopes = "openid profile email"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = http.DefaultClient
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.cfg = cfg
	o.keys = map[string]*rsa.PublicKey{}
	o.meta = oidcMeta{}
	o.loaded = time.Time{}
}

func (o *OIDC) Config() map[string]any {
	if !o.Enabled() {
		return map[string]any{"enabled": false}
	}
	out := map[string]any{
		"enabled":      true,
		"issuer":       o.cfg.Issuer,
		"client_id":    o.cfg.ClientID,
		"scopes":       o.cfg.Scopes,
		"redirect_uri": o.cfg.RedirectURI,
		"browser":      o.cfg.RedirectURI != "",
	}
	if meta, err := o.discovery(context.Background()); err == nil {
		out["authorization_endpoint"] = meta.AuthorizationEndpoint
		out["token_endpoint"] = meta.TokenEndpoint
	}
	return out
}

func (o *OIDC) discovery(ctx context.Context) (oidcMeta, error) {
	o.mu.RLock()
	if time.Since(o.meta.loaded) < time.Hour && o.meta.AuthorizationEndpoint != "" {
		m := o.meta
		o.mu.RUnlock()
		return m, nil
	}
	o.mu.RUnlock()
	o.mu.Lock()
	defer o.mu.Unlock()
	if time.Since(o.meta.loaded) < time.Hour && o.meta.AuthorizationEndpoint != "" {
		return o.meta, nil
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(o.cfg.Issuer, "/")+"/.well-known/openid-configuration", nil)
	resp, err := o.cfg.HTTP.Do(req)
	if err != nil {
		return oidcMeta{}, err
	}
	defer resp.Body.Close()
	var raw struct {
		AuthorizationEndpoint string `json:"authorization_endpoint"`
		TokenEndpoint         string `json:"token_endpoint"`
		JWKSURI               string `json:"jwks_uri"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return oidcMeta{}, err
	}
	o.meta = oidcMeta{
		AuthorizationEndpoint: raw.AuthorizationEndpoint,
		TokenEndpoint:         raw.TokenEndpoint,
		JWKSURI:               raw.JWKSURI,
		loaded:                time.Now(),
	}
	return o.meta, nil
}

// ExchangeCode trades an authorization code (+ PKCE verifier) for tokens and returns the id_token.
func (o *OIDC) ExchangeCode(ctx context.Context, code, codeVerifier, redirectURI string) (idToken string, err error) {
	if !o.Enabled() {
		return "", errors.New("oidc not configured")
	}
	meta, err := o.discovery(ctx)
	if err != nil {
		return "", err
	}
	if meta.TokenEndpoint == "" {
		return "", errors.New("token_endpoint missing from discovery")
	}
	if redirectURI == "" {
		redirectURI = o.cfg.RedirectURI
	}
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("client_id", o.cfg.ClientID)
	if codeVerifier != "" {
		form.Set("code_verifier", codeVerifier)
	}
	if o.cfg.ClientSecret != "" {
		form.Set("client_secret", o.cfg.ClientSecret)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, meta.TokenEndpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := o.cfg.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("token exchange: %s %s", resp.Status, string(raw))
	}
	var tok struct {
		IDToken string `json:"id_token"`
	}
	if err = json.Unmarshal(raw, &tok); err != nil {
		return "", err
	}
	if tok.IDToken == "" {
		return "", errors.New("id_token missing from token response")
	}
	return tok.IDToken, nil
}

func (o *OIDC) VerifyIDToken(ctx context.Context, raw string) (sub, email string, groups []string, err error) {
	if !o.Enabled() {
		return "", "", nil, errors.New("oidc not configured")
	}
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return "", "", nil, errors.New("invalid id token")
	}
	headerBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return "", "", nil, err
	}
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err = json.Unmarshal(headerBytes, &header); err != nil {
		return "", "", nil, err
	}
	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", "", nil, err
	}
	var claims map[string]any
	if err = json.Unmarshal(payloadBytes, &claims); err != nil {
		return "", "", nil, err
	}
	if iss, _ := claims["iss"].(string); iss != o.cfg.Issuer {
		return "", "", nil, fmt.Errorf("issuer mismatch")
	}
	aud := claimStringSlice(claims["aud"])
	if !containsString(aud, o.cfg.ClientID) {
		return "", "", nil, errors.New("audience mismatch")
	}
	exp, _ := claims["exp"].(float64)
	if time.Now().Unix() >= int64(exp) {
		return "", "", nil, errors.New("token expired")
	}
	key, err := o.key(ctx, header.Kid)
	if err != nil {
		return "", "", nil, err
	}
	if err = verifyRS256(key, parts[0]+"."+parts[1], parts[2]); err != nil {
		return "", "", nil, err
	}
	sub, _ = claims["sub"].(string)
	email, _ = claims["email"].(string)
	groups = claimStringSlice(claims[o.cfg.RoleClaim])
	return sub, email, groups, nil
}

func (o *OIDC) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	o.mu.RLock()
	if time.Since(o.loaded) < time.Hour && o.keys[kid] != nil {
		k := o.keys[kid]
		o.mu.RUnlock()
		return k, nil
	}
	o.mu.RUnlock()
	o.mu.Lock()
	defer o.mu.Unlock()
	if time.Since(o.loaded) < time.Hour && o.keys[kid] != nil {
		return o.keys[kid], nil
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(o.cfg.Issuer, "/")+"/.well-known/openid-configuration", nil)
	resp, err := o.cfg.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var meta struct {
		JWKSURI string `json:"jwks_uri"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&meta); err != nil {
		return nil, err
	}
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, meta.JWKSURI, nil)
	resp, err = o.cfg.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var jwks struct {
		Keys []map[string]any `json:"keys"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&jwks); err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range jwks.Keys {
		if k["kty"] != "RSA" {
			continue
		}
		kidVal, _ := k["kid"].(string)
		nStr, _ := k["n"].(string)
		eStr, _ := k["e"].(string)
		pub, err := parseRSAPublic(nStr, eStr)
		if err != nil {
			continue
		}
		keys[kidVal] = pub
	}
	o.keys = keys
	o.loaded = time.Now()
	if o.keys[kid] == nil {
		return nil, fmt.Errorf("jwks key %q not found", kid)
	}
	return o.keys[kid], nil
}

func parseRSAPublic(nStr, eStr string) (*rsa.PublicKey, error) {
	nb, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, err
	}
	n := new(big.Int).SetBytes(nb)
	e := 0
	for _, b := range eb {
		e = e<<8 + int(b)
	}
	return &rsa.PublicKey{N: n, E: e}, nil
}

func claimStringSlice(v any) []string {
	switch x := v.(type) {
	case string:
		if x == "" {
			return nil
		}
		return []string{x}
	case []any:
		out := []string{}
		for _, item := range x {
			if s, ok := item.(string); ok && s != "" {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}

func containsString(xs []string, want string) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}
