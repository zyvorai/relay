// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const fixture = "../../internal/importer/awsiotevents/testdata/detector.json"

func runCtl(t *testing.T, stdin string, env map[string]string, client *http.Client, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = run(args, strings.NewReader(stdin), &out, &errb, func(k string) string { return env[k] }, client)
	return code, out.String(), errb.String()
}

func TestImportPrintsTheReportAndSendsNothing(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits++ }))
	defer srv.Close()
	code, out, errs := runCtl(t, "", nil, nil, "import", "aws-iot-events", fixture)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	for _, want := range []string{"# AWS IoT Events migration", "3 Revati policies generated", "Needs your review", "Not translated"} {
		if !strings.Contains(out, want) {
			t.Errorf("report missing %q", want)
		}
	}
	if hits != 0 {
		t.Fatal("without --apply nothing may be sent anywhere")
	}
}

func TestFlagsMayFollowTheFileAndShapeTheResult(t *testing.T) {
	code, out, errs := runCtl(t, "", nil, nil, "import", "aws-iot-events", fixture, "--json", "--channel", "sms", "--severities", "medium,low")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var res struct {
		Policies []struct {
			ID              string   `json:"id"`
			InitialChannels []string `json:"initial_channels"`
			Severities      []string `json:"severities"`
		} `json:"policies"`
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("--json must print JSON: %v\n%s", err, out)
	}
	if len(res.Policies) != 3 || res.Policies[0].InitialChannels[0] != "sms" {
		t.Fatalf("%+v", res.Policies)
	}
	foundMedium := false
	for _, p := range res.Policies {
		if strings.Join(p.Severities, ",") == "medium,low" {
			foundMedium = true
		}
	}
	if !foundMedium {
		t.Fatalf("--severities was ignored: %+v", res.Policies)
	}
}

func TestReadsFromStandardInput(t *testing.T) {
	raw, _ := os.ReadFile(fixture)
	code, out, errs := runCtl(t, string(raw), nil, nil, "import", "aws-iot-events", "-")
	if code != 0 || !strings.Contains(out, "TankMonitor") {
		t.Fatalf("exit %d %s", code, errs)
	}
}

func TestOutWritesThreeFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "migration")
	code, _, errs := runCtl(t, "", nil, nil, "import", "aws-iot-events", "--out", dir, fixture)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	var pol struct {
		Items []map[string]any `json:"items"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "policies.json"))
	if err != nil || json.Unmarshal(b, &pol) != nil || len(pol.Items) != 3 {
		t.Fatalf("policies.json: %v %s", err, b)
	}
	samples, _ := os.ReadFile(filepath.Join(dir, "samples.ndjson"))
	if lines := strings.Split(strings.TrimSpace(string(samples)), "\n"); len(lines) != 3 {
		t.Fatalf("samples.ndjson should have one event per policy: %q", samples)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(samples)), "\n") {
		var ev map[string]any
		if json.Unmarshal([]byte(line), &ev) != nil || ev["type"] == nil || ev["idempotency_key"] == nil {
			t.Fatalf("each sample must be a sendable event: %s", line)
		}
	}
	if rep, _ := os.ReadFile(filepath.Join(dir, "report.md")); !strings.Contains(string(rep), "TankMonitor") {
		t.Fatal("report.md missing")
	}
}

func TestApplyCreatesEachPolicyWithTheToken(t *testing.T) {
	var mu sync.Mutex
	var paths, auths []string
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		paths = append(paths, r.Method+" "+r.URL.Path)
		auths = append(auths, r.Header.Get("Authorization"))
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	code, _, errs := runCtl(t, "", map[string]string{"REVATI_TOKEN": "zrk_abc"}, srv.Client(), "import", "aws-iot-events", "--apply", "--url", srv.URL, fixture)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if len(paths) != 3 || !strings.HasPrefix(paths[0], "PUT /v1/policies/aws-tankmonitor-") {
		t.Fatalf("paths: %v", paths)
	}
	for _, a := range auths {
		if a != "Bearer zrk_abc" {
			t.Fatalf("auth: %q", a)
		}
	}
	if bodies[0]["event_types"] == nil || bodies[0]["name"] == nil {
		t.Fatalf("body: %v", bodies[0])
	}
	if strings.Count(errs, "ok   ") != 3 {
		t.Fatalf("progress: %s", errs)
	}
}

func TestApplyReportsFailuresAndExitsNonZero(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "startpump") {
			w.WriteHeader(400)
			_, _ = w.Write([]byte(`{"error":"invalid approval: nope"}`))
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()
	code, _, errs := runCtl(t, "", map[string]string{"REVATI_TOKEN": "t"}, srv.Client(), "import", "aws-iot-events", "--apply", "--url", srv.URL, fixture)
	if code != 1 || !strings.Contains(errs, "FAIL aws-tankmonitor-alarm-startpump: HTTP 400") || !strings.Contains(errs, "invalid approval: nope") || !strings.Contains(errs, "1 of 3 policies could not be created") {
		t.Fatalf("exit %d: %s", code, errs)
	}
}

func TestApplyNeedsAURLAndATokenAndNeverGuesses(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		env  map[string]string
		want string
	}{
		"no url":      {[]string{"import", "aws-iot-events", "--apply", fixture}, map[string]string{"REVATI_TOKEN": "t"}, "--url"},
		"no token":    {[]string{"import", "aws-iot-events", "--apply", "--url", "http://x", fixture}, nil, "REVATI_TOKEN"},
		"blank token": {[]string{"import", "aws-iot-events", "--apply", "--url", "http://x", fixture}, map[string]string{"REVATI_TOKEN": "  "}, "REVATI_TOKEN"},
		"bad url":     {[]string{"import", "aws-iot-events", "--apply", "--url", "ftp://x", fixture}, map[string]string{"REVATI_TOKEN": "t"}, "http(s)"},
	} {
		code, _, errs := runCtl(t, "", tc.env, nil, tc.args...)
		if code != 2 || !strings.Contains(errs, tc.want) {
			t.Errorf("%s: exit %d: %s", name, code, errs)
		}
	}
}

func TestUsageAndErrors(t *testing.T) {
	if code, out, _ := runCtl(t, "", nil, nil, "version"); code != 0 || strings.TrimSpace(out) != "dev" {
		t.Fatalf("version: %d %q", code, out)
	}
	if code, out, _ := runCtl(t, "", nil, nil, "help"); code != 0 || !strings.Contains(out, "Usage:") {
		t.Fatalf("help: %d", code)
	}
	for name, args := range map[string][]string{"no args": nil, "unknown command": {"frobnicate"}, "unknown source": {"import", "terraform"}, "no file": {"import", "aws-iot-events"}, "two files": {"import", "aws-iot-events", "a", "b"}} {
		if code, _, errs := runCtl(t, "", nil, nil, args...); code != 2 || errs == "" {
			t.Errorf("%s: exit %d %q", name, code, errs)
		}
	}
	if code, _, errs := runCtl(t, "", nil, nil, "import", "aws-iot-events", "/no/such/file.json"); code != 1 || !strings.Contains(errs, "cannot read") {
		t.Fatalf("missing file: %d %s", code, errs)
	}
	if code, _, errs := runCtl(t, `{"hello":1}`, nil, nil, "import", "aws-iot-events", "-"); code != 1 || !strings.Contains(errs, "detectorModelDefinition") {
		t.Fatalf("unrelated JSON: %d %s", code, errs)
	}
}

func fakeRevati(t *testing.T, handler http.HandlerFunc) (string, map[string]string) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv.URL, map[string]string{"REVATI_URL": srv.URL, "REVATI_TOKEN": "tok"}
}

func TestAcceptSendsTheEventAndPrintsTheResult(t *testing.T) {
	var got map[string]any
	var auth string
	_, env := fakeRevati(t, func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(202)
		_, _ = w.Write([]byte(`{"event":{"id":"evt_1","type":"x"},"created":true}`))
	})
	code, out, errs := runCtl(t, "", env, nil, "accept", "--type", "x", "--severity", "high", "--key", "k1", "--data", `{"zone":"A4"}`)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if auth != "Bearer tok" || got["type"] != "x" || got["severity"] != "high" || got["idempotency_key"] != "k1" || got["data"].(map[string]any)["zone"] != "A4" {
		t.Fatalf("request wrong: %v auth=%q", got, auth)
	}
	if !strings.Contains(out, `"evt_1"`) || !strings.Contains(out, `"created": true`) {
		t.Fatalf("output: %s", out)
	}
}

func TestAcceptDataFromStdinAndFile(t *testing.T) {
	var bodies []map[string]any
	_, env := fakeRevati(t, func(w http.ResponseWriter, r *http.Request) {
		var m map[string]any
		_ = json.NewDecoder(r.Body).Decode(&m)
		bodies = append(bodies, m)
		_, _ = w.Write([]byte(`{"event":{"id":"e"},"created":true}`))
	})
	if code, _, errs := runCtl(t, `{"from":"stdin"}`, env, nil, "accept", "--type", "x", "--data", "-"); code != 0 {
		t.Fatal(errs)
	}
	f := filepath.Join(t.TempDir(), "d.json")
	_ = os.WriteFile(f, []byte(`{"from":"file"}`), 0o600)
	if code, _, errs := runCtl(t, "", env, nil, "accept", "--type", "x", "--data", "@"+f); code != 0 {
		t.Fatal(errs)
	}
	if bodies[0]["data"].(map[string]any)["from"] != "stdin" || bodies[1]["data"].(map[string]any)["from"] != "file" {
		t.Fatalf("%v", bodies)
	}
}

func TestOpsCommandsRefuseMissingConfigAndBadInput(t *testing.T) {
	good := map[string]string{"REVATI_URL": "http://127.0.0.1:1", "REVATI_TOKEN": "t"}
	for name, c := range map[string]struct {
		env  map[string]string
		args []string
		want int
	}{
		"no url":         {map[string]string{"REVATI_TOKEN": "t"}, []string{"list"}, 2},
		"bad url":        {map[string]string{"REVATI_URL": "ftp://x", "REVATI_TOKEN": "t"}, []string{"list"}, 2},
		"no token":       {map[string]string{"REVATI_URL": "http://x"}, []string{"list"}, 2},
		"accept no type": {good, []string{"accept"}, 2},
		"bad data":       {good, []string{"accept", "--type", "x", "--data", "[1]"}, 2},
		"get no id":      {good, []string{"get"}, 2},
		"replay no why":  {good, []string{"replay", "e1", "--stage", "notify"}, 2},
	} {
		if code, _, _ := runCtl(t, "", c.env, nil, c.args...); code != c.want {
			t.Errorf("%s: exit %d, want %d", name, code, c.want)
		}
	}
}

func TestOpsShowsServerErrorsAndViolations(t *testing.T) {
	_, env := fakeRevati(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"error":"payload does not match","violations":["zone is required"]}`))
	})
	code, _, errs := runCtl(t, "", env, nil, "accept", "--type", "x")
	if code != 1 || !strings.Contains(errs, "422") || !strings.Contains(errs, "zone is required") {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
}

