// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func TestSettingsPutAndApply(t *testing.T) {
	st := memory.New()
	httpExec := action.NewHTTPExecutor("t", map[string]string{"farm-controller": "mock://x"}, false)
	sms := notify.NewWebhook("sms", "sms-webhook", "t", "")
	smtp := notify.NewSMTP("t", notify.SMTPConfig{})
	router := notify.NewRouter(notify.NewMock("fcm"))
	svc := New(st, router, bus.MockPublisher{}, action.NewIdempotent(httpExec), "t")
	ctl := &SettingsController{
		Store: st, Cfg: config.Config{Tenant: "t", ActionTargets: map[string]string{"farm-controller": "mock://x"}},
		Service: svc, TenantID: "t",
		Hooks: RuntimeHooks{HTTPExec: httpExec, SMS: sms, SMTP: smtp},
	}
	ctx := context.Background()
	_, err := ctl.Put(ctx, "t", domain.TenantSettings{
		ActionTargets:  map[string]string{"farm-controller": "http://127.0.0.1:8090/v1/actions"},
		VerifyProbeURL: "http://probe/health",
		SMSWebhookURL:  "http://sms.example/hook",
		SMTPAddr:       "smtp.example:587",
		SMTPFrom:       "revati@example",
		SMTPPassword:   "secret",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	if svc.VerifyProbeURLFor("t") != "http://probe/health" {
		t.Fatalf("probe=%q", svc.VerifyProbeURLFor("t"))
	}
	if sms.Health(ctx).State != "healthy" {
		t.Fatalf("sms not healthy")
	}
	stored, _ := st.GetTenantSettings(ctx, "t")
	if stored.SMTPAddr != "smtp.example:587" {
		t.Fatalf("smtp=%q", stored.SMTPAddr)
	}
	got, err := ctl.Get(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	if got.Editable.SMTPPassword != "" {
		t.Fatal("password must be masked")
	}
	if !got.Secrets["smtp_password"] {
		t.Fatal("smtp_password should be set")
	}
	// Empty password on PUT keeps previous
	_, err = ctl.Put(ctx, "t", domain.TenantSettings{
		ActionTargets: map[string]string{"farm-controller": "http://127.0.0.1:8090/v1/actions"},
		SMTPAddr:      "smtp.example:587",
		SMTPFrom:      "revati@example",
	}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	stored, _ = st.GetTenantSettings(ctx, "t")
	if stored.SMTPPassword != "secret" {
		t.Fatalf("password not preserved: %q", stored.SMTPPassword)
	}
}
