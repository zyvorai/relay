// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func (e *keyEnv) raw(path, token string) (int, http.Header, string) {
	e.t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Header(), rec.Body.String()
}

func (e *keyEnv) seedEvent(tenant, id, typ, sev, state string, at time.Time, data map[string]any) {
	e.t.Helper()
	ev := domain.Event{ID: id, TenantID: tenant, Type: typ, Source: "test", Severity: sev, State: domain.StateAccepted, IdempotencyKey: "k-" + id, Data: data, OccurredAt: at, AcceptedAt: at, UpdatedAt: at}
	if _, _, err := e.st.CreateEvent(e.t.Context(), ev,
		domain.Job{ID: "j-" + id, TenantID: tenant, EventID: id, Kind: "notify", RunAt: at, CreatedAt: at, UpdatedAt: at},
		domain.AuditEntry{TenantID: tenant, EventID: id, At: at, Kind: "accepted", State: "accepted"}); err != nil {
		e.t.Fatal(err)
	}
	if state != domain.StateAccepted {
		if err := e.st.UpdateEventState(e.t.Context(), tenant, id, state, at); err != nil {
			e.t.Fatal(err)
		}
	}
}

func exportFixture(t *testing.T) *keyEnv { return exportFixtureLimit(t, 1000) }

func exportFixtureLimit(t *testing.T, perMin int) *keyEnv {
	e := newKeyEnvLimit(t, perMin)
	base := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)
	e.seedEvent("t1", "e1", "irrigation.required", "high", domain.StateVerified, base, map[string]any{"zone": "A4"})
	e.seedEvent("t1", "e2", "irrigation.required", "info", domain.StateAccepted, base.Add(24*time.Hour), map[string]any{"zone": "B1"})
	e.seedEvent("t1", "e3", "disease.risk", "high", domain.StateFailed, base.Add(48*time.Hour), nil)
	e.seedEvent("t2", "other", "irrigation.required", "high", domain.StateVerified, base, nil)
	return e
}

func ndjsonIDs(t *testing.T, body string) []string {
	t.Helper()
	var ids []string
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var ev domain.Event
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			t.Fatalf("bad ndjson line %q: %v", sc.Text(), err)
		}
		ids = append(ids, ev.ID)
	}
	return ids
}

func TestExportNDJSONIsTenantScopedNewestFirst(t *testing.T) {
	e := exportFixture(t)
	code, h, body := e.raw("/v1/events/export", e.admin)
	if code != 200 {
		t.Fatalf("export = %d %s", code, body)
	}
	if got := strings.Join(ndjsonIDs(t, body), ","); got != "e3,e2,e1" {
		t.Fatalf("ids = %s, want e3,e2,e1 (t2's event must not appear)", got)
	}
	if !strings.HasPrefix(h.Get("Content-Type"), "application/x-ndjson") || h.Get("X-Export-Count") != "3" {
		t.Fatalf("headers: %v", h)
	}
	if cd := h.Get("Content-Disposition"); !strings.HasPrefix(cd, `attachment; filename="revati-events-t1-`) || !strings.HasSuffix(cd, `.ndjson"`) {
		t.Fatalf("content-disposition = %q", cd)
	}
	if h.Get("Cache-Control") != "no-store" {
		t.Fatal("exports must not be cached")
	}
}

func TestExportFilters(t *testing.T) {
	e := exportFixture(t)
	for path, want := range map[string]string{
		"/v1/events/export?type=disease.risk":                       "e3",
		"/v1/events/export?severity=high":                           "e3,e1",
		"/v1/events/export?state=accepted":                          "e2",
		"/v1/events/export?limit=1":                                 "e3",
		"/v1/events/export?from=2026-11-02":                         "e3,e2",
		"/v1/events/export?to=2026-11-01":                           "e1", // a bare upper date includes that whole day
		"/v1/events/export?from=2026-11-01T10:00:01Z&to=2026-11-02": "e2", // e1 is exactly 10:00:00, before from
		"/v1/events/export?type=irrigation.required&severity=high":  "e1",
		"/v1/events/export?from=2026-11-01T00:00:00Z&to=2026-11-03": "e3,e2,e1",
	} {
		code, _, body := e.raw(path, e.admin)
		if code != 200 {
			t.Errorf("%s = %d", path, code)
			continue
		}
		if got := strings.Join(ndjsonIDs(t, body), ","); got != want {
			t.Errorf("%s = %q, want %q", path, got, want)
		}
	}
}

