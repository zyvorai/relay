// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/catalog"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/demo"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/forge"
	"github.com/zyvorai/zyvor-revati/backend/internal/httpapi"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/retention"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/storefactory"
	"github.com/zyvorai/zyvor-revati/backend/internal/webui"
)

// version is set at release time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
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
	var smsWH, waWH *notify.WebhookProvider
	var smtpP *notify.SMTPProvider
	var slackP *notify.SlackProvider
	var teamsP *notify.TeamsProvider
	var ntfyP *notify.NtfyProvider
	var fcmP *notify.FCMProvider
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
		tokenURL := os.Getenv("GOOGLE_TOKEN_URL")
		fcmP = &notify.FCMProvider{
			ProjectID: cfg.FirebaseProjectID,
			Tokens:    notify.TokenSource{MetadataURL: tokenURL},
		}
		smsWH = notify.NewWebhook("sms", "sms-webhook", cfg.Tenant, cfg.SMSWebhookURL)
		waWH = notify.NewWebhook("whatsapp", "whatsapp-webhook", cfg.Tenant, cfg.WhatsAppWebhookURL)
		smtpP = notify.NewSMTP(cfg.Tenant, notify.SMTPConfig{Addr: cfg.SMTPAddr, From: cfg.SMTPFrom, User: cfg.SMTPUser, Password: cfg.SMTPPassword})
		slackP = notify.NewSlack(cfg.Tenant, cfg.SlackWebhookURL)
		teamsP = notify.NewTeams(cfg.Tenant, cfg.TeamsWebhookURL)
		router.Add(fcmP)
		router.Add(smsWH)
		router.Add(waWH)
		router.Add(smtpP)
		router.Add(slackP)
		router.Add(teamsP)
		ntfyP = notify.NewNtfy(cfg.Tenant, cfg.NtfyURL)
		router.Add(ntfyP)
	}
	var notifier notify.Sender = notify.NewGuarded(router, 5, 30*time.Second)
	var publisher bus.Publisher = bus.MockPublisher{}
	if !cfg.Demo && cfg.GCPProjectID != "" {
		publisher = &bus.GCPPubSub{ProjectID: cfg.GCPProjectID}
	}
	httpExec := action.NewHTTPExecutor(cfg.Tenant, cfg.ActionTargets, cfg.TLSInsecure)
	executor := action.NewGuarded(action.NewIdempotent(httpExec), 5, 30*time.Second)
	svc := service.New(st, notifier, publisher, executor, cfg.PubSubTopic)
	svc.Log = logger
	svc.SetVerifyProbeURLForTenant(cfg.Tenant, cfg.VerifyProbeURL)
	if cfg.ForgeBaseURL != "" {
		svc.SetDecisionsForTenant(cfg.Tenant, forge.NewClient(cfg.ForgeBaseURL, cfg.ForgeAPIKey))
		logger.Info("Forge Decision Records enabled", "base_url", cfg.ForgeBaseURL)
	}

	settings := &service.SettingsController{
		Store: st, Cfg: cfg, Service: svc, TenantID: cfg.Tenant,
		Hooks: service.RuntimeHooks{
			HTTPExec: httpExec, SMS: smsWH, WhatsApp: waWH, SMTP: smtpP,
			Slack: slackP, Teams: teamsP, Ntfy: ntfyP, FCM: fcmP,
		},
	}
	api := httpapi.New(cfg, svc, logger)
	api.Settings = settings
	settings.OnIdentity = func(st domain.TenantSettings) {
		if st.JWTSecret != "" {
			api.Auth.Secret = []byte(st.JWTSecret)
		}
		api.Cfg.Demo = st.Demo
		if st.DemoUser != "" {
			api.Cfg.DemoUser = st.DemoUser
		}
		if st.DemoPassword != "" {
			api.Cfg.DemoPassword = st.DemoPassword
		}
		if st.PublicBaseURL != "" {
			api.Cfg.PublicBaseURL = st.PublicBaseURL
		}
		api.Cfg.OIDCIssuer = st.OIDCIssuer
		api.Cfg.OIDCClientID = st.OIDCClientID
		api.Cfg.OIDCClientSecret = st.OIDCClientSecret
		api.Cfg.OIDCRedirectURI = st.OIDCRedirectURI
		api.Cfg.OIDCScopes = st.OIDCScopes
		api.Cfg.OIDCRoleClaim = st.OIDCRoleClaim
		api.Cfg.OIDCAdminGroups = st.OIDCAdminGroups
		api.Cfg.OIDCOperatorGroups = st.OIDCOperatorGroups
		if api.OIDC != nil {
			api.OIDC.Reconfigure(auth.OIDCConfig{
				Issuer: st.OIDCIssuer, ClientID: st.OIDCClientID, ClientSecret: st.OIDCClientSecret,
				RedirectURI: st.OIDCRedirectURI, Scopes: st.OIDCScopes, RoleClaim: st.OIDCRoleClaim,
				AdminGroups: auth.ParseCSVGroups(st.OIDCAdminGroups), OperatorGroups: auth.ParseCSVGroups(st.OIDCOperatorGroups),
				Tenant: cfg.Tenant,
			})
		}
	}
	if err := settings.LoadAndApply(ctx); err != nil {
		logger.Warn("settings load failed; using env defaults", "error", err)
	}

	// Auto-register this process's own tenant if REVATI_TENANT is set and
	// isn't already in the registry — lets pre-existing single-tenant
	// deployments (this process was likely running before the tenant
	// registry existed) keep working with zero manual migration step.
	// REVATI_TENANT unset (default) means a genuinely empty tenant registry
	// at boot — only the superadmin can provision the first tenant.
	if cfg.Tenant != "" {
		if _, err := st.GetTenant(ctx, cfg.Tenant); errors.Is(err, store.ErrNotFound) {
			now := time.Now().UTC()
			if err := st.PutTenant(ctx, domain.Tenant{
				ID: cfg.Tenant, Name: cfg.Tenant, Status: "active", Builtin: false,
				CreatedAt: now, UpdatedAt: now,
			}); err != nil {
				logger.Error("tenant auto-registration failed", "error", err)
				os.Exit(1)
			}
		}

		if err := catalog.SeedIfEmpty(ctx, st, cfg.Tenant); err != nil {
			logger.Error("category catalog seed failed", "error", err)
			os.Exit(1)
		}

		if cfg.Demo {
			if err := demo.Seed(ctx, st, svc, cfg.Tenant); err != nil {
				logger.Error("seed failed", "error", err)
				os.Exit(1)
			}
		}
	}
	go svc.RunWorkerPools(ctx, service.WorkerPools{
		Interval:        cfg.WorkerInterval,
		NotifyWorkers:   cfg.NotifyWorkers,
		EscalateWorkers: cfg.EscalateWorkers,
		ActionWorkers:   cfg.ActionWorkers,
		WebhookWorkers:  cfg.WebhookWorkers,
		OutboxWorkers:   cfg.OutboxWorkers,
		BatchSize:       cfg.JobBatchSize,
		Lease:           30 * time.Second,
	})

	go retention.Run(ctx, st, cfg.EventRetentionDays, time.Hour, logger)

	webUIEmbedded := false
	if h, ok := webui.Handler(); ok {
		api.Static = h
		webUIEmbedded = true
	}
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	tlsEnabled := cfg.TLSCert != "" && cfg.TLSKey != ""
	go func() {
		logger.Info("Zyvor Revati listening", "version", version, "addr", cfg.Addr, "demo", cfg.Demo, "user", cfg.DemoUser, "tls", tlsEnabled, "web_ui", webUIEmbedded)
		var err error
		if tlsEnabled {
			err = srv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped", "error", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	shutdown, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()
	_ = srv.Shutdown(shutdown)
}
