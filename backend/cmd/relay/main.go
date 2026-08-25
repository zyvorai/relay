package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/action"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/bus"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/config"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/demo"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/httpapi"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/notify"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/service"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/storefactory"
)

func main() {
	logger := log.New(os.Stdout, "relay ", log.LstdFlags|log.LUTC|log.Lmsgprefix)
	cfg := config.Load()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	st, closeStore, err := storefactory.Open(ctx, cfg)
	if err != nil {
		logger.Fatal(err)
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
	} else {
		router.Add(&notify.FCMProvider{ProjectID: cfg.FirebaseProjectID})
		router.Add(notify.NewWebhook("sms", "sms-webhook", cfg.SMSWebhookURL))
		router.Add(notify.NewWebhook("whatsapp", "whatsapp-webhook", cfg.WhatsAppWebhookURL))
		router.Add(&notify.SMTPProvider{Addr: cfg.SMTPAddr, From: cfg.SMTPFrom, User: cfg.SMTPUser, Password: cfg.SMTPPassword})
		router.Add(&notify.SlackProvider{WebhookURL: cfg.SlackWebhookURL})
		router.Add(&notify.TeamsProvider{WebhookURL: cfg.TeamsWebhookURL})
	}
	var publisher bus.Publisher = bus.MockPublisher{}
	if !cfg.Demo && cfg.GCPProjectID != "" {
		publisher = &bus.GCPPubSub{ProjectID: cfg.GCPProjectID}
	}
	executor := action.NewIdempotent(&action.HTTPExecutor{Targets: cfg.ActionTargets})
	svc := service.New(st, router, publisher, executor, cfg.PubSubTopic)
	if cfg.Demo {
		if err := demo.Seed(ctx, st, svc, cfg.Tenant); err != nil {
			logger.Fatalf("seed: %v", err)
		}
	}
	go svc.RunWorker(ctx, cfg.WorkerInterval)

	api := httpapi.New(cfg, svc, logger)
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 90 * time.Second}
	go func() {
		logger.Printf("Zyvor Relay listening on %s demo=%v user=%s", cfg.Addr, cfg.Demo, cfg.DemoUser)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("http: %v", err)
		}
	}()
	<-ctx.Done()
	shutdown, cc := context.WithTimeout(context.Background(), 10*time.Second)
	defer cc()
	_ = srv.Shutdown(shutdown)
}