func TestExportCSV(t *testing.T) {
	e := exportFixture(t)
	code, h, body := e.raw("/v1/events/export?format=csv&type=irrigation.required", e.admin)
	if code != 200 || !strings.HasPrefix(h.Get("Content-Type"), "text/csv") {
		t.Fatalf("csv export = %d %v", code, h)
	}
	rows, err := csv.NewReader(strings.NewReader(body)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0][0] != "id" || rows[0][len(rows[0])-1] != "data" {
		t.Fatalf("rows: %v", rows)
	}
	if rows[1][0] != "e2" || rows[2][0] != "e1" || rows[2][4] != domain.StateVerified || rows[2][10] != `{"zone":"A4"}` {
		t.Fatalf("unexpected csv content: %v", rows)
	}
}

func TestExportCSVNeutralisesFormulaInjection(t *testing.T) {
	e := newKeyEnv(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	e.seedEvent("t1", "evil", "=HYPERLINK(\"http://x\")", "high", domain.StateAccepted, at, map[string]any{"a": 1})
	e.seedEvent("t1", "evil2", "+cmd", "-1", domain.StateAccepted, at.Add(time.Hour), nil)
	_, _, body := e.raw("/v1/events/export?format=csv", e.admin)
	rows, _ := csv.NewReader(strings.NewReader(body)).ReadAll()
	for _, r := range rows[1:] {
		for _, cell := range r[:5] {
			if cell != "" && strings.ContainsRune("=+-@", rune(cell[0])) {
				t.Fatalf("cell %q starts with a formula character: %v", cell, r)
			}
		}
	}
	if !strings.Contains(body, `'=HYPERLINK`) || !strings.Contains(body, "'+cmd") {
		t.Fatalf("expected apostrophe-prefixed cells: %s", body)
	}
}

func TestExportRejectsBadInput(t *testing.T) {
	e := exportFixture(t)
	for _, path := range []string{
		"/v1/events/export?format=xml",
		"/v1/events/export?from=yesterday",
		"/v1/events/export?to=2026-13-45",
	} {
		if code, _, _ := e.raw(path, e.admin); code != 400 {
			t.Errorf("%s = %d, want 400", path, code)
		}
	}
	if code, _, _ := e.raw("/v1/events/export", ""); code != 401 {
		t.Errorf("unauthenticated export = %d, want 401", code)
	}
}

func TestExportWorksWithAViewerKeyAndIsRateLimited(t *testing.T) {
	e := exportFixtureLimit(t, 0) // default limit: 6 per minute per tenant
	viewer, _ := e.mint("analytics", "viewer", 0)
	if code, _, _ := e.raw("/v1/events/export", viewer); code != 200 {
		t.Fatalf("viewer key export = %d, want 200", code)
	}
	// 6 per minute per tenant: one used above (plus none by admin), so five more pass and the next is refused.
	for i := 0; i < 5; i++ {
		if code, _, _ := e.raw("/v1/events/export", e.admin); code != 200 {
			t.Fatalf("export %d = %d", i, code)
		}
	}
	if code, _, _ := e.raw("/v1/events/export", e.admin); code != 429 {
		t.Fatalf("7th export in a minute = %d, want 429", code)
	}
}

func TestExportEmptyTenantIsValid(t *testing.T) {
	e := newKeyEnv(t)
	code, _, body := e.raw("/v1/events/export", e.admin)
	if code != 200 || body != "" {
		t.Fatalf("empty ndjson export = %d %q", code, body)
	}
	code, _, body = e.raw("/v1/events/export?format=csv", e.admin)
	if code != 200 || !strings.HasPrefix(body, "id,type,") || strings.Count(body, "\n") != 1 {
		t.Fatalf("empty csv export = %d %q", code, body)
	}
}

func TestSafeFilePart(t *testing.T) {
	for in, want := range map[string]string{"acme": "acme", "a/b\"c\r\n": "abc", "": "tenant", "é": "tenant", "fasal-edge_1": "fasal-edge_1"} {
		if got := safeFilePart(in); got != want {
			t.Errorf("safeFilePart(%q) = %q, want %q", in, got, want)
		}
	}
}
