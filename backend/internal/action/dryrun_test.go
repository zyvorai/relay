// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package action

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

type gw struct {
	srv       *httptest.Server
	executes  atomic.Int32
	dryRuns   atomic.Int32
	lastBody  map[string]any
	lastHdr   http.Header
	dryStatus int
	dryBody   string
}

func newGW(t *testing.T) *gw {
	t.Helper()
	g := &gw{dryStatus: 200, dryBody: `{"dry_run":true,"would_execute":true,"summary":"would open valve A4","affected":[{"kind":"valve","id":"A4","change":"closed -> open"}],"warnings":["pump P1 shares the line"]}`}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/actions", func(w http.ResponseWriter, r *http.Request) {
		g.executes.Add(1)
		_, _ = w.Write([]byte(`{"provider_id":"p","state":"executed"}`))
	})
	mux.HandleFunc("POST /v1/actions/dry-run", func(w http.ResponseWriter, r *http.Request) {
		g.dryRuns.Add(1)
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &g.lastBody)
		g.lastHdr = r.Header.Clone()
		w.WriteHeader(g.dryStatus)
		_, _ = w.Write([]byte(g.dryBody))
	})
	g.srv = httptest.NewServer(mux)
	t.Cleanup(g.srv.Close)
	return g
}

var intent = domain.ActionIntent{ID: "act_1", TenantID: "t1", EventID: "e1", Target: "farm", Command: "valve.open", IdempotencyKey: "action/e1/open", Payload: map[string]any{"zone": "A4"}}

func TestDryRunAsksTheGatewayWithoutExecutingAnything(t *testing.T) {
	g := newGW(t)
	h := NewHTTPExecutor("t1", map[string]string{"farm": g.srv.URL + "/v1/actions"}, false)
	res, err := h.DryRun(context.Background(), intent)
	if err != nil {
		t.Fatal(err)
	}
	if g.executes.Load() != 0 || g.dryRuns.Load() != 1 {
		t.Fatalf("a preview must never reach the real action endpoint: executes=%d dryRuns=%d", g.executes.Load(), g.dryRuns.Load())
	}
	if !res.DryRun || !res.WouldExecute || res.Summary != "would open valve A4" || len(res.Affected) != 1 || res.Affected[0].ID != "A4" || res.Warnings[0] != "pump P1 shares the line" {
		t.Fatalf("result: %+v", res)
	}
	if g.lastHdr.Get("X-Revati-Dry-Run") != "true" || g.lastBody["dry_run"] != true || g.lastBody["command"] != "valve.open" {
		t.Fatalf("the request must say it is a dry run: hdr=%v body=%v", g.lastHdr, g.lastBody)
	}
	if g.lastHdr.Get("Idempotency-Key") != "" {
		t.Fatal("a preview must not carry the action's idempotency key")
	}
}

func TestDryRunIgnoresAnAnswerThatDoesNotConfirmItWasADryRun(t *testing.T) {
	g := newGW(t)
	g.dryBody = `{"provider_id":"p","state":"executed"}` // an action endpoint answering at that path
	h := NewHTTPExecutor("t1", map[string]string{"farm": g.srv.URL + "/v1/actions"}, false)
	_, err := h.DryRun(context.Background(), intent)
	if err == nil || !strings.Contains(err.Error(), "did not confirm a dry run") {
		t.Fatalf("an unconfirmed answer must be rejected loudly: %v", err)
	}
}

func TestDryRunUnsupportedTargetsAreAnExpectedAnswer(t *testing.T) {
	g := newGW(t)
	for _, status := range []int{404, 405, 501} {
		g.dryStatus = status
		h := NewHTTPExecutor("t1", map[string]string{"farm": g.srv.URL + "/v1/actions"}, false)
		if _, err := h.DryRun(context.Background(), intent); !errors.Is(err, ErrDryRunUnsupported) {
			t.Errorf("status %d: got %v, want ErrDryRunUnsupported", status, err)
		}
	}
	g.dryStatus = 500
	h := NewHTTPExecutor("t1", map[string]string{"farm": g.srv.URL + "/v1/actions"}, false)
	if _, err := h.DryRun(context.Background(), intent); err == nil || errors.Is(err, ErrDryRunUnsupported) {
		t.Fatalf("a 500 is a real error, not 'unsupported': %v", err)
	}
}

func TestDryRunOnlyPreviewsTheDocumentedEndpointShape(t *testing.T) {
	g := newGW(t)
	for name, target := range map[string]string{
		"custom path":  g.srv.URL + "/custom/exec",
		"root":         g.srv.URL,
		"other scheme": "ftp://example.com/v1/actions",
	} {
		h := NewHTTPExecutor("t1", map[string]string{"farm": target}, false)
		if _, err := h.DryRun(context.Background(), intent); !errors.Is(err, ErrDryRunUnsupported) {
			t.Errorf("%s: got %v, want unsupported", name, err)
		}
	}
	if g.dryRuns.Load() != 0 || g.executes.Load() != 0 {
		t.Fatalf("nothing may be sent to an endpoint of unknown shape: dry=%d exec=%d", g.dryRuns.Load(), g.executes.Load())
	}
	// A trailing slash on the documented shape is fine.
	h := NewHTTPExecutor("t1", map[string]string{"farm": g.srv.URL + "/v1/actions/"}, false)
	if _, err := h.DryRun(context.Background(), intent); err != nil {
		t.Fatalf("trailing slash: %v", err)
	}
}

func TestDryRunUnknownTargetAndMockTarget(t *testing.T) {
	h := NewHTTPExecutor("t1", map[string]string{"m": "mock://m"}, false)
	if _, err := h.DryRun(context.Background(), domain.ActionIntent{TenantID: "t1", Target: "nope"}); err == nil || errors.Is(err, ErrDryRunUnsupported) {
		t.Fatalf("unknown target: %v", err)
	}
	res, err := h.DryRun(context.Background(), domain.ActionIntent{TenantID: "t1", Target: "m", Command: "x"})
	if err != nil || !res.DryRun || !res.WouldExecute || !strings.Contains(res.Summary, "nothing is sent anywhere") {
		t.Fatalf("mock: %+v err=%v", res, err)
	}
}

func TestWrappersPassDryRunThroughWithoutSideEffects(t *testing.T) {
	m := NewMock()
	for name, ex := range map[string]DryRunner{"idempotent": NewIdempotent(m), "guarded": NewGuarded(m, 1, 0), "mock": m} {
		if _, err := ex.DryRun(context.Background(), intent); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if len(m.Seen) != 0 {
		t.Fatalf("a preview must not look like an execution: %v", m.Seen)
	}
	// A circuit that is open does not block previews and previews do not trip it.
	g := NewGuarded(m, 1, 0)
	g.CB.Failure()
	if _, err := g.DryRun(context.Background(), intent); err != nil {
		t.Fatalf("an open breaker must not block a preview: %v", err)
	}
	// An inner executor with no dry-run is "unsupported".
	if _, err := NewIdempotent(plain{}).DryRun(context.Background(), intent); !errors.Is(err, ErrDryRunUnsupported) {
		t.Fatalf("got %v", err)
	}
}

type plain struct{}

func (plain) Name() string { return "plain" }
func (plain) Execute(context.Context, domain.ActionIntent) (Result, error) {
	return Result{}, nil
}
