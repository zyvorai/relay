// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/forge"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

// RuntimeHooks holds live pointers so admin Settings can hot-apply without restart.
type RuntimeHooks struct {
	HTTPExec *action.HTTPExecutor
	SMS      *notify.WebhookProvider
	WhatsApp *notify.WebhookProvider
	SMTP     *notify.SMTPProvider
	Slack    *notify.SlackProvider
	Teams    *notify.TeamsProvider
	Ntfy     *notify.NtfyProvider
	FCM      *notify.FCMProvider
}

// IdentityApply updates JWT + OIDC on the HTTP server (wired from main/httpapi).
type IdentityApply func(st domain.TenantSettings)

// SettingsController merges env defaults with durable tenant settings and
// applies them live. Get/Put/EnvFile all take an explicit tenant parameter
// now (genuinely multi-tenant, matching the per-request pattern Policies/
// Categories/Scenarios already use) — TenantID here is just the *process's
// own* tenant: the default when a caller omits one, and the tenant whose
// identity settings (JWT secret/OIDC/public base URL, which stay
// process-wide by design) are applied last during boot so they're the ones
// actually in effect for this process.
type SettingsController struct {
	mu         sync.Mutex
	Store      store.Store
	Cfg        config.Config
	Service    *Service
	Hooks      RuntimeHooks
	TenantID   string
	OnIdentity IdentityApply
}

func (c *SettingsController) envAsSettings(tenant string) domain.TenantSettings {
	cfg := c.Cfg
	targets := map[string]string{}
	for k, v := range cfg.ActionTargets {
		targets[k] = v
	}
	return domain.TenantSettings{
		TenantID:           tenant,
		Demo:               cfg.Demo,
		DemoUser:           cfg.DemoUser,
		DemoPassword:       cfg.DemoPassword,
		JWTSecret:          cfg.JWTSecret,
		PublicBaseURL:      cfg.PublicBaseURL,
		Storage:            cfg.Storage,
		DatabaseURL:        cfg.DatabaseURL,
		TLSCert:            cfg.TLSCert,
		TLSKey:             cfg.TLSKey,
		Addr:               cfg.Addr,
		OIDCIssuer:         cfg.OIDCIssuer,
		OIDCClientID:       cfg.OIDCClientID,
		OIDCClientSecret:   cfg.OIDCClientSecret,
		OIDCRedirectURI:    cfg.OIDCRedirectURI,
		OIDCScopes:         cfg.OIDCScopes,
		OIDCRoleClaim:      cfg.OIDCRoleClaim,
		OIDCAdminGroups:    cfg.OIDCAdminGroups,
		OIDCOperatorGroups: cfg.OIDCOperatorGroups,
		NotifyWorkers:      cfg.NotifyWorkers,
		EscalateWorkers:    cfg.EscalateWorkers,
		ActionWorkers:      cfg.ActionWorkers,
		OutboxWorkers:      cfg.OutboxWorkers,
		JobBatchSize:       cfg.JobBatchSize,
		WorkerInterval:     cfg.WorkerInterval.String(),
		GCPProjectID:       cfg.GCPProjectID,
		PubSubTopic:        cfg.PubSubTopic,
		ActionTargets:      targets,
		VerifyProbeURL:     cfg.VerifyProbeURL,
		SMTPAddr:           cfg.SMTPAddr,
		SMTPFrom:           cfg.SMTPFrom,
		SMTPUser:           cfg.SMTPUser,
		SMTPPassword:       cfg.SMTPPassword,
		SMSWebhookURL:      cfg.SMSWebhookURL,
		WhatsAppWebhookURL: cfg.WhatsAppWebhookURL,
		SlackWebhookURL:    cfg.SlackWebhookURL,
		TeamsWebhookURL:    cfg.TeamsWebhookURL,
		NtfyURL:            cfg.NtfyURL,
		FirebaseProjectID:  cfg.FirebaseProjectID,
		ForgeBaseURL:       cfg.ForgeBaseURL,
		ForgeAPIKey:        cfg.ForgeAPIKey,
	}
}

