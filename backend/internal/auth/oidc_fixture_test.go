// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Fixture JWKS IdP — proves /v1/auth/oidc/config + VerifyIDToken path without a browser redirect.
func TestOIDCFixtureJWKS(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	kid := "test-key-1"
	n := base64.RawURLEncoding.EncodeToString(key.N.Bytes())
	e := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes())

	var issuer string
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"jwks_uri": issuer + "/jwks"})
	})
	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"keys": []map[string]any{{
				"kty": "RSA", "kid": kid, "use": "sig", "alg": "RS256", "n": n, "e": e,
			}},
		})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	issuer = srv.URL

	oidc := NewOIDC(OIDCConfig{
		Issuer: issuer, ClientID: "revati-pilot", RoleClaim: "groups",
		AdminGroups: []string{"revati-admins"}, HTTP: srv.Client(),
	})
	cfg := oidc.Config()
	if cfg["enabled"] != true || cfg["issuer"] != issuer {
		t.Fatalf("config %#v", cfg)
	}

	now := time.Now().Unix()
	payload := map[string]any{
		"iss": issuer, "aud": "revati-pilot", "sub": "user-1", "email": "op@farm.example",
		"groups": []string{"revati-admins"}, "exp": float64(now + 3600), "iat": float64(now),
	}
	tok, err := signRS256(key, kid, payload)
	if err != nil {
		t.Fatal(err)
	}
	sub, email, groups, err := oidc.VerifyIDToken(context.Background(), tok)
	if err != nil {
		t.Fatal(err)
	}
	if sub != "user-1" || email != "op@farm.example" || len(groups) != 1 || groups[0] != "revati-admins" {
		t.Fatalf("sub=%s email=%s groups=%v", sub, email, groups)
	}

	// Bad audience rejected
	badAud := map[string]any{
		"iss": issuer, "aud": "other", "sub": "x", "exp": float64(now + 3600),
	}
	badTok, _ := signRS256(key, kid, badAud)
	if _, _, _, err := oidc.VerifyIDToken(context.Background(), badTok); err == nil {
		t.Fatal("expected audience mismatch")
	}
}

func signRS256(key *rsa.PrivateKey, kid string, claims map[string]any) (string, error) {
	hb, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": kid})
	pb, _ := json.Marshal(claims)
	h := base64.RawURLEncoding.EncodeToString(hb)
	p := base64.RawURLEncoding.EncodeToString(pb)
	signed := h + "." + p
	sum := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return signed + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}
