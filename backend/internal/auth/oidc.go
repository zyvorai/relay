package auth

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"sync"
	"time"
)

type OIDCConfig struct {
	Issuer        string
	ClientID      string
	RoleClaim     string
	AdminGroups   []string
	OperatorGroups []string
	Tenant        string
	HTTP          *http.Client
}

type OIDC struct {
	cfg    OIDCConfig
	mu     sync.RWMutex
	keys   map[string]*rsa.PublicKey
	loaded time.Time
}

func NewOIDC(cfg OIDCConfig) *OIDC {
	if cfg.RoleClaim == "" {
		cfg.RoleClaim = "groups"
	}
	if cfg.HTTP == nil {
		cfg.HTTP = http.DefaultClient
	}
	return &OIDC{cfg: cfg, keys: map[string]*rsa.PublicKey{}}
}

func (o *OIDC) Enabled() bool {
	return o.cfg.Issuer != "" && o.cfg.ClientID != ""
}

func (o *OIDC) Config() map[string]any {
	if !o.Enabled() {
		return map[string]any{"enabled": false}
	}
	return map[string]any{
		"enabled":   true,
		"issuer":    o.cfg.Issuer,
		"client_id": o.cfg.ClientID,
	}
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
