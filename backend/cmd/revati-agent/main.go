// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// revati-agent is the edge spool: it sits next to devices and PLCs, stores every event on local
// disk before acknowledging it, and forwards it to the central Revati whenever the link is up,
// with the same idempotency key, so an outage loses nothing and a retry never duplicates.
//
//	AGENT_UPSTREAM        central Revati base URL (required), e.g. https://revati.example
//	AGENT_API_KEY         service-account key for the central Revati (or AGENT_API_KEY_FILE)
//	AGENT_LISTEN          local address (default 127.0.0.1:8085)
//	AGENT_LOCAL_TOKEN     bearer token local senders must present (or AGENT_LOCAL_TOKEN_FILE);
//	                      required when listening on anything but loopback
//	AGENT_SPOOL_DIR       where events wait (default ./revati-agent-spool)
//	AGENT_MAX_EVENTS      refuse new events beyond this many pending (default 100000)
//	AGENT_MAX_BYTES       ...or this many bytes (default 268435456)
//	AGENT_MAX_AGE         set aside events pending longer than this (default 72h, 0 = never)
//	AGENT_WORKERS         concurrent forwards (default 4)
//	AGENT_FORWARD_TIMEOUT per-request timeout towards the central Revati (default 15s)
//	AGENT_TLS_INSECURE    skip TLS verification of the upstream (lab only)
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/agent"
	"github.com/zyvorai/zyvor-revati/backend/internal/spool"
)

// version is set at release time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func env(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}

// secret reads NAME, or the file named by NAME_FILE (preferred: keeps it out of the process list).
func secret(name string) (string, error) {
	if path := strings.TrimSpace(os.Getenv(name + "_FILE")); path != "" {
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("%s_FILE: %w", name, err)
		}
		return strings.TrimSpace(string(b)), nil
	}
	return strings.TrimSpace(os.Getenv(name)), nil
}

func envInt(k string, d int64) (int64, error) {
	v := strings.TrimSpace(os.Getenv(k))
	if v == "" {
		return d, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s must be a non-negative integer, got %q", k, v)
	}
	return n, nil
}

func isLoopback(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func loadConfig() (listen, dir string, cfg agent.Config, err error) {
	listen = env("AGENT_LISTEN", "127.0.0.1:8085")
	dir = env("AGENT_SPOOL_DIR", "./revati-agent-spool")
	up := env("AGENT_UPSTREAM", "")
	if up == "" {
		return "", "", cfg, errors.New("AGENT_UPSTREAM is required (the central Revati's base URL)")
	}
	if u, perr := url.Parse(up); perr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", "", cfg, fmt.Errorf("AGENT_UPSTREAM must be an http(s) URL, got %q", up)
	}
	cfg.Upstream = up
	if cfg.APIKey, err = secret("AGENT_API_KEY"); err != nil {
		return "", "", cfg, err
	}
	if cfg.LocalToken, err = secret("AGENT_LOCAL_TOKEN"); err != nil {
		return "", "", cfg, err
	}
	if !isLoopback(listen) && cfg.LocalToken == "" {
		return "", "", cfg, fmt.Errorf("AGENT_LISTEN %q is reachable from the network: set AGENT_LOCAL_TOKEN (or AGENT_LOCAL_TOKEN_FILE) so only your devices can use the agent's credentials", listen)
	}
	me, err := envInt("AGENT_MAX_EVENTS", 100000)
	if err != nil {
		return "", "", cfg, err
	}
	mb, err := envInt("AGENT_MAX_BYTES", 256<<20)
	if err != nil {
		return "", "", cfg, err
	}
	w, err := envInt("AGENT_WORKERS", 4)
	if err != nil {
		return "", "", cfg, err
	}
	cfg.Limits = spool.Limits{MaxEvents: int(me), MaxBytes: mb}
	cfg.Workers = int(w)
	if v := env("AGENT_MAX_AGE", "72h"); v != "0" {
		if cfg.MaxAge, err = time.ParseDuration(v); err != nil || cfg.MaxAge < 0 {
			return "", "", cfg, fmt.Errorf("AGENT_MAX_AGE must be a duration like 72h, got %q", v)
		}
	}
	if v := env("AGENT_FORWARD_TIMEOUT", ""); v != "" {
		if cfg.ForwardTimout, err = time.ParseDuration(v); err != nil || cfg.ForwardTimout <= 0 {
			return "", "", cfg, fmt.Errorf("AGENT_FORWARD_TIMEOUT must be a positive duration like 15s, got %q", v)
		}
	}
	cfg.TLSInsecure = strings.EqualFold(env("AGENT_TLS_INSECURE", ""), "true")
	return listen, dir, cfg, nil
}

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	listen, dir, cfg, err := loadConfig()
	if err != nil {
		log.Error("configuration error", "error", err)
		os.Exit(2)
	}
	if cfg.APIKey == "" {
		log.Warn("AGENT_API_KEY is empty: the central Revati will refuse these events unless it allows anonymous intake")
	}
	sp, err := spool.Open(dir, cfg.Limits)
	if err != nil {
		log.Error("cannot open the spool directory", "dir", dir, "error", err)
		os.Exit(1)
	}
	st := sp.Stats()
	ag := agent.New(cfg, sp, log)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go ag.Run(ctx)

	srv := &http.Server{Addr: listen, Handler: ag.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	go func() {
		log.Info("revati-agent listening", "version", version, "addr", listen, "upstream", cfg.Upstream, "spool", dir,
			"pending_on_start", st.Pending, "rejected", st.Rejected, "expired", st.Expired, "corrupt", st.Corrupt)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
	log.Info("revati-agent stopped; pending events stay on disk and are sent on the next start", "pending", sp.Stats().Pending)
}
