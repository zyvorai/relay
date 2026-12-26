// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package verify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func jsonServer(t *testing.T, body map[string]any, status int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func probes(urls ...string) []any {
	out := []any{}
	for _, u := range urls {
		out = append(out, map[string]any{"url": u, "json_path": "$.state", "expect": "open"})
	}
	return out
}

func TestPlanFromEventSingleProbeKeepsWorking(t *testing.T) {
	p, ok, err := PlanFromEvent(map[string]any{"verification_probe": map[string]any{"url": "http://a", "expect": "ok"}}, "")
	if err != nil || !ok || len(p.Specs) != 1 || p.Quorum != 1 || p.Stable != 0 || p.Specs[0].Expect != "ok" {
		t.Fatalf("%+v ok=%v err=%v", p, ok, err)
	}
	p, ok, _ = PlanFromEvent(nil, "http://default")
	if !ok || p.Specs[0].URL != "http://default" {
		t.Fatalf("default URL not used: %+v", p)
	}
	if _, ok, err = PlanFromEvent(nil, ""); ok || err != nil {
		t.Fatalf("nothing to probe must be (false, nil): ok=%v err=%v", ok, err)
	}
}

func TestPlanQuorumForms(t *testing.T) {
	three := probes("http://a", "http://b", "http://c")
	for q, want := range map[any]int{nil: 3, "all": 3, "ALL": 3, "any": 1, "majority": 2, "2": 2, float64(1): 1, json.Number("3"): 3, 2: 2} {
		p, ok, err := PlanFromEvent(map[string]any{"verification_probes": three, "verification_quorum": q}, "")
		if err != nil || !ok || p.Quorum != want {
			t.Errorf("quorum %v: got %d err=%v, want %d", q, p.Quorum, err, want)
		}
	}
	two := probes("http://a", "http://b")
	if p, _, _ := PlanFromEvent(map[string]any{"verification_probes": two, "verification_quorum": "majority"}, ""); p.Quorum != 2 {
		t.Errorf("majority of 2 is 2, got %d", p.Quorum)
	}
	for _, bad := range []any{0, 4, -1, "many", "1.5", 1.5, true, []any{}} {
		if _, ok, err := PlanFromEvent(map[string]any{"verification_probes": three, "verification_quorum": bad}, ""); err == nil || !ok {
			t.Errorf("quorum %v should be an invalid plan: ok=%v err=%v", bad, ok, err)
		}
	}
}

func TestPlanRejectsBadProbeLists(t *testing.T) {
	many := probes("http://1", "http://2", "http://3", "http://4", "http://5", "http://6")
	if _, ok, err := PlanFromEvent(map[string]any{"verification_probes": many}, ""); err == nil || !ok || !strings.Contains(err.Error(), "at most 5") {
		t.Errorf("more than %d probes must be refused visibly: ok=%v err=%v", MaxProbes, ok, err)
	}
	for name, v := range map[string]any{"not a list": "http://x", "no url": []any{map[string]any{"expect": "x"}}, "blank string": []any{"  "}, "number": []any{3}} {
		if _, _, err := PlanFromEvent(map[string]any{"verification_probes": v}, ""); err == nil {
			t.Errorf("%s should be refused", name)
		}
	}
	// Strings are accepted as bare URLs.
	if p, _, err := PlanFromEvent(map[string]any{"verification_probes": []any{"http://a", "http://b"}}, ""); err != nil || len(p.Specs) != 2 || p.Specs[1].URL != "http://b" {
		t.Errorf("bare url strings: %+v err=%v", p, err)
	}
}

