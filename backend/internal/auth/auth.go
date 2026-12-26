// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	RoleViewer   = "viewer"
	RoleOperator = "operator"
	// RoleAgent is for software that proposes work (an AI agent, a script): it can read and
	// submit events but can never approve, acknowledge, run an action or change configuration.
	RoleAgent      = "agent"
	RoleAdmin      = "admin"
	RoleSuperAdmin = "super_admin" // platform-level, not scoped to any one tenant
)

type Claims struct {
	Sub    string `json:"sub"`
	Tenant string `json:"tenant"`
	Role   string `json:"role"`
	Exp    int64  `json:"exp"`
	// JTI uniquely identifies this token so a single session can be revoked
	// (see store.Store.RevokeToken/IsTokenRevoked, checked by httpapi's
	// authn middleware) without invalidating every other token for the
	// same user.
	JTI string `json:"jti"`
	// KeyID is set only when the request authenticated with an API key
	// (never serialized, so it cannot ride inside a JWT). Key-authenticated
	// requests cannot manage API keys — see PermManageKeys use in httpapi.
	KeyID string `json:"-"`
}

type Manager struct{ Secret []byte }

func b64(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }
func (m Manager) sign(s string) string {
	h := hmac.New(sha256.New, m.Secret)
	h.Write([]byte(s))
	return b64(h.Sum(nil))
}
func newJTI() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return hex.EncodeToString([]byte(time.Now().String()))
	}
	return hex.EncodeToString(b)
}
func (m Manager) Issue(sub, tenant, role string, ttl time.Duration) (string, error) {
	header, _ := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	payload, _ := json.Marshal(Claims{Sub: sub, Tenant: tenant, Role: role, Exp: time.Now().Add(ttl).Unix(), JTI: newJTI()})
	unsigned := b64(header) + "." + b64(payload)
	return unsigned + "." + m.sign(unsigned), nil
}
func (m Manager) Verify(tok string) (Claims, error) {
	var c Claims
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return c, errors.New("invalid token")
	}
	unsigned := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(m.sign(unsigned)), []byte(parts[2])) {
		return c, errors.New("invalid signature")
	}
	p, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return c, err
	}
	if err = json.Unmarshal(p, &c); err != nil {
		return c, err
	}
	if c.Exp < time.Now().Unix() {
		return c, errors.New("token expired")
	}
	if c.Role == "" {
		c.Role = RoleViewer
	}
	return c, nil
}

// RoleRank orders roles for authorization checks.
func RoleRank(role string) int {
	switch role {
	case RoleSuperAdmin:
		return 4
	case RoleAdmin:
		return 3
	case RoleOperator:
		return 2
	case RoleViewer, RoleAgent:
		return 1
	default:
		return 0
	}
}

func HasRole(have, need string) bool {
	return RoleRank(have) >= RoleRank(need)
}

type Permission string

const (
	PermReadEvents  Permission = "events:read"
	PermWriteEvents Permission = "events:write"
	// PermProposeEvents lets a caller submit an event. It is deliberately separate from
	// PermWriteEvents, which also covers running an action by hand and replaying jobs.
	PermProposeEvents  Permission = "events:propose"
	PermAckEvents      Permission = "events:ack"
	PermReadPolicies   Permission = "policies:read"
	PermWritePolicies  Permission = "policies:write"
	PermSimulate       Permission = "simulate:run"
	PermVerifyAction   Permission = "actions:verify"
	PermPubSubPush     Permission = "pubsub:push"
	PermManageTenants  Permission = "tenants:manage"
	PermManageKeys     Permission = "apikeys:manage"
	PermManageWebhooks Permission = "webhooks:manage"
)

var rolePermissions = map[string][]Permission{
	RoleViewer:     {PermReadEvents, PermReadPolicies},
	RoleAgent:      {PermReadEvents, PermReadPolicies, PermProposeEvents},
	RoleOperator:   {PermReadEvents, PermWriteEvents, PermProposeEvents, PermAckEvents, PermReadPolicies, PermVerifyAction},
	RoleAdmin:      {PermReadEvents, PermWriteEvents, PermProposeEvents, PermAckEvents, PermReadPolicies, PermWritePolicies, PermSimulate, PermVerifyAction, PermPubSubPush, PermManageKeys, PermManageWebhooks},
	RoleSuperAdmin: {PermManageTenants},
}

func Can(role string, perm Permission) bool {
	for _, p := range rolePermissions[role] {
		if p == perm {
			return true
		}
	}
	return false
}

type ctxKey string

const claimsCtxKey ctxKey = "revati_claims"

func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, claimsCtxKey, c)
}

func ClaimsFromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(claimsCtxKey).(Claims)
	return c, ok
}

func Require(next http.Handler, perm Permission) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, ok := ClaimsFromContext(r.Context())
		if !ok || !Can(c.Role, perm) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "forbidden", "required": string(perm)})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func NormalizeRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case RoleAdmin, "reliability-admin", "administrator":
		return RoleAdmin
	case RoleOperator, "reliability-operator":
		return RoleOperator
	case RoleAgent:
		return RoleAgent
	case RoleViewer, "read-only", "readonly":
		return RoleViewer
	default:
		return RoleViewer
	}
}

func RoleFromGroups(groups []string, adminGroups, operatorGroups []string) string {
	set := map[string]struct{}{}
	for _, g := range groups {
		set[strings.ToLower(strings.TrimSpace(g))] = struct{}{}
	}
	for _, g := range adminGroups {
		if _, ok := set[strings.ToLower(strings.TrimSpace(g))]; ok {
			return RoleAdmin
		}
	}
	for _, g := range operatorGroups {
		if _, ok := set[strings.ToLower(strings.TrimSpace(g))]; ok {
			return RoleOperator
		}
	}
	return RoleViewer
}

func ParseCSVGroups(v string) []string {
	if v == "" {
		return nil
	}
	out := []string{}
	for _, p := range strings.Split(v, ",") {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func DemoRole(username string) string {
	if username == "admin" {
		return RoleAdmin
	}
	return RoleAdmin // demo user gets admin for PoV
}

type OIDCVerifier interface {
	VerifyIDToken(ctx context.Context, raw string) (sub, email string, groups []string, err error)
}
