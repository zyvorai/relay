// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// revatictl is the command-line companion to Revati. Today it migrates AWS IoT Events models.
//
//	revatictl import aws-iot-events [flags] <model.json | ->
//
// By default it only reads the model and prints a migration report; nothing is written or sent
// anywhere unless you pass --out (files) or --apply (create the policies on a running Revati).
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/importer/awsiotevents"
)

// version is set at release time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `revatictl: command-line companion to Zyvor Revati

Usage:
  revatictl accept --type T [--severity S] [--key K] [--source S] [--data JSON | --data @file | --data -]
  revatictl get <event-id>
  revatictl list [--limit N]
  revatictl ack <event-id> [--decision acknowledge|approve|reject] [--note TEXT]
  revatictl replay <event-id> --stage notify|restart --reason TEXT
  revatictl tail
  revatictl import aws-iot-events [flags] <model.json | ->
  revatictl version

The first group talks to a running Revati. Set REVATI_URL (or pass --url) and REVATI_TOKEN, an operator
API key or login token. accept retries transient failures with one idempotency key, so it is safe to
re-run; pass --key to deduplicate across runs. Output is JSON, one document per command (tail: one line
per update), so it pipes into jq.

import aws-iot-events reads an AWS IoT Events detector model or alarm model (JSON, from
describe-detector-model, a CreateDetectorModel request, or a CloudFormation template exported as
JSON) and converts it to Revati policies. It prints a report of what was translated, what needs
your review and what could not be translated. Nothing is written or sent unless you ask:

  --out DIR        write policies.json, samples.ndjson and report.md into DIR
  --apply          create the policies on a running Revati (needs --url and REVATI_TOKEN)
  --url URL        Revati base URL for --apply, e.g. https://revati.example
  --channel NAME   notification channel for what AWS sent through SNS/SQS/Lambda (default webhook)
  --severities L   comma-separated severities for policies with no hint (default critical,high)
  --ack-timeout N  seconds to wait for acknowledgement where one is required (default 300)
  --json           print the full result as JSON instead of the report
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, os.Getenv, http.DefaultClient))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string, client *http.Client) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "version", "--version":
		fmt.Fprintln(stdout, version)
		return 0
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usage)
		return 0
	case "accept", "get", "list", "ack", "replay", "tail":
		return opsCommand(args[0], args[1:], stdin, stdout, stderr, getenv, client)
	case "import":
		if len(args) < 2 || args[1] != "aws-iot-events" {
			fmt.Fprintln(stderr, "revatictl import: the only source is aws-iot-events")
			fmt.Fprint(stderr, usage)
			return 2
		}
		return importAWS(args[2:], stdin, stdout, stderr, getenv, client)
	}
	fmt.Fprintf(stderr, "revatictl: unknown command %q\n\n%s", args[0], usage)
	return 2
}

func importAWS(args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string, client *http.Client) int {
	fs := flag.NewFlagSet("import aws-iot-events", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "")
	apply := fs.Bool("apply", false, "")
	baseURL := fs.String("url", "", "")
	channel := fs.String("channel", "webhook", "")
	sevs := fs.String("severities", "critical,high", "")
	ackTimeout := fs.Int("ack-timeout", 300, "")
	asJSON := fs.Bool("json", false, "")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "revatictl import aws-iot-events: give exactly one model file (or - for standard input)")
		return 2
	}
	if *apply {
		if *baseURL == "" {
			fmt.Fprintln(stderr, "--apply needs --url (the Revati to create the policies on)")
			return 2
		}
		if u, err := url.Parse(*baseURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fmt.Fprintf(stderr, "--url must be an http(s) URL, got %q\n", *baseURL)
			return 2
		}
		if strings.TrimSpace(getenv("REVATI_TOKEN")) == "" {
			fmt.Fprintln(stderr, "--apply needs REVATI_TOKEN in the environment (an admin login token or an admin API key)")
			return 2
		}
	}

	var raw []byte
	var err error
	if p := fs.Arg(0); p == "-" {
		raw, err = io.ReadAll(io.LimitReader(stdin, 8<<20))
	} else {
		raw, err = os.ReadFile(p)
	}
	if err != nil {
		fmt.Fprintf(stderr, "cannot read the model: %v\n", err)
		return 1
	}
	var severities []string
	for _, s := range strings.Split(*sevs, ",") {
		if s = strings.TrimSpace(s); s != "" {
			severities = append(severities, s)
		}
	}
	res, err := awsiotevents.Import(raw, awsiotevents.Options{Channel: *channel, Severities: severities, AckTimeoutSeconds: *ackTimeout})
	if err != nil {
		fmt.Fprintf(stderr, "cannot import: %v\n", err)
		return 1
	}

	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(res)
	} else {
		fmt.Fprint(stdout, res.Markdown())
	}

	if *out != "" {
		if err := writeFiles(*out, res); err != nil {
			fmt.Fprintf(stderr, "cannot write to %s: %v\n", *out, err)
			return 1
		}
		fmt.Fprintf(stderr, "wrote %s, %s and %s\n", filepath.Join(*out, "policies.json"), filepath.Join(*out, "samples.ndjson"), filepath.Join(*out, "report.md"))
	}
	if *apply {
		return applyPolicies(res, strings.TrimRight(*baseURL, "/"), strings.TrimSpace(getenv("REVATI_TOKEN")), stderr, client)
	}
	return 0
}

// reorder lets flags appear after the file name, the way people type them.
func reorder(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && needsValue(a) && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		rest = append(rest, a)
	}
	return append(flags, rest...)
}

func needsValue(flag string) bool {
	switch strings.TrimLeft(flag, "-") {
	case "out", "url", "channel", "severities", "ack-timeout",
		"type", "severity", "source", "key", "data", "limit", "decision", "note", "stage", "reason":
		return true
	}
	return false
}

func writeFiles(dir string, res awsiotevents.Result) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	pol, _ := json.MarshalIndent(map[string]any{"items": res.Policies}, "", "  ")
	var samples bytes.Buffer
	for _, s := range res.Samples {
		b, _ := json.Marshal(s)
		samples.Write(b)
		samples.WriteByte('\n')
	}
	for name, data := range map[string][]byte{"policies.json": append(pol, '\n'), "samples.ndjson": samples.Bytes(), "report.md": []byte(res.Markdown())} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func applyPolicies(res awsiotevents.Result, base, token string, stderr io.Writer, client *http.Client) int {
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	failed := 0
	fmt.Fprintf(stderr, "creating %d polic%s on %s\n", len(res.Policies), map[bool]string{true: "y", false: "ies"}[len(res.Policies) == 1], base)
	for _, p := range res.Policies {
		body, _ := json.Marshal(p)
		req, err := http.NewRequest(http.MethodPut, base+"/v1/policies/"+url.PathEscape(p.ID), bytes.NewReader(body))
		if err != nil {
			fmt.Fprintf(stderr, "  FAIL %s: %v\n", p.ID, err)
			failed++
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		resp, err := client.Do(req)
		if err != nil {
			fmt.Fprintf(stderr, "  FAIL %s: %v\n", p.ID, err)
			failed++
			continue
		}
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		resp.Body.Close()
		if resp.StatusCode/100 != 2 {
			fmt.Fprintf(stderr, "  FAIL %s: HTTP %d %s\n", p.ID, resp.StatusCode, strings.TrimSpace(string(msg)))
			failed++
			continue
		}
		fmt.Fprintf(stderr, "  ok   %s\n", p.ID)
	}
	if failed > 0 {
		fmt.Fprintf(stderr, "%d of %d policies could not be created\n", failed, len(res.Policies))
		return 1
	}
	return 0
}
