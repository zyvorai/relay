// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Addr               string
	Tenant             string
	Storage            string
	DatabaseURL        string
	Demo               bool
	DemoUser           string
	DemoPassword       string
	SuperAdminUser     string
	SuperAdminPassword string
	JWTSecret          string
	PublicBaseURL      string
	SMSAuthToken       string // Twilio auth token; when set, POST /v1/inbound/sms accepts signed replies
	WorkerInterval     time.Duration
	GCPProjectID       string
	PubSubTopic        string
	FirebaseProjectID  string
	SMTPAddr           string
	SMTPFrom           string
	SMTPUser           string
	SMTPPassword       string
	SMSWebhookURL      string
	WhatsAppWebhookURL string
	ActionTargets      map[string]string
	OIDCIssuer         string
	OIDCClientID       string
	OIDCClientSecret   string
	OIDCRedirectURI    string
	OIDCScopes         string
	OIDCRoleClaim      string
	OIDCAdminGroups    string
	OIDCOperatorGroups string
	SlackWebhookURL    string
	TeamsWebhookURL    string
	ForgeBaseURL       string
	ForgeAPIKey        string
	VerifyProbeURL     string // optional default HTTP probe when event lacks verification_probe
	NtfyURL            string // optional ntfy.sh-compatible base URL for channel "ntfy"
	NotifyWorkers      int
	EscalateWorkers    int
	ActionWorkers      int
	WebhookWorkers     int
	OutboxWorkers      int
	JobBatchSize       int
	TLSCert            string // path to PEM cert; set with TLSKey to serve HTTPS instead of HTTP
	TLSKey             string // path to PEM private key
	TLSInsecure        bool   // skip TLS verify on outbound action gateway HTTPS (lab only)
	LoginRateLimit     int    // max POST /v1/auth/login attempts per client IP per minute
	EventRateLimit     int    // max POST /v1/events per tenant per minute
	// EventRetentionDays deletes finished (verified/failed/escalated) events older than
	// this many days; 0 keeps everything. Minimum 7 (see internal/retention).
	EventRetentionDays int
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func envBool(k string, d bool) bool {
	v := os.Getenv(k)
	if v == "" {
		return d
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return d
	}
	return b
}
func envDuration(k string, d time.Duration) time.Duration {
	v := os.Getenv(k)
	if v == "" {
		return d
	}
	x, err := time.ParseDuration(v)
	if err != nil {
		return d
	}
	return x
}
func envInt(k string, d int) int {
	v := os.Getenv(k)
	if v == "" {
		return d
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return d
	}
	return n
}
func parseMap(v string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(v, ",") {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) == 2 && kv[0] != "" && kv[1] != "" {
			out[kv[0]] = kv[1]
		}
	}
	return out
}

func Load() Config {
	return Config{
		// Tenant has no product-branded default (was "fasal-demo") — leave
		// RELAY_TENANT unset for a genuinely empty tenant registry at boot
		// (see main.go's guarded auto-registration/seed calls); set it to
		// bootstrap exactly one tenant the old single-tenant way.
		Addr: env("RELAY_ADDR", ":8080"), Tenant: env("RELAY_TENANT", ""),
		Storage: env("RELAY_STORAGE", "memory"), DatabaseURL: env("DATABASE_URL", "postgres://relay:relay@localhost:5432/relay?sslmode=disable"),
		Demo: envBool("RELAY_DEMO", true), DemoUser: env("RELAY_DEMO_USER", "demo"), DemoPassword: env("RELAY_DEMO_PASSWORD", "demo"),
		SuperAdminUser: os.Getenv("RELAY_SUPERADMIN_USER"), SuperAdminPassword: os.Getenv("RELAY_SUPERADMIN_PASSWORD"),
		JWTSecret: env("RELAY_JWT_SECRET", "change-me-in-production"), PublicBaseURL: env("RELAY_PUBLIC_BASE_URL", "http://localhost:8080"), SMSAuthToken: os.Getenv("RELAY_SMS_AUTH_TOKEN"),
		WorkerInterval: envDuration("RELAY_WORKER_INTERVAL", 750*time.Millisecond),
		GCPProjectID:   os.Getenv("GCP_PROJECT_ID"), PubSubTopic: env("GCP_PUBSUB_TOPIC", "zyvor-relay-events"), FirebaseProjectID: os.Getenv("FIREBASE_PROJECT_ID"),
		SMTPAddr: os.Getenv("SMTP_ADDR"), SMTPFrom: os.Getenv("SMTP_FROM"), SMTPUser: os.Getenv("SMTP_USER"), SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SMSWebhookURL: os.Getenv("SMS_WEBHOOK_URL"), WhatsAppWebhookURL: os.Getenv("WHATSAPP_WEBHOOK_URL"),
		ActionTargets: parseMap(env("RELAY_ACTION_TARGETS", "farm-controller=mock://farm-controller")),
		OIDCIssuer: env("RELAY_OIDC_ISSUER", ""), OIDCClientID: env("RELAY_OIDC_CLIENT_ID", ""),
		OIDCClientSecret: env("RELAY_OIDC_CLIENT_SECRET", ""),
		OIDCRedirectURI: env("RELAY_OIDC_REDIRECT_URI", ""),
		OIDCScopes: env("RELAY_OIDC_SCOPES", "openid profile email"),
		OIDCRoleClaim: env("RELAY_OIDC_ROLE_CLAIM", "groups"), OIDCAdminGroups: env("RELAY_OIDC_ADMIN_GROUPS", ""),
		OIDCOperatorGroups: env("RELAY_OIDC_OPERATOR_GROUPS", ""),
		SlackWebhookURL: os.Getenv("SLACK_WEBHOOK_URL"), TeamsWebhookURL: os.Getenv("TEAMS_WEBHOOK_URL"),
		ForgeBaseURL: env("RELAY_FORGE_BASE_URL", ""), ForgeAPIKey: env("RELAY_FORGE_API_KEY", ""),
		VerifyProbeURL: env("RELAY_VERIFY_PROBE_URL", ""),
		NtfyURL: env("NTFY_URL", ""),
		NotifyWorkers: envInt("RELAY_NOTIFY_WORKERS", 4), EscalateWorkers: envInt("RELAY_ESCALATE_WORKERS", 2),
		ActionWorkers: envInt("RELAY_ACTION_WORKERS", 2), OutboxWorkers: envInt("RELAY_OUTBOX_WORKERS", 1), WebhookWorkers: envInt("RELAY_WEBHOOK_WORKERS", 2),
		JobBatchSize: envInt("RELAY_JOB_BATCH_SIZE", 20),
		TLSCert: os.Getenv("RELAY_TLS_CERT"), TLSKey: os.Getenv("RELAY_TLS_KEY"),
		TLSInsecure:    envBool("RELAY_TLS_INSECURE", false),
		LoginRateLimit: envInt("RELAY_LOGIN_RATE_LIMIT", 10),
		EventRateLimit: envInt("RELAY_EVENT_RATE_LIMIT", 300),
		EventRetentionDays: envInt("RELAY_EVENT_RETENTION_DAYS", 0),
	}
}
