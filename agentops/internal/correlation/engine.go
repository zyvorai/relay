// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package correlation

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/agentops/internal/state"
)

type Match struct {
	Sources    []string          `json:"sources,omitempty"`
	Types      []string          `json:"types,omitempty"`
	Severities []string          `json:"severities,omitempty"`
	Labels     map[string]string `json:"labels,omitempty"`
}
type Rule struct {
	Name               string   `json:"name"`
	Match              Match    `json:"match"`
	GroupBy            []string `json:"group_by"`
	WindowSeconds      int      `json:"window_seconds"`
	Title              string   `json:"title"`
	Severity           string   `json:"severity"`
	RecommendedActions []string `json:"recommended_actions,omitempty"`
}
type Pack struct {
	Name  string `json:"name"`
	Rules []Rule `json:"rules"`
}
type Engine struct {
	Pack  Pack
	Store *state.Store
}

func LoadPack(path string) (Pack, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Pack{}, err
	}
	var p Pack
	if err := json.Unmarshal(b, &p); err != nil {
		return Pack{}, err
	}
	return p, nil
}
func contains(xs []string, v string) bool {
	if len(xs) == 0 {
		return true
	}
	for _, x := range xs {
		if x == v {
			return true
		}
	}
	return false
}
func matches(m Match, e state.Event) bool {
	if !contains(m.Sources, e.Source) || !contains(m.Types, e.Type) || !contains(m.Severities, e.Severity) {
		return false
	}
	for k, v := range m.Labels {
		if e.Labels[k] != v {
			return false
		}
	}
	return true
}
func groupValue(field string, e state.Event) string {
	switch field {
	case "source":
		return e.Source
	case "type":
		return e.Type
	case "severity":
		return e.Severity
	case "subject":
		return e.Subject
	default:
		return e.Labels[field]
	}
}
func render(t string, e state.Event) string {
	r := strings.NewReplacer("{{source}}", e.Source, "{{type}}", e.Type, "{{severity}}", e.Severity, "{{subject}}", e.Subject, "{{message}}", e.Message)
	out := r.Replace(t)
	for k, v := range e.Labels {
		out = strings.ReplaceAll(out, "{{label."+k+"}}", v)
	}
	return out
}
func severityRank(s string) int {
	switch strings.ToLower(s) {
	case "critical":
		return 5
	case "high":
		return 4
	case "medium", "warning":
		return 3
	case "low":
		return 2
	default:
		return 1
	}
}
func maxSeverity(a, b string) string {
	if severityRank(b) > severityRank(a) {
		return b
	}
	return a
}
func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:8]) }
func newID(prefix string, t time.Time, key string) string {
	return fmt.Sprintf("%s_%d_%s", prefix, t.UnixNano(), hash(key))
}

func (x *Engine) Process(e state.Event) ([]state.Incident, error) {
	if e.ID == "" {
		e.ID = newID("evt", time.Now().UTC(), e.Source+e.Subject+e.Message)
	}
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now().UTC()
	}
	if e.Severity == "" {
		e.Severity = "info"
	}
	if e.Labels == nil {
		e.Labels = map[string]string{}
	}
	if err := x.Store.PutEvent(e); err != nil {
		return nil, err
	}
	var touched []state.Incident
	for _, r := range x.Pack.Rules {
		if !matches(r.Match, e) {
			continue
		}
		parts := []string{x.Pack.Name, r.Name}
		for _, f := range r.GroupBy {
			parts = append(parts, f+"="+groupValue(f, e))
		}
		key := strings.Join(parts, "|")
		inc, ok := x.Store.FindOpenIncidentByKey(key)
		if ok && r.WindowSeconds > 0 && e.Timestamp.Sub(inc.LastSeen) > time.Duration(r.WindowSeconds)*time.Second {
			ok = false
		}
		if !ok {
			sev := r.Severity
			if sev == "" || sev == "event" {
				sev = e.Severity
			}
			inc = state.Incident{ID: newID("inc", e.Timestamp, key), Key: key, Title: render(r.Title, e), Severity: sev, Status: "open", FirstSeen: e.Timestamp, LastSeen: e.Timestamp, Labels: map[string]string{}, RecommendedActions: append([]string{}, r.RecommendedActions...), Audit: []state.AuditEntry{{At: time.Now().UTC(), Actor: "correlator", Action: "incident.created"}}}
			for _, f := range r.GroupBy {
				inc.Labels[f] = groupValue(f, e)
			}
		} else {
			if e.Timestamp.After(inc.LastSeen) {
				inc.LastSeen = e.Timestamp
			}
			inc.Severity = maxSeverity(inc.Severity, e.Severity)
		}
		inc.EventIDs = appendUnique(inc.EventIDs, e.ID)
		inc.Audit = append(inc.Audit, state.AuditEntry{At: time.Now().UTC(), Actor: "correlator", Action: "event.correlated", Details: map[string]interface{}{"event_id": e.ID, "rule": r.Name}})
		if err := x.Store.PutIncident(inc); err != nil {
			return touched, err
		}
		touched = append(touched, inc)
	}
	sort.Slice(touched, func(i, j int) bool { return severityRank(touched[i].Severity) > severityRank(touched[j].Severity) })
	return touched, nil
}
func appendUnique(xs []string, v string) []string {
	for _, x := range xs {
		if x == v {
			return xs
		}
	}
	return append(xs, v)
}