// coalesce: stored document is source of truth; empty strings fall back to env for unset secrets/paths.
func coalesce(env, stored domain.TenantSettings) domain.TenantSettings {
	out := stored
	out.TenantID = cTenant(stored.TenantID, env.TenantID)
	if out.ActionTargets == nil {
		out.ActionTargets = env.ActionTargets
	}
	out.DemoUser = pick(out.DemoUser, env.DemoUser)
	out.DemoPassword = pick(out.DemoPassword, env.DemoPassword)
	out.JWTSecret = pick(out.JWTSecret, env.JWTSecret)
	out.PublicBaseURL = pick(out.PublicBaseURL, env.PublicBaseURL)
	out.Storage = pick(out.Storage, env.Storage)
	out.DatabaseURL = pick(out.DatabaseURL, env.DatabaseURL)
	out.TLSCert = pick(out.TLSCert, env.TLSCert)
	out.TLSKey = pick(out.TLSKey, env.TLSKey)
	out.Addr = pick(out.Addr, env.Addr)
	out.OIDCIssuer = pick(out.OIDCIssuer, env.OIDCIssuer)
	out.OIDCClientID = pick(out.OIDCClientID, env.OIDCClientID)
	out.OIDCClientSecret = pick(out.OIDCClientSecret, env.OIDCClientSecret)
	out.OIDCRedirectURI = pick(out.OIDCRedirectURI, env.OIDCRedirectURI)
	out.OIDCScopes = pick(out.OIDCScopes, env.OIDCScopes)
	out.OIDCRoleClaim = pick(out.OIDCRoleClaim, env.OIDCRoleClaim)
	out.OIDCAdminGroups = pick(out.OIDCAdminGroups, env.OIDCAdminGroups)
	out.OIDCOperatorGroups = pick(out.OIDCOperatorGroups, env.OIDCOperatorGroups)
	if out.NotifyWorkers == 0 {
		out.NotifyWorkers = env.NotifyWorkers
	}
	if out.EscalateWorkers == 0 {
		out.EscalateWorkers = env.EscalateWorkers
	}
	if out.ActionWorkers == 0 {
		out.ActionWorkers = env.ActionWorkers
	}
	if out.OutboxWorkers == 0 {
		out.OutboxWorkers = env.OutboxWorkers
	}
	if out.JobBatchSize == 0 {
		out.JobBatchSize = env.JobBatchSize
	}
	out.WorkerInterval = pick(out.WorkerInterval, env.WorkerInterval)
	out.GCPProjectID = pick(out.GCPProjectID, env.GCPProjectID)
	out.PubSubTopic = pick(out.PubSubTopic, env.PubSubTopic)
	out.VerifyProbeURL = pick(out.VerifyProbeURL, env.VerifyProbeURL)
	out.SMTPAddr = pick(out.SMTPAddr, env.SMTPAddr)
	out.SMTPFrom = pick(out.SMTPFrom, env.SMTPFrom)
	out.SMTPUser = pick(out.SMTPUser, env.SMTPUser)
	out.SMTPPassword = pick(out.SMTPPassword, env.SMTPPassword)
	out.SMSWebhookURL = pick(out.SMSWebhookURL, env.SMSWebhookURL)
	out.WhatsAppWebhookURL = pick(out.WhatsAppWebhookURL, env.WhatsAppWebhookURL)
	out.SlackWebhookURL = pick(out.SlackWebhookURL, env.SlackWebhookURL)
	out.TeamsWebhookURL = pick(out.TeamsWebhookURL, env.TeamsWebhookURL)
	out.NtfyURL = pick(out.NtfyURL, env.NtfyURL)
	out.FirebaseProjectID = pick(out.FirebaseProjectID, env.FirebaseProjectID)
	out.ForgeBaseURL = pick(out.ForgeBaseURL, env.ForgeBaseURL)
	out.ForgeAPIKey = pick(out.ForgeAPIKey, env.ForgeAPIKey)
	return out
}

