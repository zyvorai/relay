// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package trace carries W3C Trace Context (the traceparent header) through Revati so one trace id
// follows an event from the request that created it to the action gateway call, the verification
// probe and the webhook that announce it. It propagates; it does not export spans. A collector
// or APM that understands traceparent can join Revati's outbound calls to the caller's trace.
package trace

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
)

// Header is the W3C header name.
const Header = "traceparent"

// TagKey is where an event keeps its trace context.
const TagKey = "traceparent"

type ctxKey struct{}

// Parent is a parsed traceparent.
type Parent struct {
	TraceID string // 32 lowercase hex
	SpanID  string // 16 lowercase hex
	Flags   string // 2 hex; bit 0 is "sampled"
}

// Parse validates a traceparent per the W3C spec (version 00 layout; unknown higher versions are
// accepted by their first four fields, ff is invalid, all-zero ids are invalid).
func Parse(h string) (Parent, bool) {
	h = strings.TrimSpace(h)
	parts := strings.Split(h, "-")
	if len(parts) < 4 {
		return Parent{}, false
	}
	ver, tid, sid, fl := parts[0], parts[1], parts[2], parts[3]
	if len(ver) != 2 || !isHex(ver) || ver == "ff" {
		return Parent{}, false
	}
	if ver == "00" && len(parts) != 4 {
		return Parent{}, false
	}
	if len(tid) != 32 || !isHex(tid) || allZero(tid) || len(sid) != 16 || !isHex(sid) || allZero(sid) || len(fl) != 2 || !isHex(fl) {
		return Parent{}, false
	}
	return Parent{TraceID: tid, SpanID: sid, Flags: fl}, true
}

// New starts a fresh trace (sampled).
func New() Parent { return Parent{TraceID: randHex(16), SpanID: randHex(8), Flags: "01"} }

// String renders the header value.
func (p Parent) String() string { return "00-" + p.TraceID + "-" + p.SpanID + "-" + p.Flags }

// Child keeps the trace and flags with a new span id, for an outbound call.
func (p Parent) Child() Parent { return Parent{TraceID: p.TraceID, SpanID: randHex(8), Flags: p.Flags} }

// WithHeader stores a traceparent in the context if it is valid; otherwise ctx is returned as is.
func WithHeader(ctx context.Context, h string) context.Context {
	if p, ok := Parse(h); ok {
		return context.WithValue(ctx, ctxKey{}, p)
	}
	return ctx
}

// FromContext returns the trace in ctx, if any.
func FromContext(ctx context.Context) (Parent, bool) {
	p, ok := ctx.Value(ctxKey{}).(Parent)
	return p, ok
}

// Inject adds a child traceparent for the context's trace to an outbound request. It does
// nothing when the context carries no trace, and never overwrites a header already set.
func Inject(ctx context.Context, h http.Header) {
	if h.Get(Header) != "" {
		return
	}
	if p, ok := FromContext(ctx); ok {
		h.Set(Header, p.Child().String())
	}
}

func isHex(s string) bool {
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func allZero(s string) bool { return strings.Trim(s, "0") == "" }

func randHex(n int) string {
	b := make([]byte, n)
	for {
		_, _ = rand.Read(b)
		s := hex.EncodeToString(b)
		if !allZero(s) {
			return s
		}
	}
}
