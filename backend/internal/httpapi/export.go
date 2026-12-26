// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

const (
	exportDefaultLimit = 10000
	exportMaxLimit     = 100000
)

// parseExportTime accepts RFC 3339 or a bare date (YYYY-MM-DD). For a bare
// date used as an upper bound, the whole day is included.
func parseExportTime(v string, upper bool) (time.Time, error) {
	if v == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, v); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse("2006-01-02", v)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid time %q: use RFC 3339 or YYYY-MM-DD", v)
	}
	if upper {
		t = t.Add(24 * time.Hour)
	}
	return t.UTC(), nil
}

// csvSafe neutralises spreadsheet formula injection: a cell that starts with
// = + - @ (or a tab/CR) would be executed by Excel and friends, so it gets a
// leading apostrophe. Event fields come from outside, so they are untrusted.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

var exportCSVHeader = []string{"id", "type", "source", "severity", "state", "accepted_at", "occurred_at", "idempotency_key", "correlation_id", "policy_id", "data"}

func exportCSVRow(e domain.Event) []string {
	data, _ := json.Marshal(e.Data)
	return []string{
		csvSafe(e.ID), csvSafe(e.Type), csvSafe(e.Source), csvSafe(e.Severity), csvSafe(e.State),
		e.AcceptedAt.UTC().Format(time.RFC3339), e.OccurredAt.UTC().Format(time.RFC3339),
		csvSafe(e.IdempotencyKey), csvSafe(e.CorrelationID), csvSafe(e.PolicyID), csvSafe(string(data)),
	}
}

// exportEvents streams the tenant's events, newest first, as NDJSON (default)
// or CSV. Filters: from, to, type, severity, state, limit.
func (s *Server) exportEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	format := strings.ToLower(q.Get("format"))
	if format == "" {
		format = "ndjson"
	}
	if format != "ndjson" && format != "csv" {
		jsonOut(w, 400, map[string]any{"error": "format must be ndjson or csv"})
		return
	}
	from, err := parseExportTime(q.Get("from"), false)
	if err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	to, err := parseExportTime(q.Get("to"), true)
	if err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	limit := intQ(r, "limit", exportDefaultLimit)
	if limit > exportMaxLimit {
		limit = exportMaxLimit
	}
	f := store.EventFilter{From: from, To: to, Type: q.Get("type"), Severity: q.Get("severity"), State: q.Get("state")}
	t := tenant(r)
	evs, err := s.Service.Store.ListEventsFiltered(r.Context(), t, f, limit)
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}

	name := fmt.Sprintf("revati-events-%s-%s.%s", safeFilePart(t), time.Now().UTC().Format("20060102"), format)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Export-Count", fmt.Sprint(len(evs)))
	if format == "csv" {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		cw := csv.NewWriter(w)
		_ = cw.Write(exportCSVHeader)
		for _, e := range evs {
			_ = cw.Write(exportCSVRow(e))
		}
		cw.Flush()
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	enc := json.NewEncoder(w)
	for _, e := range evs {
		if err := enc.Encode(e); err != nil {
			return // client went away
		}
	}
}

// safeFilePart keeps a tenant id usable inside a Content-Disposition filename.
func safeFilePart(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "tenant"
	}
	return b.String()
}