func TestGetListAckReplayPaths(t *testing.T) {
	var seen []string
	_, env := fakeRevati(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.URL.Path == "/v1/events":
			_, _ = w.Write([]byte(`{"items":[{"id":"a","type":"t"}]}`))
		case strings.HasSuffix(r.URL.Path, "/replay"):
			w.WriteHeader(202)
			_, _ = w.Write([]byte(`{"stage":"notify"}`))
		case strings.HasSuffix(r.URL.Path, "/ack"):
			_, _ = w.Write([]byte(`{"created":true}`))
		default:
			_, _ = w.Write([]byte(`{"event":{"id":"e1","type":"t"}}`))
		}
	})
	for _, args := range [][]string{{"get", "e1"}, {"list", "--limit", "3"}, {"ack", "e1", "--decision", "approve"}, {"replay", "e1", "--stage", "notify", "--reason", "resend"}} {
		if code, _, errs := runCtl(t, "", env, nil, args...); code != 0 {
			t.Fatalf("%v: exit %d %s", args, code, errs)
		}
	}
	want := "GET /v1/events/e1|GET /v1/events?limit=3|POST /v1/events/e1/ack|POST /v1/events/e1/replay"
	if strings.Join(seen, "|") != want {
		t.Fatalf("paths %v", seen)
	}
}
