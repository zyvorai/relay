// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package verify

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// MaxProbes bounds how many independent signals one verification may consult.
const MaxProbes = 5

// MaxStable bounds the stability window.
const MaxStable = 24 * time.Hour

// Plan is everything an event asks for when verifying its action:
// one or more signals, how many of them must agree, and how long the
// agreement must persist before the outcome counts as verified.
//
//	data.verification_probe          one signal (as before)
//	data.verification_probes         several signals
//	data.verification_quorum         "all" (default), "majority", "any", or a number
//	data.verification_stable_seconds the signals must still agree after this long
type Plan struct {
	Specs  []Spec
	Quorum int           // how many Specs must succeed (1..len(Specs))
	Stable time.Duration // 0 = a single successful check is enough
}

// PlanFromEvent builds the verification plan from event data and the tenant's default
// probe URL. ok is false when there is nothing to probe (the demo/manual path applies).
// err explains an invalid plan (too many probes, a quorum nobody can reach); the caller
// treats that as a verification that cannot succeed rather than silently ignoring it.
func PlanFromEvent(data map[string]any, defaultURL string) (p Plan, ok bool, err error) {
	var specs []Spec
	if raw, present := data["verification_probes"]; present && raw != nil {
		list, isList := raw.([]any)
		if !isList {
			return Plan{}, false, fmt.Errorf("verification_probes must be a list")
		}
		if len(list) > MaxProbes {
			return Plan{}, true, fmt.Errorf("verification_probes has %d entries; at most %d are allowed", len(list), MaxProbes)
		}
		for i, item := range list {
			b, _ := json.Marshal(item)
			var s Spec
			if str, isStr := item.(string); isStr {
				s.URL = strings.TrimSpace(str)
			} else if jerr := json.Unmarshal(b, &s); jerr != nil {
				return Plan{}, true, fmt.Errorf("verification_probes[%d] is not a probe: %v", i, jerr)
			}
			if strings.TrimSpace(s.URL) == "" {
				return Plan{}, true, fmt.Errorf("verification_probes[%d] has no url", i)
			}
			specs = append(specs, s)
		}
	}
	if len(specs) == 0 {
		one, found := SpecFromEvent(data, defaultURL)
		if !found {
			return Plan{}, false, nil
		}
		specs = []Spec{one}
	}

	quorum, qerr := parseQuorum(data["verification_quorum"], len(specs))
	if qerr != nil {
		return Plan{}, true, qerr
	}
	stable, serr := parseStable(data["verification_stable_seconds"])
	if serr != nil {
		return Plan{}, true, serr
	}
	return Plan{Specs: specs, Quorum: quorum, Stable: stable}, true, nil
}

func parseQuorum(v any, n int) (int, error) {
	switch t := v.(type) {
	case nil:
		return n, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(t)) {
		case "", "all":
			return n, nil
		case "any":
			return 1, nil
		case "majority":
			return n/2 + 1, nil
		}
		num, err := strconv.Atoi(strings.TrimSpace(t))
		if err != nil {
			return 0, fmt.Errorf("verification_quorum %q: use all, majority, any or a number", t)
		}
		return checkQuorum(num, n)
	default:
		if f, ok := number(v); ok {
			if f != float64(int(f)) {
				return 0, fmt.Errorf("verification_quorum must be a whole number")
			}
			return checkQuorum(int(f), n)
		}
		return 0, fmt.Errorf("verification_quorum must be all, majority, any or a number")
	}
}

func checkQuorum(q, n int) (int, error) {
	if q < 1 || q > n {
		return 0, fmt.Errorf("verification_quorum %d is outside 1..%d (the number of probes)", q, n)
	}
	return q, nil
}

func parseStable(v any) (time.Duration, error) {
	if v == nil {
		return 0, nil
	}
	f, ok := number(v)
	if !ok || f < 0 {
		return 0, fmt.Errorf("verification_stable_seconds must be a non-negative number")
	}
	d := time.Duration(f * float64(time.Second))
	if d > MaxStable {
		return 0, fmt.Errorf("verification_stable_seconds is longer than %s", MaxStable)
	}
	return d, nil
}

func number(v any) (float64, bool) {
	switch t := v.(type) {
	case float64:
		return t, true
	case int:
		return float64(t), true
	case int64:
		return float64(t), true
	case json.Number:
		f, err := t.Float64()
		return f, err == nil
	}
	return 0, false
}

// Signal is the outcome of one probe in a plan.
type Signal struct {
	URL    string `json:"url"`
	OK     bool   `json:"ok"`
	Status int    `json:"status_code,omitempty"`
	// Observed is what the probe matched (json_path value), when it got that far.
	Observed string `json:"observed,omitempty"`
	Snippet  string `json:"body_snippet,omitempty"`
	Error    string `json:"error,omitempty"`
}

// Outcome is the result of running every probe in a plan once.
type Outcome struct {
	Signals []Signal
	Passed  int
	Quorum  int
}

// Met reports whether enough signals agreed.
func (o Outcome) Met() bool { return o.Passed >= o.Quorum }

// Summary is a one-line description for errors and audit messages.
func (o Outcome) Summary() string {
	parts := make([]string, 0, len(o.Signals))
	for _, s := range o.Signals {
		if s.OK {
			parts = append(parts, "ok "+s.URL)
		} else {
			parts = append(parts, "FAIL "+s.URL+": "+s.Error)
		}
	}
	return fmt.Sprintf("%d of %d signals agree, %d needed (%s)", o.Passed, len(o.Signals), o.Quorum, strings.Join(parts, "; "))
}

// Evidence is the structured form stored with a verification.
func (o Outcome) Evidence() map[string]any {
	return map[string]any{"signals": o.Signals, "passed": o.Passed, "quorum": o.Quorum, "total": len(o.Signals)}
}

// Run probes every spec concurrently and counts the signals that succeed. It never
// returns early on a failure: the point of several signals is to see all of them.
func (p Plan) Run(ctx context.Context, client *http.Client) Outcome {
	signals := make([]Signal, len(p.Specs))
	var wg sync.WaitGroup
	for i, spec := range p.Specs {
		wg.Add(1)
		go func(i int, spec Spec) {
			defer wg.Done()
			res, err := Probe(ctx, client, spec)
			s := Signal{URL: spec.URL, Status: res.StatusCode, Observed: res.MatchedValue, Snippet: res.BodySnippet}
			if err != nil {
				s.Error = err.Error()
			} else {
				s.OK = true
			}
			signals[i] = s
		}(i, spec)
	}
	wg.Wait()
	out := Outcome{Signals: signals, Quorum: p.Quorum}
	for _, s := range signals {
		if s.OK {
			out.Passed++
		}
	}
	return out
}
