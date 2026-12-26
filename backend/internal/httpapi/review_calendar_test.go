// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEventTypePatternsAndReviewPercentAreValidated(t *testing.T) {
	e := newKeyEnv(t)
	if code, out := e.putPolicyBody(map[string]any{"event_types": []string{"pump*"}}); code != 400 {
		t.Errorf("bad pattern = %d %v", code, out)
	}
	if code, out := e.putPolicyBody(map[string]any{"labels": map[string]string{"review_sample_percent": "150"}}); code != 400 {
		t.Errorf("bad percent = %d %v", code, out)
	}
	if code, out := e.putPolicyBody(map[string]any{"event_types": []string{"pump.*"}}); code != 200 {
		t.Errorf("prefix = %d %v", code, out)
	}
}

func TestReviewNeedsASampledEventAndAKnownVerdict(t *testing.T) {
	e := newKeyEnv(t)
	code, out := e.do("GET", "/v1/reviews", e.admin, nil)
	if code != 200 || len(out["items"].([]any)) != 0 {
		t.Fatalf("list = %d %v", code, out)
	}
	if code, _ := e.do("POST", "/v1/events/evt_none/review", e.admin, map[string]any{"verdict": "ok"}); code != 404 {
		t.Errorf("unknown event = %d", code)
	}
	if code, _ := e.do("POST", "/v1/events/evt_none/review", e.admin, map[string]any{"verdict": "fine"}); code != 400 {
		t.Errorf("bad verdict = %d", code)
	}
}

func TestCalendarFeedOpensOnlyWithItsSignedLink(t *testing.T) {
	e := newKeyEnv(t) // its "test-secret" is too short to sign links with
	if code, _ := e.do("GET", "/v1/schedules/primary/calendar", e.admin, nil); code != 409 {
		t.Fatalf("weak secret = %d, want 409", code)
	}
	e.srv.Cfg.JWTSecret = "a-long-enough-test-secret"
	if code, out := e.do("PUT", "/v1/contacts/ann", e.admin, map[string]any{"name": "Ann", "channels": map[string]string{"email": "ann@example.com"}}); code != 200 {
		t.Fatalf("contact = %d %v", code, out)
	}
	sched := map[string]any{"name": "Primary", "timezone": "UTC", "layers": []any{map[string]any{"name": "l", "participants": []string{"ann"},
		"start": "2026-01-01T00:00:00Z", "rotation": map[string]any{"every": 1, "unit": "days"}}}}
	if code, out := e.do("PUT", "/v1/schedules/primary", e.admin, sched); code != 200 {
		t.Fatalf("schedule = %d %v", code, out)
	}
	code, out := e.do("GET", "/v1/schedules/primary/calendar", e.admin, nil)
	if code != 200 {
		t.Fatalf("link = %d %v", code, out)
	}
	url := out["url"].(string)
	path := url[strings.Index(url, "/v1/calendar/"):]
	get := func(p string) (int, string) {
		rec := httptest.NewRecorder()
		e.handler.ServeHTTP(rec, httptest.NewRequest("GET", p, nil))
		return rec.Code, rec.Body.String()
	}
	code, body := get(path)
	if code != 200 || !strings.Contains(body, "SUMMARY:On call: Ann") || strings.Contains(body, "ann@example.com") {
		t.Fatalf("feed = %d %s", code, body)
	}
	if code, _ := get(strings.Replace(path, ".ics", "x.ics", 1)); code != 404 {
		t.Errorf("tampered token = %d", code)
	}
}