func pick(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}
func cTenant(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// Apply hot-applies tenant's live settings into the shared dispatch layer.
// Action targets, verify-probe URL, Forge, and every notify-channel config
// are stored per-tenant (see the *ForTenant setters on HTTPExecutor/notify
// providers/Service) so two tenants' live settings never collide. OIDC/JWT
// secret/public base URL (via OnIdentity) and FCM project ID remain
// process-wide by design — see the plan's explicit scope exclusions.
func (c *SettingsController) Apply(tenant string, st domain.TenantSettings) (hot, restart []string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.Hooks.HTTPExec != nil && st.ActionTargets != nil {
		c.Hooks.HTTPExec.SetTargetsForTenant(tenant, st.ActionTargets)
		hot = append(hot, "action_targets")
	}
	if c.Service != nil {
		c.Service.SetVerifyProbeURLForTenant(tenant, st.VerifyProbeURL)
		hot = append(hot, "verify_probe_url")
		if st.ForgeBaseURL != "" {
			c.Service.SetDecisionsForTenant(tenant, forge.NewClient(st.ForgeBaseURL, st.ForgeAPIKey))
			hot = append(hot, "forge")
		}
	}
	if c.Hooks.SMS != nil {
		c.Hooks.SMS.SetURLForTenant(tenant, st.SMSWebhookURL)
		hot = append(hot, "sms_webhook_url")
	}
	if c.Hooks.WhatsApp != nil {
		c.Hooks.WhatsApp.SetURLForTenant(tenant, st.WhatsAppWebhookURL)
		hot = append(hot, "whatsapp_webhook_url")
	}
	if c.Hooks.SMTP != nil {
		c.Hooks.SMTP.SetConfigForTenant(tenant, notify.SMTPConfig{
			Addr: st.SMTPAddr, From: st.SMTPFrom, User: st.SMTPUser, Password: st.SMTPPassword,
		})
		hot = append(hot, "smtp")
	}
	if c.Hooks.Slack != nil {
		c.Hooks.Slack.SetURLForTenant(tenant, st.SlackWebhookURL)
		hot = append(hot, "slack_webhook_url")
	}
	if c.Hooks.Teams != nil {
		c.Hooks.Teams.SetURLForTenant(tenant, st.TeamsWebhookURL)
		hot = append(hot, "teams_webhook_url")
	}
	if c.Hooks.Ntfy != nil {
		c.Hooks.Ntfy.SetBaseURLForTenant(tenant, st.NtfyURL)
		hot = append(hot, "ntfy_url")
	}
	if c.Hooks.FCM != nil {
		// Process-wide by design (one Firebase project per deployment is
		// normal) — whichever tenant last saves wins, same as before.
		c.Hooks.FCM.ProjectID = st.FirebaseProjectID
		hot = append(hot, "firebase_project_id")
	}
	if c.OnIdentity != nil {
		// Process-wide by design (JWT secret/OIDC/public base URL) — see
		// the plan's explicit scope exclusion for multi-tenant OIDC.
		c.OnIdentity(st)
		hot = append(hot, "oidc", "jwt_secret", "public_base_url", "demo_login")
	}
	restart = []string{
		"storage", "database_url", "tls_cert", "tls_key", "addr",
		"notify_workers", "escalate_workers", "action_workers", "outbox_workers",
		"job_batch_size", "worker_interval", "demo", "gcp_project_id",
	}
	return hot, restart
}

// LoadAndApply hot-applies every registered tenant's stored settings at
// boot, not just the process's own tenant — otherwise a pre-existing
// tenant's action targets/notify config would stay empty in the dispatch
// layer until someone next visits its Settings screen. The process's own
// tenant is applied LAST so its identity settings (JWT/OIDC/public base
// URL — process-wide by design) are the ones actually in effect,
// regardless of how many other tenants are registered.
func (c *SettingsController) LoadAndApply(ctx context.Context) error {
	tenants, err := c.Store.ListTenants(ctx)
	if err != nil {
		return err
	}
	applyOne := func(tenant string) error {
		base := c.envAsSettings(tenant)
		stored, err := c.Store.GetTenantSettings(ctx, tenant)
		if errors.Is(err, store.ErrNotFound) {
			c.Apply(tenant, base)
			return nil
		}
		if err != nil {
			return err
		}
		c.Apply(tenant, coalesce(base, stored))
		return nil
	}
	for _, t := range tenants {
		if t.ID == c.TenantID {
			continue // applied last, below
		}
		if err := applyOne(t.ID); err != nil {
			return err
		}
	}
	// Apply the process's own tenant last (and unconditionally — it may not
	// be registered yet on first boot, before main.go's auto-registration).
	return applyOne(c.TenantID)
}

// EffectiveSettings returns tenant's merged env+stored settings with secrets
// intact — for internal callers only (e.g. login's demo-credential check).
// The HTTP-facing Get masks secrets via maskView before returning.
func (c *SettingsController) EffectiveSettings(ctx context.Context, tenant string) (domain.TenantSettings, error) {
	base := c.envAsSettings(tenant)
	stored, err := c.Store.GetTenantSettings(ctx, tenant)
	if err == nil {
		return coalesce(base, stored), nil
	}
	if errors.Is(err, store.ErrNotFound) {
		return base, nil
	}
	return domain.TenantSettings{}, err
}

func maskView(st domain.TenantSettings) (domain.TenantSettings, map[string]bool) {
	secrets := map[string]bool{
		"smtp_password":      st.SMTPPassword != "",
		"forge_api_key":      st.ForgeAPIKey != "",
		"jwt_secret":         st.JWTSecret != "",
		"database_url":       st.DatabaseURL != "",
		"demo_password":      st.DemoPassword != "",
		"oidc_client_secret": st.OIDCClientSecret != "",
	}
	view := st
	view.SMTPPassword = ""
	view.ForgeAPIKey = ""
	view.JWTSecret = ""
	view.DatabaseURL = ""
	view.DemoPassword = ""
	view.OIDCClientSecret = ""
	return view, secrets
}

func (c *SettingsController) Get(ctx context.Context, tenant string) (domain.SettingsResponse, error) {
	source := "env"
	if _, err := c.Store.GetTenantSettings(ctx, tenant); err == nil {
		source = "store"
	} else if !errors.Is(err, store.ErrNotFound) {
		return domain.SettingsResponse{}, err
	}
	merged, err := c.EffectiveSettings(ctx, tenant)
	if err != nil {
		return domain.SettingsResponse{}, err
	}
	view, secrets := maskView(merged)
	boot := map[string]any{
		"process_demo":    c.Cfg.Demo,
		"process_storage": c.Cfg.Storage,
		"process_tls":     c.Cfg.TLSCert != "" && c.Cfg.TLSKey != "",
		"oidc_live":       merged.OIDCIssuer != "" && merged.OIDCClientID != "",
		"note":            "All fields below are editable in UX. storage/database_url/tls/addr/workers/demo provider mode need a Revati restart to fully take effect after save.",
	}
	_, restart := c.ApplyPreviewRestart()
	return domain.SettingsResponse{
		Editable: view, Secrets: secrets, Bootstrap: boot, Source: source,
		RestartRequired: restart,
		HotApplied:      []string{"action_targets", "verify_probe_url", "notify_webhooks", "smtp", "forge", "oidc", "jwt_secret", "public_base_url"},
	}, nil
}

// EnvFile renders effective settings as env lines for check-prod-config.sh.
// Secrets are omitted unless includeSecrets is true.
func (c *SettingsController) EnvFile(ctx context.Context, tenant string, includeSecrets bool) (string, error) {
	merged, err := c.EffectiveSettings(ctx, tenant)
	if err != nil {
		return "", err
	}
	b := &strings.Builder{}
	w := func(k, v string) {
		if v == "" {
			return
		}
		fmt.Fprintf(b, "%s=%s\n", k, v)
	}
	if merged.Demo {
		w("REVATI_DEMO", "true")
	} else {
		w("REVATI_DEMO", "false")
	}
	if includeSecrets {
		w("REVATI_JWT_SECRET", merged.JWTSecret)
		w("DATABASE_URL", merged.DatabaseURL)
		w("SMTP_PASSWORD", merged.SMTPPassword)
		w("REVATI_FORGE_API_KEY", merged.ForgeAPIKey)
		w("REVATI_OIDC_CLIENT_SECRET", merged.OIDCClientSecret)
	}
	w("REVATI_STORAGE", merged.Storage)
	w("REVATI_PUBLIC_BASE_URL", merged.PublicBaseURL)
	w("REVATI_VERIFY_PROBE_URL", merged.VerifyProbeURL)
	w("REVATI_OIDC_ISSUER", merged.OIDCIssuer)
	w("REVATI_OIDC_CLIENT_ID", merged.OIDCClientID)
	w("REVATI_OIDC_REDIRECT_URI", merged.OIDCRedirectURI)
	w("REVATI_OIDC_ADMIN_GROUPS", merged.OIDCAdminGroups)
	w("REVATI_OIDC_OPERATOR_GROUPS", merged.OIDCOperatorGroups)
	w("REVATI_TLS_CERT", merged.TLSCert)
	w("REVATI_TLS_KEY", merged.TLSKey)
	w("SMTP_ADDR", merged.SMTPAddr)
	w("SMTP_FROM", merged.SMTPFrom)
	if len(merged.ActionTargets) > 0 {
		parts := make([]string, 0, len(merged.ActionTargets))
		for k, v := range merged.ActionTargets {
			parts = append(parts, k+"="+v)
		}
		sort.Strings(parts)
		w("REVATI_ACTION_TARGETS", strings.Join(parts, ","))
	}
	return b.String(), nil
}

func (c *SettingsController) ApplyPreviewRestart() ([]string, []string) {
	return nil, []string{
		"storage", "database_url", "tls_cert", "tls_key", "addr",
		"notify_workers", "escalate_workers", "action_workers", "outbox_workers",
		"job_batch_size", "worker_interval", "demo", "gcp_project_id",
	}
}

func preserveSecret(in, prev, env string) string {
	if strings.TrimSpace(in) != "" {
		return in
	}
	if strings.TrimSpace(prev) != "" {
		return prev
	}
	return env
}

func (c *SettingsController) Put(ctx context.Context, tenant string, in domain.TenantSettings, actor string) (domain.SettingsResponse, error) {
	base := c.envAsSettings(tenant)
	prev, err := c.Store.GetTenantSettings(ctx, tenant)
	if err != nil && !errors.Is(err, store.ErrNotFound) {
		return domain.SettingsResponse{}, err
	}
	if errors.Is(err, store.ErrNotFound) {
		prev = domain.TenantSettings{TenantID: tenant}
	}
	in.SMTPPassword = preserveSecret(in.SMTPPassword, prev.SMTPPassword, base.SMTPPassword)
	in.ForgeAPIKey = preserveSecret(in.ForgeAPIKey, prev.ForgeAPIKey, base.ForgeAPIKey)
	in.JWTSecret = preserveSecret(in.JWTSecret, prev.JWTSecret, base.JWTSecret)
	in.DatabaseURL = preserveSecret(in.DatabaseURL, prev.DatabaseURL, base.DatabaseURL)
	in.DemoPassword = preserveSecret(in.DemoPassword, prev.DemoPassword, base.DemoPassword)
	in.OIDCClientSecret = preserveSecret(in.OIDCClientSecret, prev.OIDCClientSecret, base.OIDCClientSecret)
	in.TenantID = tenant
	in.UpdatedAt = time.Now().UTC()
	in.UpdatedBy = actor
	if in.ActionTargets == nil {
		in.ActionTargets = map[string]string{}
	}
	if err := c.Store.PutTenantSettings(ctx, in); err != nil {
		return domain.SettingsResponse{}, err
	}
	eff := coalesce(base, in)
	hot, restart := c.Apply(tenant, eff)
	out, err := c.Get(ctx, tenant)
	if err != nil {
		return domain.SettingsResponse{}, err
	}
	out.HotApplied = hot
	out.RestartRequired = restart
	return out, nil
}
