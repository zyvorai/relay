// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package trace

import (
	"context"
	"net/http"
	"testing"
)

const good = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01" // the W3C spec's own example

func TestParseSpecExampleAndRejections(t *testing.T) {
	p, ok := Parse(good)
	if !ok || p.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || p.SpanID != "00f067aa0ba902b7" || p.Flags != "01" {
		t.Fatalf("%+v %v", p, ok)
	}
	if p.String() != good {
		t.Fatalf("round trip: %s", p.String())
	}
	for _, bad := range []string{
		"", "garbage", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7", // missing flags
		"ff-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01",       // version ff
		"00-00000000000000000000000000000000-00f067aa0ba902b7-01",       // zero trace id
		"00-4bf92f3577b34da6a3ce929d0e0e4736-0000000000000000-01",       // zero span id
		"00-4BF92F3577B34DA6A3CE929D0E0E4736-00f067aa0ba902b7-01",       // uppercase
		"00-4bf92f3577b34da6a3ce929d0e0e47-00f067aa0ba902b7-01",         // short trace id
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-extra", // v00 with extra field
		"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-0z",       // non-hex flags
	} {
		if _, ok := Parse(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
	// A future version may add fields; the first four are still read.
	if _, ok := Parse("01-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01-more"); !ok {
		t.Error("future version with extra fields should parse")
	}
}

func TestNewAndChild(t *testing.T) {
	a, b := New(), New()
	if _, ok := Parse(a.String()); !ok || a.TraceID == b.TraceID {
		t.Fatalf("new traces must be valid and distinct: %v %v", a, b)
	}
	c := a.Child()
	if c.TraceID != a.TraceID || c.SpanID == a.SpanID || c.Flags != a.Flags {
		t.Fatalf("child %+v of %+v", c, a)
	}
}

func TestInject(t *testing.T) {
	h := http.Header{}
	Inject(context.Background(), h)
	if h.Get(Header) != "" {
		t.Fatal("no trace in context must add nothing")
	}
	ctx := WithHeader(context.Background(), good)
	Inject(ctx, h)
	p, ok := Parse(h.Get(Header))
	if !ok || p.TraceID != "4bf92f3577b34da6a3ce929d0e0e4736" || p.SpanID == "00f067aa0ba902b7" {
		t.Fatalf("injected %q", h.Get(Header))
	}
	before := h.Get(Header)
	Inject(ctx, h)
	if h.Get(Header) != before {
		t.Fatal("an existing header must not be overwritten")
	}
	if got := WithHeader(context.Background(), "junk"); got != context.Background() {
		t.Fatal("an invalid header must not enter the context")
	}
}
