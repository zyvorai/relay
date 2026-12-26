// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

// API keys look like  zrk_<id>_<secret>
//
//	id      8 hex chars, public: used to look the key up (and shown in the UI)
//	secret  32 random bytes, base64url: shown once, only its SHA-256 is stored
//
// The secret is high-entropy random data, so a plain SHA-256 is sufficient
// (no password-style KDF needed) and keeps per-request verification cheap.
const APIKeyPrefix = "zrk_"

// IsAPIKey reports whether a bearer token is shaped like an API key (as
// opposed to a JWT), so authn can pick the right verifier.
func IsAPIKey(token string) bool { return strings.HasPrefix(token, APIKeyPrefix) }

// NewAPIKey generates a key. token is the full value to hand to the caller
// once; id and hash are what gets stored.
func NewAPIKey() (token, id, hash string, err error) {
	idb := make([]byte, 4)
	sec := make([]byte, 32)
	if _, err = rand.Read(idb); err != nil {
		return "", "", "", err
	}
	if _, err = rand.Read(sec); err != nil {
		return "", "", "", err
	}
	id = hex.EncodeToString(idb)
	secret := base64.RawURLEncoding.EncodeToString(sec)
	return APIKeyPrefix + id + "_" + secret, id, HashAPIKeySecret(secret), nil
}

// ParseAPIKey splits a token into its public id and secret.
func ParseAPIKey(token string) (id, secret string, err error) {
	rest, ok := strings.CutPrefix(token, APIKeyPrefix)
	if !ok {
		return "", "", errors.New("not an api key")
	}
	id, secret, ok = strings.Cut(rest, "_")
	if !ok || len(id) != 8 || secret == "" {
		return "", "", errors.New("malformed api key")
	}
	return id, secret, nil
}

func HashAPIKeySecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// VerifyAPIKeySecret compares in constant time.
func VerifyAPIKeySecret(secret, storedHash string) bool {
	return subtle.ConstantTimeCompare([]byte(HashAPIKeySecret(secret)), []byte(storedHash)) == 1
}

// APIKeyRole restricts which roles a key may carry. Keys never get the
// platform-level super_admin role, which stays interactive-only.
func ValidAPIKeyRole(role string) bool {
	switch role {
	case RoleViewer, RoleAgent, RoleOperator, RoleAdmin:
		return true
	}
	return false
}