func TestPlanStableSeconds(t *testing.T) {
	for in, want := range map[any]time.Duration{nil: 0, 0: 0, 30: 30 * time.Second, float64(2.5): 2500 * time.Millisecond, json.Number("45"): 45 * time.Second} {
		p, _, err := PlanFromEvent(map[string]any{"verification_probe": "http://a", "verification_stable_seconds": in}, "")
		if err != nil || p.Stable != want {
			t.Errorf("stable %v: got %s err=%v want %s", in, p.Stable, err, want)
		}
	}
	for _, bad := range []any{-1, "soon", true, 24*3600 + 1} {
		if _, _, err := PlanFromEvent(map[string]any{"verification_probe": "http://a", "verification_stable_seconds": bad}, ""); err == nil {
			t.Errorf("stable %v should be refused", bad)
		}
	}
}

func TestRunCountsSignalsAndMeetsQuorum(t *testing.T) {
	open1 := jsonServer(t, map[string]any{"state": "open"}, 200)
	open2 := jsonServer(t, map[string]any{"state": "open"}, 200)
	closed := jsonServer(t, map[string]any{"state": "closed"}, 200)
	down := jsonServer(t, map[string]any{"err": "x"}, 503)

	cases := []struct {
		name    string
		urls    []string
		quorum  any
		passed  int
		met     bool
		summary string
	}{
		{"all agree", []string{open1.URL, open2.URL}, "all", 2, true, ""},
		{"one dissents, all required", []string{open1.URL, closed.URL}, "all", 1, false, "1 of 2 signals agree, 2 needed"},
		{"one dissents, any is enough", []string{open1.URL, closed.URL}, "any", 1, true, ""},
		{"majority of three holds with one bad sensor", []string{open1.URL, open2.URL, down.URL}, "majority", 2, true, ""},
		{"majority of three lost", []string{open1.URL, closed.URL, down.URL}, "majority", 1, false, "FAIL"},
	}
	for _, c := range cases {
		plan, _, err := PlanFromEvent(map[string]any{"verification_probes": probes(c.urls...), "verification_quorum": c.quorum}, "")
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		out := plan.Run(context.Background(), nil)
		if out.Passed != c.passed || out.Met() != c.met || len(out.Signals) != len(c.urls) {
			t.Errorf("%s: passed=%d met=%v signals=%d", c.name, out.Passed, out.Met(), len(out.Signals))
		}
		if c.summary != "" && !strings.Contains(out.Summary(), c.summary) {
			t.Errorf("%s: summary %q should contain %q", c.name, out.Summary(), c.summary)
		}
	}
}

func TestRunEvidenceShowsEverySignalIncludingTheFailures(t *testing.T) {
	good := jsonServer(t, map[string]any{"state": "open"}, 200)
	bad := jsonServer(t, map[string]any{"state": "closed"}, 200)
	plan, _, _ := PlanFromEvent(map[string]any{"verification_probes": probes(good.URL, bad.URL), "verification_quorum": "any"}, "")
	out := plan.Run(context.Background(), nil)
	ev := out.Evidence()
	if ev["passed"] != 1 || ev["quorum"] != 1 || ev["total"] != 2 {
		t.Fatalf("evidence counts: %v", ev)
	}
	signals := ev["signals"].([]Signal)
	if !signals[0].OK || signals[0].Observed != "open" || signals[1].OK || signals[1].Observed != "closed" || !strings.Contains(signals[1].Error, `got "closed" want "open"`) {
		t.Fatalf("each signal should say what it saw: %+v", signals)
	}
	// Signals keep their input order even though they run concurrently.
	if signals[0].URL != good.URL || signals[1].URL != bad.URL {
		t.Fatalf("order changed: %+v", signals)
	}
}

func TestRunUnreachableProbeIsAFailedSignalNotAPanic(t *testing.T) {
	plan, _, _ := PlanFromEvent(map[string]any{"verification_probes": probes("http://127.0.0.1:1/never")}, "")
	out := plan.Run(context.Background(), &http.Client{Timeout: 500 * time.Millisecond})
	if out.Met() || out.Passed != 0 || out.Signals[0].Error == "" {
		t.Fatalf("%+v", out)
	}
}
