// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package replylink signs the "acknowledge" links put in notifications.
//
// A link carries the tenant, the event, who it was sent to, and an expiry, under an HMAC. It can do
// exactly one thing: acknowledge that one event. It cannot approve an action, reject one, or read
// anything beyond the event's type and state, so a forwarded or leaked link can at worst stop a
// page from escalating, and it stops working when it expires.
package replylink

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// DefaultTTL is how long a link stays valid: long enough to outlast a typical escalation chain.
const DefaultTTL = 24 * time.Hour

// Claims is what a valid link says.
type Claims struct {
	Tenant string    `json:"t"`
	Event  string    `json:"e"`
	Who    string    `json:"w,omitempty"` // contact the page was sent to, when there was one
	Expiry time.Time `json:"-"`
	Exp    int64     `json:"x"`
}

var ErrInvalid = errors.New("this link is not valid")
var ErrExpired = errors.New("this link has expired")

// MinSecret is the shortest signing secret accepted. The built-in default secret is rejected as
// well, because anyone who has read the source could then forge links.
const MinSecret = 16

// Usable reports whether secret is fit to sign links.
func Usable(secret []byte) bool {
	return len(secret) >= MinSecret && string(secret) != "change-me-in-production"
}

// key derives the link-signing key from the server secret, so a link can never be replayed as, or
// confused with, anything else the secret signs.
func key(secret []byte) []byte {
	m := hmac.New(sha256.New, secret)
	m.Write([]byte("revati/reply-link/v1"))
	return m.Sum(nil)
}

func mac(secret, payload []byte) []byte {
	m := hmac.New(sha256.New, key(secret))
	m.Write(payload)
	return m.Sum(nil)
}

// Sign returns a link token for c valid until now+ttl.
func Sign(secret []byte, c Claims, now time.Time, ttl time.Duration) (string, error) {
	if !Usable(secret) {
		return "", errors.New("signing secret is too weak for reply links")
	}
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	c.Exp = now.Add(ttl).Unix()
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(raw) + "." + enc.EncodeToString(mac(secret, raw)), nil
}

// Verify checks the signature and expiry. The signature is checked first, so an unsigned token
// reveals nothing, not even whether it has expired.
func Verify(secret []byte, token string, now time.Time) (Claims, error) {
	var c Claims
	if !Usable(secret) {
		return c, ErrInvalid
	}
	body, sig, ok := strings.Cut(token, ".")
	if !ok || len(token) > 1024 {
		return c, ErrInvalid
	}
	enc := base64.RawURLEncoding
	raw, err := enc.DecodeString(body)
	if err != nil {
		return c, ErrInvalid
	}
	got, err := enc.DecodeString(sig)
	if err != nil || !hmac.Equal(got, mac(secret, raw)) {
		return c, ErrInvalid
	}
	if err := json.Unmarshal(raw, &c); err != nil || c.Tenant == "" || c.Event == "" {
		return Claims{}, ErrInvalid
	}
	c.Expiry = time.Unix(c.Exp, 0).UTC()
	if !now.Before(c.Expiry) {
		return Claims{}, ErrExpired
	}
	return c, nil
}
