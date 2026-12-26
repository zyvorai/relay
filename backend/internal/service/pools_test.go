// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

// TestEveryProcessedJobKindHasExactlyOneWorkerPool guards against a job kind that
// ProcessJob can run but no pool ever claims (it would sit pending forever while the
// unit tests, which run jobs by hand, stay green). It reads the kinds out of
// ProcessJob's switch so a newly added kind is checked without editing this test.
func TestEveryProcessedJobKindHasExactlyOneWorkerPool(t *testing.T) {
	src, err := os.ReadFile("service.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	start := strings.Index(text, "switch j.Kind {")
	end := strings.Index(text[start:], "default:")
	if start < 0 || end < 0 {
		t.Fatal("could not find ProcessJob's switch; update this test")
	}
	var kinds []string
	for _, m := range regexp.MustCompile(`case "([a-z_]+)":`).FindAllStringSubmatch(text[start:start+end], -1) {
		kinds = append(kinds, m[1])
	}
	if len(kinds) < 7 {
		t.Fatalf("expected at least 7 job kinds, found %v", kinds)
	}

	pools := map[string][]string{"notify": jobKindsNotify, "escalate": jobKindsEscalate, "action": jobKindsAction, "webhook": jobKindsWebhook}
	for _, kind := range kinds {
		var owners []string
		for name, list := range pools {
			for _, k := range list {
				if k == kind {
					owners = append(owners, name)
				}
			}
		}
		if len(owners) != 1 {
			t.Errorf("job kind %q is claimed by %d pools %v; it must be exactly one", kind, len(owners), owners)
		}
	}
	// And no pool lists a kind ProcessJob does not know.
	known := map[string]bool{}
	for _, k := range kinds {
		known[k] = true
	}
	for name, list := range pools {
		for _, k := range list {
			if !known[k] {
				t.Errorf("pool %q lists %q, which ProcessJob does not handle", name, k)
			}
		}
	}
}
