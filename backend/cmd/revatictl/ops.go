// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"

	"github.com/zyvorai/zyvor-revati/backend/pkg/revati"
)

// opsCommand runs the commands that talk to a live Revati.
func opsCommand(cmd string, args []string, stdin io.Reader, stdout, stderr io.Writer, getenv func(string) string, httpClient *http.Client) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(stderr)
	baseURL := fs.String("url", "", "")
	typ := fs.String("type", "", "")
	severity := fs.String("severity", "", "")
	source := fs.String("source", "", "")
	key := fs.String("key", "", "")
	data := fs.String("data", "", "")
	limit := fs.Int("limit", 20, "")
	decision := fs.String("decision", "acknowledge", "")
	note := fs.String("note", "", "")
	stage := fs.String("stage", "", "")
	reason := fs.String("reason", "", "")
	if err := fs.Parse(reorder(args)); err != nil {
		return 2
	}

	base := *baseURL
	if base == "" {
		base = getenv("REVATI_URL")
	}
	if u, err := url.Parse(base); base == "" || err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		fmt.Fprintln(stderr, "revatictl: set REVATI_URL (or --url) to your Revati's http(s) address")
		return 2
	}
	token := strings.TrimSpace(getenv("REVATI_TOKEN"))
	if token == "" {
		fmt.Fprintln(stderr, "revatictl: set REVATI_TOKEN to an operator API key or login token")
		return 2
	}
	c := revati.New(base, token)
	if httpClient != nil {
		c.HTTP = httpClient
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	needID := func() (string, bool) {
		if fs.NArg() != 1 {
			fmt.Fprintf(stderr, "revatictl %s: give exactly one event id\n", cmd)
			return "", false
		}
		return fs.Arg(0), true
	}
	emit := func(v any) int {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(v)
		return 0
	}
	fail := func(err error) int {
		var ae *revati.APIError
		if errors.As(err, &ae) {
			fmt.Fprintf(stderr, "revatictl: %v\n", err)
			if v, ok := ae.Body["violations"]; ok {
				b, _ := json.Marshal(v)
				fmt.Fprintf(stderr, "violations: %s\n", b)
			}
			return 1
		}
		fmt.Fprintf(stderr, "revatictl: %v\n", err)
		return 1
	}

	switch cmd {
	case "accept":
		if *typ == "" {
			fmt.Fprintln(stderr, "revatictl accept: --type is required")
			return 2
		}
		payload := map[string]any{}
		if *data != "" {
			var raw []byte
			var err error
			switch {
			case *data == "-":
				raw, err = io.ReadAll(io.LimitReader(stdin, 2<<20))
			case strings.HasPrefix(*data, "@"):
				raw, err = os.ReadFile((*data)[1:])
			default:
				raw = []byte(*data)
			}
			if err != nil {
				fmt.Fprintf(stderr, "revatictl accept: cannot read --data: %v\n", err)
				return 1
			}
			if err := json.Unmarshal(raw, &payload); err != nil {
				fmt.Fprintf(stderr, "revatictl accept: --data must be a JSON object: %v\n", err)
				return 2
			}
		}
		res, err := c.Accept(ctx, revati.Event{Type: *typ, Severity: *severity, Source: *source, IdempotencyKey: *key, Data: payload})
		if err != nil {
			return fail(err)
		}
		return emit(map[string]any{"event": res.Event, "created": res.Created, "duplicate": res.Duplicate})
	case "get":
		id, ok := needID()
		if !ok {
			return 2
		}
		d, err := c.Event(ctx, id)
		if err != nil {
			return fail(err)
		}
		return emit(d)
	case "list":
		evs, err := c.Events(ctx, *limit)
		if err != nil {
			return fail(err)
		}
		return emit(evs)
	case "ack":
		id, ok := needID()
		if !ok {
			return 2
		}
		if err := c.Ack(ctx, id, *decision, *note); err != nil {
			return fail(err)
		}
		return emit(map[string]any{"ok": true, "event_id": id, "decision": *decision})
	case "replay":
		id, ok := needID()
		if !ok {
			return 2
		}
		if *stage == "" || strings.TrimSpace(*reason) == "" {
			fmt.Fprintln(stderr, "revatictl replay: --stage (notify|restart) and --reason are required")
			return 2
		}
		out, err := c.Replay(ctx, id, *stage, *reason)
		if err != nil {
			return fail(err)
		}
		return emit(out)
	case "tail":
		enc := json.NewEncoder(stdout)
		err := c.Tail(ctx, func(m map[string]any) error {
			if err := enc.Encode(m); err != nil {
				return err
			}
			return nil
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			return fail(err)
		}
		return 0
	}
	return 2
}
