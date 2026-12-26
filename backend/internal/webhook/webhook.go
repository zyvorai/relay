// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package webhook signs and sends Revati's outbound webhooks.
//
// Signing follows the Standard Webhooks specification (standardwebhooks.com), so receivers can
// verify with any of the published libraries instead of ours: three headers, webhook-id,
// webhook-timestamp and webhook-signature, where the signature is "v1," followed by the base64
// HMAC-SHA256 of "<id>.<timestamp>.<body>" under the endpoint secret.
package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"io"
	"net"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// SecretPrefix marks a secret; the rest is base64 of 32 random bytes.
const SecretPrefix = "whsec_"

// Tolerance is how far a timestamp may be from the verifier's clock.
const Tolerance = 5 * time.Minute

// Topics are the events a subscription can ask for. Nothing outside this list is ever sent.
var Topics = []string{
	"event.accepted",
	"event.notified",
	"event.acknowledged",
	"event.escalated",
	"event.failed",
	"event.rejected",
	"event.suppressed",
	"approval.approved",
	"action.requested",
	"action.executed",
	"action.failed",
	"verification.verified",
	"verification.failed",
	"compensation.executed",
	"compensation.failed",
	"webhook.test",
}

// NewSecret returns a fresh signing secret.
func NewSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return SecretPrefix + base64.StdEncoding.EncodeToString(b), nil
}

func key(secret string) ([]byte, error) {
	raw := strings.TrimPrefix(secret, SecretPrefix)
	k, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(k) == 0 {
		return nil, errors.New("malformed webhook secret")
	}
	return k, nil
}

// Sign returns the webhook-signature header value for a message.
func Sign(secret, id string, ts time.Time, body []byte) (string, error) {
	k, err := key(secret)
	if err != nil {
		return "", err
	}
	m := hmac.New(sha256.New, k)
	fmt.Fprintf(m, "%s.%d.", id, ts.Unix())
	m.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(m.Sum(nil)), nil
}

// Verify checks headers against a body the way a receiver should: timestamp within Tolerance
// and at least one space-separated signature matching, compared in constant time. It is used by
// our tests and exported for Go receivers.
func Verify(secret string, h http.Header, body []byte, now time.Time) error {
	id, tsRaw, sigs := h.Get("webhook-id"), h.Get("webhook-timestamp"), h.Get("webhook-signature")
	if id == "" || tsRaw == "" || sigs == "" {
		return errors.New("missing webhook headers")
	}
	sec, err := strconv.ParseInt(tsRaw, 10, 64)
	if err != nil {
		return errors.New("bad webhook-timestamp")
	}
	ts := time.Unix(sec, 0)
	if d := now.Sub(ts); d > Tolerance || d < -Tolerance {
		return errors.New("webhook timestamp outside tolerance")
	}
	want, err := Sign(secret, id, ts, body)
	if err != nil {
		return err
	}
	for _, got := range strings.Fields(sigs) {
		if subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1 {
			return nil
		}
	}
	return errors.New("no matching signature")
}

// Matches reports whether a subscription pattern selects a topic. A pattern is an exact topic,
// "*" for everything, or a path.Match glob such as "verification.*".
func Matches(patterns []string, topic string) bool {
	for _, p := range patterns {
		if p == "*" || p == topic {
			return true
		}
		if ok, _ := path.Match(p, topic); ok {
			return true
		}
	}
	return false
}

// ValidatePatterns rejects a subscription that could never match any topic.
func ValidatePatterns(patterns []string) error {
	if len(patterns) == 0 {
		return errors.New("events must list at least one topic or pattern (use \"*\" for all)")
	}
	for _, p := range patterns {
		if _, err := path.Match(p, ""); err != nil {
			return fmt.Errorf("bad pattern %q", p)
		}
		hit := false
		for _, t := range Topics {
			if Matches([]string{p}, t) {
				hit = true
				break
			}
		}
		if !hit {
			return fmt.Errorf("pattern %q matches no topic; topics are %s", p, strings.Join(Topics, ", "))
		}
	}
	return nil
}

// ValidateURL accepts http and https endpoints with a host and no embedded credentials.
func ValidateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return errors.New("url must be an absolute http(s) URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	if u.User != nil {
		return errors.New("url must not contain credentials; Revati signs requests instead")
	}
	return nil
}

// blockedAddr is refused at connect time. Private and loopback addresses are allowed on
// purpose, since an on-premises receiver usually lives on one; link-local is not, because that
// is where cloud metadata services answer.
func blockedAddr(ip net.IP) bool {
	return ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() || ip.IsMulticast()
}

// NewClient returns an HTTP client that never follows redirects and refuses link-local targets,
// checked on the resolved address so DNS cannot sidestep it.
func NewClient(timeout time.Duration) *http.Client {
	d := &net.Dialer{
		Timeout: 5 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip != nil && blockedAddr(ip) {
				return errors.New("webhook target address is not allowed")
			}
			return nil
		},
	}
	return &http.Client{
		Timeout:       timeout,
		Transport:     &http.Transport{DialContext: d.DialContext, DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Result is what one delivery attempt produced.
type Result struct {
	Status int
	Body   string // first bytes of the response, for the delivery log
}

// Send posts one signed message. A non-2xx answer is returned as an error alongside the Result
// so the caller can both log the response and retry.
func Send(ctx context.Context, c *http.Client, url, secret, id string, ts time.Time, body []byte) (Result, error) {
	sig, err := Sign(secret, id, ts, body)
	if err != nil {
		return Result{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(body)))
	if err != nil {
		return Result{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zyvor-revati-webhooks/1")
	req.Header.Set("webhook-id", id)
	req.Header.Set("webhook-timestamp", strconv.FormatInt(ts.Unix(), 10))
	req.Header.Set("webhook-signature", sig)
	trace.Inject(ctx, req.Header)
	resp, err := c.Do(req)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	res := Result{Status: resp.StatusCode, Body: string(raw)}
	if resp.StatusCode/100 != 2 {
		return res, fmt.Errorf("endpoint answered %d", resp.StatusCode)
	}
	return res, nil
}
