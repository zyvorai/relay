// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestOpenAPIMatchesRegisteredRoutes keeps backend/openapi.yaml honest: every
// route the server registers must be documented, and nothing may be documented
// that does not exist. It parses both with regular expressions so the repo
// needs no YAML dependency.
func TestOpenAPIMatchesRegisteredRoutes(t *testing.T) {
	src, err := os.ReadFile("server.go")
	if err != nil {
		t.Fatal(err)
	}
	spec, err := os.ReadFile("../../openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}

	inCode := map[string]bool{}
	for _, m := range regexp.MustCompile(`mux\.Handle(?:Func)?\("([A-Z]+) (/[^"]*)"`).FindAllStringSubmatch(string(src), -1) {
		inCode[m[1]+" "+m[2]] = true
	}
	if len(inCode) < 30 {
		t.Fatalf("route extraction looks broken: found only %d routes", len(inCode))
	}

	inSpec := map[string]bool{}
	pathRe := regexp.MustCompile(`^  (/\S*):\s*$`)
	methodRe := regexp.MustCompile(`^    (get|put|post|delete|patch):`)
	inPaths, current := false, ""
	for _, line := range strings.Split(string(spec), "\n") {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if !inPaths {
			continue
		}
		if m := pathRe.FindStringSubmatch(line); m != nil {
			current = m[1]
		} else if m := methodRe.FindStringSubmatch(line); m != nil && current != "" {
			inSpec[strings.ToUpper(m[1])+" "+current] = true
		}
	}

	var undocumented, stale []string
	for r := range inCode {
		if !inSpec[r] {
			undocumented = append(undocumented, r)
		}
	}
	for r := range inSpec {
		if !inCode[r] {
			stale = append(stale, r)
		}
	}
	sort.Strings(undocumented)
	sort.Strings(stale)
	if len(undocumented) > 0 {
		t.Errorf("routes missing from openapi.yaml:\n  %s", strings.Join(undocumented, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("openapi.yaml documents routes that do not exist:\n  %s", strings.Join(stale, "\n  "))
	}
}
