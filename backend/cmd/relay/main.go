// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zyvorai/relay/backend/internal/action"
	"github.com/zyvorai/relay/backend/internal/bus"
	"github.com/zyvorai/relay/backend/internal/config"
	"github.com/zyvorai/relay/backend/internal/demo"
	"github.com/zyvorai/relay/backend/internal/forge"
	"github.com/zyvorai/relay/backend/internal/httpapi"
	"github.com/zyvorai/relay/backend/internal/notify"
	"github.com/zyvorai/relay/backend/internal/service"
	"github.com/zyvorai/relay/backend/internal/storefactory"
	"github.com/zyvorai/relay/backend/internal/webui"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	st, closeStore, err := storefactory.Open(ctx, cfg)
	if err != nil {
		logger.Error("store open failed", "error", err)
		os.Exit(1)
	}
	defer closeStore()

	router := notify.NewRouter()
	if cfg.Demo {
		router.Add(notify.NewMock("fcm"))
		router.Add(notify.NewMock("sms"))
		router.Add(notify.NewMock("email"))
		router.Add(notify.NewMock("whatsapp"))
		router.Add(notify.NewMock("webhook"))
		router.Add(notify.NewMock("slack"))
		router.Add(notify.NewMock("teams"))
		router.Add(notify.NewMock("ntfy"))
	} else {
		router.Add(&notify.FCMProvider{ProjectID: cfg.FirebaseProjectID})
		router.Add(notify.NewWebhook("sms", "sms-webhook", cfg.SMSWebhookURL))
		router.Add(notify.NewWebhook("whatsapp", "whatsapp-webhook", cfg.WhatsAppWebhookURL))
		router.Add(&notify.SMTPProvider{Addr: cfg.SMTPAddr, From: cfg.SMTPFrom, User: cfg.SMTPUser, Password: cfg.SMTPPassword})
		router.Add(&notify.SlackProvider{WebhookURL: cfg.SlackWebhookURL})
		router.Add(&notify.TeamsProvider{WebhookURL: cfg.TeamsWebhookURL})
		if cfg.NtfyURL != "" {
			router.Add(&notify.NtfyProvider{BaseURL: cfg.NtfyURL})
		}
	}
	var notifier notify.Sender = notify.NewGuarded(router, 5, 30*time.Second)
	var publisher bus.Publisher = bus.MockPublisher{}
	if !cfg.Demo && cfg.GCPProjectID != "" {
		publisher = &bus.GCPPubSub{ProjectID: cfg.GCPProjectID}
	}
	executor := action.NewGuarded(action.NewIdempotent(&action.HTTPExecutor{Targets: cfg.ActionTargets}), 5, 30*time.Second)
	svc := service.New(st, notifier, publisher, executor, cfg.PubSubTopic)
	svc.Log = logger
	svc.VerifyProbeURL = cfg.VerifyProbeURL
	if cfg.ForgeBaseURL != "" {
		svc.Decisions = forge.NewClient(cfg.ForgeBaseURL, cfg.ForgeAPIKey)
		logger.Info("Forge Decision Records enabled", "base_url", cfg.ForgeBaseURL)
	}
	if cfg.Demo {
		if err := demo.Seed(ctx, st, svc, cfg.Tenant); err != nil {
			logger.Error("seed failed", "error", err)
			os.Exit(1)
		}
	}
	go svc.RunWorkerPools(ctx, service.WorkerPools{
		Interval: cfg.WorkerInterval,
		NotifyWorkers: cfg.NotifyWorkers, EscalateWorkers: cfg.EscalateWorkers,
		ActionWorkers: cfg.ActionWorkers, OutboxWorkers: cfg.OutboxWorkers,
		BatchSize: cfg.JobBatchSize, Lease: 30 * time.Second,
	})

	api := httpapi.New(cfg, svc, logger)
	webUIEmbedded := false
	if h, ok := webui.Handler(); ok {
		api.Static = h
		webUIEmbedded = true
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	tlsEnabled := cfg.TLSCert != "" && cfg.TLSKey != ""
	go func() {
		logger.Info("Zyvor Relay listening", "addr", cfg.Addr, "demo", cfg.Demo, "user", cfg.DemoUser, "tls", tlsEnabled, "web_ui", webUIEmbedded)
		var err error
		if tlsEnabled {
			err = srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http failed", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdown, cc := context.WithTimeout(context.Background(), 10*time.Second)
	defer cc()
	_ = srv.Shutdown(shutdown)
}
