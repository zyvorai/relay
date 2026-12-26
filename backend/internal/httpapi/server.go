// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/ingest"
	"github.com/zyvorai/zyvor-revati/backend/internal/jsonschema"
	"github.com/zyvorai/zyvor-revati/backend/internal/metrics"
	"github.com/zyvorai/zyvor-revati/backend/internal/ratelimit"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/suppress"
)

type Server struct {
	Cfg      config.Config
	Service  *service.Service
	Settings *service.SettingsController
	Auth     auth.Manager
	OIDC     *auth.OIDC
	Logger   *slog.Logger
	// Static, when set, serves the embedded web console for any request
	// that doesn't match a /v1/*, /healthz, /readyz, or /metrics route.
	Static http.Handler

	loginLimiter    *ratelimit.Limiter // keyed by client IP
	eventLimiter    *ratelimit.Limiter // keyed by tenant
	tenantLimiter   *ratelimit.Limiter // keyed by actor — tenant creation, superadmin-only
	exportLimiter   *ratelimit.Limiter // keyed by tenant — bulk event export is heavy
	previewLimiter  *ratelimit.Limiter // keyed by tenant — each preview calls the action gateway
	replyLimiter    *ratelimit.Limiter // keyed by client IP — the reply endpoints are unauthenticated
	insightsLimiter *ratelimit.Limiter // keyed by tenant — reads up to 3000 events; the dashboard loads it on every visit
}

func New(cfg config.Config, svc *service.Service, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	oidc := auth.NewOIDC(auth.OIDCConfig{
		Issuer:         cfg.OIDCIssuer,
		ClientID:       cfg.OIDCClientID,
		ClientSecret:   cfg.OIDCClientSecret,
		RedirectURI:    cfg.OIDCRedirectURI,
		Scopes:         cfg.OIDCScopes,
		RoleClaim:      cfg.OIDCRoleClaim,
		AdminGroups:    auth.ParseCSVGroups(cfg.OIDCAdminGroups),
		OperatorGroups: auth.ParseCSVGroups(cfg.OIDCOperatorGroups),
		Tenant:         cfg.Tenant,
	})
	loginLimit, eventLimit := cfg.LoginRateLimit, cfg.EventRateLimit
	if loginLimit <= 0 {
		loginLimit = 10
	}
	if eventLimit <= 0 {
		eventLimit = 300
	}
	srv := &Server{
		Cfg: cfg, Service: svc, Auth: auth.Manager{Secret: []byte(cfg.JWTSecret)}, OIDC: oidc, Logger: logger,
		loginLimiter:    ratelimit.New(loginLimit, time.Minute),
		eventLimiter:    ratelimit.New(eventLimit, time.Minute),
		tenantLimiter:   ratelimit.New(20, time.Minute),
		exportLimiter:   ratelimit.New(6, time.Minute),
		previewLimiter:  ratelimit.New(30, time.Minute),
		insightsLimiter: ratelimit.New(60, time.Minute),
		replyLimiter:    ratelimit.New(60, time.Minute),
	}
	svc.AckLink = srv.ackLink
	svc.SMSReplies = cfg.SMSAuthToken != ""
	return srv
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.liveness)
	mux.HandleFunc("GET /readyz", s.readiness)
	mux.Handle("GET /metrics", s.metrics())
	mux.Handle("POST /v1/auth/login", rateLimited(http.HandlerFunc(s.login), s.loginLimiter, clientIP))
	mux.Handle("POST /v1/auth/logout", s.authn(http.HandlerFunc(s.logout)))
	mux.HandleFunc("GET /v1/auth/oidc/config", s.oidcConfig)
	mux.HandleFunc("POST /v1/auth/oidc/exchange", s.oidcExchange)
	mux.HandleFunc("POST /v1/auth/oidc/callback", s.oidcCallback)
	mux.Handle("GET /v1/stream", s.authn(auth.Require(http.HandlerFunc(s.stream), auth.PermReadEvents)))
	mux.Handle("GET /v1/dashboard", s.authn(auth.Require(http.HandlerFunc(s.dashboard), auth.PermReadEvents)))
	mux.Handle("GET /v1/events", s.authn(auth.Require(http.HandlerFunc(s.events), auth.PermReadEvents)))
	mux.Handle("POST /v1/events", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.createEvent), s.eventLimiter, tenant), auth.PermProposeEvents)))
	mux.Handle("POST /v1/ingest/alertmanager", s.authn(auth.Require(rateLimited(s.ingestAlerts(ingest.Alertmanager), s.eventLimiter, tenant), auth.PermProposeEvents)))
	mux.Handle("POST /v1/ingest/grafana", s.authn(auth.Require(rateLimited(s.ingestAlerts(ingest.Grafana), s.eventLimiter, tenant), auth.PermProposeEvents)))
	mux.Handle("GET /v1/insights", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.insights), s.insightsLimiter, tenant), auth.PermReadEvents)))
	mux.Handle("GET /v1/events/export", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.exportEvents), s.exportLimiter, tenant), auth.PermReadEvents)))
	mux.Handle("GET /v1/events/{id}", s.authn(auth.Require(http.HandlerFunc(s.eventDetail), auth.PermReadEvents)))
	mux.Handle("GET /v1/events/{id}/timeline", s.authn(auth.Require(http.HandlerFunc(s.timeline), auth.PermReadEvents)))
	mux.Handle("POST /v1/events/{id}/dry-run", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.previewAction), s.previewLimiter, tenant), auth.PermAckEvents)))
	mux.Handle("POST /v1/events/{id}/replay", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.replayEvent), s.eventLimiter, tenant), auth.PermWriteEvents)))
	mux.Handle("GET /r/ack", rateLimited(http.HandlerFunc(s.ackPage), s.replyLimiter, clientIP))
	mux.Handle("POST /v1/reply/ack", rateLimited(http.HandlerFunc(s.ackSubmit), s.replyLimiter, clientIP))
	mux.Handle("POST /v1/inbound/sms", rateLimited(http.HandlerFunc(s.inboundSMS), s.replyLimiter, clientIP))
	mux.Handle("POST /v1/events/{id}/ack", s.authn(auth.Require(http.HandlerFunc(s.ack), auth.PermAckEvents)))
	mux.Handle("GET /v1/actions", s.authn(auth.Require(http.HandlerFunc(s.actions), auth.PermReadEvents)))
	mux.Handle("POST /v1/events/{id}/actions", s.authn(auth.Require(http.HandlerFunc(s.createAction), auth.PermWriteEvents)))
	mux.Handle("POST /v1/actions/{id}/verify", s.authn(auth.Require(http.HandlerFunc(s.verifyAction), auth.PermVerifyAction)))
	mux.Handle("GET /v1/policies", s.authn(auth.Require(http.HandlerFunc(s.policies), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/policies/{id}", s.authn(auth.Require(http.HandlerFunc(s.putPolicy), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/policies/{id}", s.authn(auth.Require(http.HandlerFunc(s.deletePolicy), auth.PermWritePolicies)))
	mux.Handle("GET /v1/categories", s.authn(auth.Require(http.HandlerFunc(s.categories), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/categories/{id}", s.authn(auth.Require(http.HandlerFunc(s.putCategory), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/categories/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteCategory), auth.PermWritePolicies)))
	mux.Handle("POST /v1/categories/{id}/apply", s.authn(auth.Require(http.HandlerFunc(s.applyCategory), auth.PermWritePolicies)))
	mux.Handle("POST /v1/categories/{id}/purge", s.authn(auth.Require(http.HandlerFunc(s.purgeCategory), auth.PermWritePolicies)))
	mux.Handle("GET /v1/scenarios", s.authn(auth.Require(http.HandlerFunc(s.scenarios), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/scenarios/{id}", s.authn(auth.Require(http.HandlerFunc(s.putScenario), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/scenarios/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteScenario), auth.PermWritePolicies)))
	mux.Handle("GET /v1/providers", s.authn(auth.Require(http.HandlerFunc(s.providers), auth.PermReadEvents)))
	mux.Handle("GET /v1/settings", s.authn(auth.Require(http.HandlerFunc(s.getSettings), auth.PermReadPolicies)))
	mux.Handle("GET /v1/settings/env", s.authn(auth.Require(http.HandlerFunc(s.getSettingsEnv), auth.PermWritePolicies)))
	mux.Handle("PUT /v1/settings", s.authn(auth.Require(http.HandlerFunc(s.putSettings), auth.PermWritePolicies)))
	mux.Handle("GET /v1/dlq", s.authn(auth.Require(http.HandlerFunc(s.listDLQ), auth.PermReadEvents)))
	mux.Handle("POST /v1/dlq/{id}/replay", s.authn(auth.Require(http.HandlerFunc(s.replayDLQ), auth.PermWriteEvents)))
	mux.Handle("POST /v1/dlq/{id}/resolve", s.authn(auth.Require(http.HandlerFunc(s.resolveDLQ), auth.PermWriteEvents)))
	mux.Handle("POST /v1/simulate/{scenario}", s.authn(auth.Require(http.HandlerFunc(s.simulate), auth.PermSimulate)))
	mux.Handle("POST /v1/gcp/pubsub/push", s.authn(auth.Require(http.HandlerFunc(s.pubsubPush), auth.PermPubSubPush)))
	mux.Handle("GET /v1/tenants", s.authn(auth.Require(http.HandlerFunc(s.tenants), auth.PermManageTenants)))
	mux.Handle("PUT /v1/tenants/{id}", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.putTenant), s.tenantLimiter, actor), auth.PermManageTenants)))
	mux.Handle("DELETE /v1/tenants/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteTenant), auth.PermManageTenants)))
	mux.Handle("POST /v1/tenants/{id}/purge", s.authn(auth.Require(http.HandlerFunc(s.purgeTenant), auth.PermManageTenants)))
	mux.Handle("GET /v1/api-keys", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.listAPIKeys)), auth.PermManageKeys)))
	mux.Handle("POST /v1/api-keys", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.createAPIKey)), auth.PermManageKeys)))
	mux.Handle("DELETE /v1/api-keys/{id}", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.revokeAPIKey)), auth.PermManageKeys)))
	mux.Handle("GET /v1/silences", s.authn(auth.Require(http.HandlerFunc(s.listSilences), auth.PermReadEvents)))
	mux.Handle("POST /v1/silences", s.authn(auth.Require(http.HandlerFunc(s.createSilence), auth.PermAckEvents)))
	mux.Handle("POST /v1/silences/preview", s.authn(auth.Require(rateLimited(http.HandlerFunc(s.previewSilence), s.insightsLimiter, tenant), auth.PermAckEvents)))
	mux.Handle("POST /v1/silences/{id}/expire", s.authn(auth.Require(http.HandlerFunc(s.expireSilence), auth.PermAckEvents)))
	mux.Handle("GET /v1/inhibitions", s.authn(auth.Require(http.HandlerFunc(s.listInhibitions), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/inhibitions/{id}", s.authn(auth.Require(http.HandlerFunc(s.putInhibition), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/inhibitions/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteInhibition), auth.PermWritePolicies)))
	mux.Handle("GET /v1/contacts", s.authn(auth.Require(http.HandlerFunc(s.listContacts), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/contacts/{id}", s.authn(auth.Require(http.HandlerFunc(s.putContact), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/contacts/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteContact), auth.PermWritePolicies)))
	mux.Handle("GET /v1/teams", s.authn(auth.Require(http.HandlerFunc(s.listTeams), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/teams/{id}", s.authn(auth.Require(http.HandlerFunc(s.putTeam), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/teams/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteTeam), auth.PermWritePolicies)))
	mux.Handle("GET /v1/schedules", s.authn(auth.Require(http.HandlerFunc(s.listSchedules), auth.PermReadPolicies)))
	mux.Handle("PUT /v1/schedules/{id}", s.authn(auth.Require(http.HandlerFunc(s.putSchedule), auth.PermWritePolicies)))
	mux.Handle("DELETE /v1/schedules/{id}", s.authn(auth.Require(http.HandlerFunc(s.deleteSchedule), auth.PermWritePolicies)))
	mux.Handle("GET /v1/schedules/{id}/oncall", s.authn(auth.Require(http.HandlerFunc(s.whoIsOnCall), auth.PermReadPolicies)))
	mux.Handle("GET /v1/schedules/{id}/shifts", s.authn(auth.Require(http.HandlerFunc(s.scheduleShifts), auth.PermReadPolicies)))
	mux.Handle("GET /v1/schedules/{id}/overrides", s.authn(auth.Require(http.HandlerFunc(s.listOverrides), auth.PermReadPolicies)))
	mux.Handle("POST /v1/schedules/{id}/overrides", s.authn(auth.Require(http.HandlerFunc(s.addOverride), auth.PermAckEvents)))
	mux.Handle("DELETE /v1/schedules/{id}/overrides/{oid}", s.authn(auth.Require(http.HandlerFunc(s.deleteOverride), auth.PermAckEvents)))
	mux.Handle("GET /v1/schedules/{id}/calendar", s.authn(auth.Require(http.HandlerFunc(s.calendarLink), auth.PermReadPolicies)))
	mux.Handle("GET /v1/calendar/{token}", rateLimited(http.HandlerFunc(s.calendarFeed), s.replyLimiter, clientIP))
	mux.Handle("GET /v1/reviews", s.authn(auth.Require(http.HandlerFunc(s.listReviews), auth.PermReadEvents)))
	mux.Handle("POST /v1/events/{id}/review", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.reviewEvent)), auth.PermAckEvents)))
	mux.Handle("GET /v1/webhooks", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.listWebhooks)), auth.PermManageWebhooks)))
	mux.Handle("POST /v1/webhooks", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.createWebhook)), auth.PermManageWebhooks)))
	mux.Handle("PUT /v1/webhooks/{id}", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.updateWebhook)), auth.PermManageWebhooks)))
	mux.Handle("DELETE /v1/webhooks/{id}", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.deleteWebhook)), auth.PermManageWebhooks)))
	mux.Handle("POST /v1/webhooks/{id}/rotate-secret", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.rotateWebhookSecret)), auth.PermManageWebhooks)))
	mux.Handle("POST /v1/webhooks/{id}/test", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.testWebhook)), auth.PermManageWebhooks)))
	mux.Handle("GET /v1/webhooks/{id}/deliveries", s.authn(auth.Require(interactiveOnly(http.HandlerFunc(s.webhookDeliveries)), auth.PermManageWebhooks)))
	mux.Handle("GET /v1/admin-audit", s.authn(auth.Require(http.HandlerFunc(s.adminAudit), auth.PermManageTenants)))
	if s.Static != nil {
		mux.Handle("/", s.Static)
	}
	return s.cors(s.recoverer(mux))
}
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Zyvor-Tenant")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if x := recover(); x != nil {
				s.Logger.Error("panic", "error", fmt.Sprint(x))
				jsonOut(w, 500, map[string]any{"error": "internal server error"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// clientIP takes the first hop of X-Forwarded-For when present (Revati is
// typically deployed behind a trusted reverse proxy/ingress terminating
// TLS), falling back to the raw connection address. An untrusted client can
// spoof X-Forwarded-For when there is no proxy in front of Revati — this is
// abuse-prevention rate limiting, not an identity/authorization boundary.
func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		if i := strings.Index(fwd, ","); i >= 0 {
			return strings.TrimSpace(fwd[:i])
		}
		return strings.TrimSpace(fwd)
	}
	if i := strings.LastIndex(r.RemoteAddr, ":"); i >= 0 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}

// rateLimited responds 429 once key exceeds limiter's budget. Abuse
// prevention, not a precise rate contract — see internal/ratelimit.
func rateLimited(next http.Handler, limiter *ratelimit.Limiter, key func(*http.Request) string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.Allow(key(r)) {
			jsonOut(w, 429, map[string]any{"error": "rate limit exceeded, try again shortly"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// tenantUsable reports whether tid names a registered, non-purged tenant.
// A blank tid (superadmin sessions carry no tenant claim) is always usable.
func (s *Server) tenantUsable(ctx context.Context, tid string) bool {
	if tid == "" {
		return true
	}
	t, err := s.Service.Store.GetTenant(ctx, tid)
	return err == nil && t.Status != "purged"
}

// tokenRevoked reports whether c's JTI is blocklisted. A blank JTI (the
// demo-token bypass's synthetic Claims, never issued via Auth.Issue) is
// never revocable — there's no token to look up.
func (s *Server) tokenRevoked(ctx context.Context, c auth.Claims) bool {
	if c.JTI == "" {
		return false
	}
	revoked, err := s.Service.Store.IsTokenRevoked(ctx, c.JTI)
	if err != nil {
		s.Logger.Error("token revocation check failed", "error", err)
		return false
	}
	return revoked
}

func (s *Server) authn(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if strings.HasPrefix(h, "Bearer ") && auth.IsAPIKey(strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))) {
			if c, ok := s.apiKeyClaims(r.Context(), strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))); ok {
				next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), c)))
				return
			}
			jsonOut(w, 401, map[string]any{"error": "unauthorized"})
			return
		}
		if strings.HasPrefix(h, "Bearer ") {
			c, err := s.Auth.Verify(strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")))
			if err == nil {
				if !s.tenantUsable(r.Context(), c.Tenant) || s.tokenRevoked(r.Context(), c) {
					jsonOut(w, 401, map[string]any{"error": "unauthorized"})
					return
				}
				next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), c)))
				return
			}
		}
		if s.Cfg.Demo && r.URL.Query().Get("token") == "demo-token" {
			if !s.tenantUsable(r.Context(), s.Cfg.Tenant) {
				jsonOut(w, 401, map[string]any{"error": "unauthorized"})
				return
			}
			c := auth.Claims{Sub: s.Cfg.DemoUser, Tenant: s.Cfg.Tenant, Role: auth.RoleAdmin, Exp: time.Now().Add(time.Hour).Unix()}
			next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), c)))
			return
		}
		jsonOut(w, 401, map[string]any{"error": "unauthorized"})
	})
}
func claims(r *http.Request) auth.Claims {
	if c, ok := auth.ClaimsFromContext(r.Context()); ok {
		return c
	}
	return auth.Claims{}
}
func tenant(r *http.Request) string {
	c := claims(r)
	if c.Tenant != "" {
		return c.Tenant
	}
	return r.Header.Get("X-Zyvor-Tenant")
}
func actor(r *http.Request) string {
	c := claims(r)
	if c.Sub != "" {
		return c.Sub
	}
	return "operator"
}

// logAdminAudit is best-effort: a write failure is logged but never fails
// the request that triggered it (matching the independently-reported-steps
// style already used for category apply/purge).
func (s *Server) logAdminAudit(r *http.Request, action, tenant, target string, details map[string]any) {
	if err := s.Service.Store.AppendAdminAudit(r.Context(), domain.AdminAuditEntry{
		TenantID: tenant, Actor: actor(r), Action: action, Target: target, At: time.Now().UTC(), Details: details,
	}); err != nil {
		s.Logger.Error("admin audit write failed", "action", action, "tenant", tenant, "target", target, "error", err)
	}
}

// acceptError answers a failed AcceptEvent. A payload that violates the matched
// policy's schema gets payloadStatus and the list of violations; any other
// error gets otherStatus.
func acceptError(w http.ResponseWriter, err error, payloadStatus, otherStatus int) {
	var bad *service.InvalidPayloadError
	if errors.As(err, &bad) {
		jsonOut(w, payloadStatus, map[string]any{"error": err.Error(), "policy_id": bad.PolicyID, "violations": bad.Violations})
		return
	}
	jsonOut(w, otherStatus, map[string]any{"error": err.Error()})
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	d := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	d.UseNumber()
	return d.Decode(v)
}
func intQ(r *http.Request, k string, d int) int {
	v, _ := strconv.Atoi(r.URL.Query().Get(k))
	if v <= 0 {
		return d
	}
	return v
}

func (s *Server) liveness(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, map[string]any{"status": "ok", "product": "zyvor-revati", "time": time.Now().UTC()})
}

func (s *Server) readiness(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.Store.Health(r.Context()); err != nil {
		jsonOut(w, 503, map[string]any{"status": "unready", "error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"status": "ready", "product": "zyvor-revati", "time": time.Now().UTC(), "demo": s.Cfg.Demo})
}

func (s *Server) metrics() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		d, err := s.Service.Store.Dashboard(r.Context(), s.Cfg.Tenant)
		if err == nil {
			metrics.EventsAcceptedGauge.Set(float64(d.AcceptedEvents))
			metrics.EventsActiveGauge.Set(float64(d.ActiveEvents))
			metrics.AwaitingAckGauge.Set(float64(d.AwaitingAck))
			metrics.EscalatedGauge.Set(float64(d.Escalated))
			metrics.VerifiedGauge.Set(float64(d.VerifiedActions))
			metrics.DuplicatesGauge.Set(float64(d.DuplicateSuppressed))
			metrics.DLQGauge.Set(float64(d.DLQ))
			metrics.NotifySuccessPercent.Set(d.NotificationSuccess)
			metrics.AckRatePercent.Set(d.AckRate)
		}
		if n, err := s.Service.Store.CountPendingOutbox(r.Context(), s.Cfg.Tenant); err == nil {
			metrics.OutboxPendingGauge.Set(float64(n))
		}
		if byKind, err := s.Service.Store.CountPendingJobs(r.Context(), s.Cfg.Tenant); err == nil {
			for _, kind := range []string{"publish_event", "notify_initial", "ack_timeout", "execute_action", "auto_verify", "poll_forge_decision"} {
				metrics.JobsPendingByKind.WithLabelValues(kind).Set(0)
			}
			for kind, n := range byKind {
				metrics.JobsPendingByKind.WithLabelValues(kind).Set(float64(n))
			}
		}
		metrics.Handler().ServeHTTP(w, r)
	})
}

func (s *Server) listDLQ(w http.ResponseWriter, r *http.Request) {
	items, err := s.Service.ListDLQ(r.Context(), tenant(r), intQ(r, "limit", 50))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": items})
}
func (s *Server) replayDLQ(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.Service.ReplayDLQ(r.Context(), tenant(r), id); err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrConflict) {
			jsonOut(w, 404, map[string]any{"error": err.Error()})
			return
		}
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"ok": true, "id": id, "action": "replay"})
}
func (s *Server) resolveDLQ(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.Service.ResolveDLQ(r.Context(), tenant(r), id); err != nil {
		if errors.Is(err, store.ErrNotFound) || errors.Is(err, store.ErrConflict) {
			jsonOut(w, 404, map[string]any{"error": err.Error()})
			return
		}
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"ok": true, "id": id, "action": "resolve"})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Tenant   string `json:"tenant"`
	}
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid json"})
		return
	}
	// Superadmin: a platform-level account, checked first and not scoped to
	// any one tenant. Only usable when REVATI_SUPERADMIN_USER is configured.
	if s.Cfg.SuperAdminUser != "" && in.Username == s.Cfg.SuperAdminUser && in.Password == s.Cfg.SuperAdminPassword {
		tok, _ := s.Auth.Issue(in.Username, "", auth.RoleSuperAdmin, 12*time.Hour)
		jsonOut(w, 200, map[string]any{"token": tok, "user": map[string]any{"name": "Super Admin", "username": in.Username, "role": auth.RoleSuperAdmin, "tenant": ""}})
		return
	}
	tid := in.Tenant
	if tid == "" {
		tid = s.Cfg.Tenant
	}
	// A blank tid here means "no tenant" (not the superadmin bypass above,
	// already handled) — reject rather than let tenantUsable's blank-is-
	// always-usable shortcut (meant for superadmin claims) leak a token
	// carrying an empty tenant claim, indistinguishable from a superadmin
	// session.
	if tid == "" || !s.tenantUsable(r.Context(), tid) {
		jsonOut(w, 401, map[string]any{"error": "invalid credentials"})
		return
	}
	demoUser, demoPassword := s.Cfg.DemoUser, s.Cfg.DemoPassword
	demoEnabled := s.Cfg.Demo
	if s.Settings != nil {
		if eff, err := s.Settings.EffectiveSettings(r.Context(), tid); err == nil {
			demoEnabled, demoUser, demoPassword = eff.Demo, eff.DemoUser, eff.DemoPassword
		}
	}
	if !demoEnabled || in.Username != demoUser || in.Password != demoPassword {
		jsonOut(w, 401, map[string]any{"error": "invalid credentials"})
		return
	}
	tok, _ := s.Auth.Issue(in.Username, tid, auth.DemoRole(in.Username), 12*time.Hour)
	jsonOut(w, 200, map[string]any{"token": tok, "user": map[string]any{"name": "Demo Operator", "username": in.Username, "role": auth.RoleAdmin, "tenant": tid}})
}

// logout revokes the caller's own current token (by its jti claim) so it's
// rejected immediately, rather than staying valid until its 12h TTL
// expires. Requires s.authn (a valid token to revoke), no further
// permission — any authenticated session can log itself out.
func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	c := claims(r)
	if c.JTI == "" {
		// Demo-token bypass session: nothing to revoke.
		jsonOut(w, 200, map[string]any{"ok": true})
		return
	}
	if err := s.Service.Store.RevokeToken(r.Context(), c.JTI, time.Unix(c.Exp, 0)); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"ok": true})
}

func (s *Server) oidcConfig(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, 200, s.OIDC.Config())
}

func (s *Server) oidcExchange(w http.ResponseWriter, r *http.Request) {
	if !s.OIDC.Enabled() {
		jsonOut(w, 501, map[string]any{"error": "oidc not configured"})
		return
	}
	var in struct {
		IDToken string `json:"id_token"`
	}
	if err := decode(r, &in); err != nil || in.IDToken == "" {
		jsonOut(w, 400, map[string]any{"error": "id_token required"})
		return
	}
	s.issueFromIDToken(w, r, in.IDToken)
}

func (s *Server) oidcCallback(w http.ResponseWriter, r *http.Request) {
	if !s.OIDC.Enabled() {
		jsonOut(w, 501, map[string]any{"error": "oidc not configured"})
		return
	}
	var in struct {
		Code         string `json:"code"`
		CodeVerifier string `json:"code_verifier"`
		RedirectURI  string `json:"redirect_uri"`
	}
	if err := decode(r, &in); err != nil || in.Code == "" {
		jsonOut(w, 400, map[string]any{"error": "code required"})
		return
	}
	idToken, err := s.OIDC.ExchangeCode(r.Context(), in.Code, in.CodeVerifier, in.RedirectURI)
	if err != nil {
		jsonOut(w, 401, map[string]any{"error": err.Error()})
		return
	}
	s.issueFromIDToken(w, r, idToken)
}

// issueFromIDToken always issues for s.Cfg.Tenant: OIDC is process-wide by
// design (redirect URIs are pre-registered per client, so a tenant can't be
// inferred pre-login) — multi-tenant OIDC routing is out of scope here.
func (s *Server) issueFromIDToken(w http.ResponseWriter, r *http.Request, idToken string) {
	sub, email, groups, err := s.OIDC.VerifyIDToken(r.Context(), idToken)
	if err != nil {
		jsonOut(w, 401, map[string]any{"error": err.Error()})
		return
	}
	role := auth.RoleFromGroups(groups, auth.ParseCSVGroups(s.Cfg.OIDCAdminGroups), auth.ParseCSVGroups(s.Cfg.OIDCOperatorGroups))
	name := email
	if name == "" {
		name = sub
	}
	tok, err := s.Auth.Issue(name, s.Cfg.Tenant, role, 12*time.Hour)
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"token": tok, "user": map[string]any{"name": name, "username": sub, "role": role, "tenant": s.Cfg.Tenant}})
}
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	d, err := s.Service.Store.Dashboard(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	d.Providers = append(d.Providers, s.Service.Notify.Health(r.Context())...)
	d.Providers = append(d.Providers, s.Service.Bus.Health(r.Context()))
	jsonOut(w, 200, d)
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	xs, err := s.Service.Store.ListEvents(r.Context(), tenant(r), intQ(r, "limit", 100))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": xs})
}
func (s *Server) createEvent(w http.ResponseWriter, r *http.Request) {
	var e domain.Event
	if err := decode(r, &e); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	e.TenantID = tenant(r)
	sanitizeIncoming(&e)
	markOrigin(r, &e)
	stampTrace(w, r, &e)
	out, created, err := s.Service.AcceptEvent(r.Context(), e)
	if err != nil {
		acceptError(w, err, 422, 422)
		return
	}
	status := 202
	if !created {
		status = 200
	}
	jsonOut(w, status, map[string]any{"event": out, "created": created, "duplicate": !created})
}

// previewAction answers "what would approving this do?" without doing it: the action, what
// the gateway says it would touch, whether it can be undone, how it will be verified and who
// must approve. It changes nothing.
func (s *Server) previewAction(w http.ResponseWriter, r *http.Request) {
	pv, err := s.Service.PreviewAction(r.Context(), tenant(r), r.PathValue("id"), actor(r))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			jsonOut(w, 404, map[string]any{"error": "event not found"})
			return
		}
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, pv)
}
func (s *Server) eventDetail(w http.ResponseWriter, r *http.Request) {
	e, err := s.Service.Store.GetEvent(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		status := 500
		if errors.Is(err, store.ErrNotFound) {
			status = 404
		}
		jsonOut(w, status, map[string]any{"error": err.Error()})
		return
	}
	tl, _ := s.Service.Store.Timeline(r.Context(), tenant(r), e.ID)
	nt, _ := s.Service.Store.ListNotifications(r.Context(), tenant(r), e.ID)
	vs, _ := s.Service.Store.ListVerifications(r.Context(), tenant(r), e.ID)
	as, _ := s.Service.Store.ListActions(r.Context(), tenant(r), 100)
	ea := []domain.ActionIntent{}
	for _, a := range as {
		if a.EventID == e.ID {
			ea = append(ea, a)
		}
	}
	ap, _ := s.Service.Store.ListApprovals(r.Context(), tenant(r), e.ID)
	jsonOut(w, 200, map[string]any{"event": e, "timeline": tl, "notifications": nt, "actions": ea, "verifications": vs, "approvals": ap})
}
func (s *Server) timeline(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.Timeline(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) ack(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Decision string `json:"decision"`
		Note     string `json:"note"`
	}
	_ = decode(r, &in)
	a, created, err := s.Service.Ack(r.Context(), tenant(r), r.PathValue("id"), actor(r), in.Decision, in.Note)
	if err != nil {
		jsonOut(w, 422, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"ack": a, "created": created})
}
func (s *Server) actions(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListActions(r.Context(), tenant(r), intQ(r, "limit", 100))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) createAction(w http.ResponseWriter, r *http.Request) {
	e, err := s.Service.Store.GetEvent(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		jsonOut(w, 404, map[string]any{"error": err.Error()})
		return
	}
	var gate *service.ApprovalsIncompleteError
	if err := s.Service.CheckManualAction(r.Context(), e); errors.As(err, &gate) {
		jsonOut(w, 409, map[string]any{"error": gate.Error(), "approvals": gate.Have, "needed": gate.Need})
		return
	} else if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	var a domain.ActionIntent
	if r.ContentLength > 0 {
		_ = decode(r, &a)
	}
	if a.Target == "" || a.Command == "" {
		out, created, err := s.Service.CreateActionFromEvent(r.Context(), e)
		if err != nil {
			jsonOut(w, 422, map[string]any{"error": err.Error()})
			return
		}
		jsonOut(w, 202, map[string]any{"action": out, "created": created})
		return
	}
	a.TenantID = tenant(r)
	a.EventID = e.ID
	out, created, err := s.Service.CreateAction(r.Context(), a)
	if err != nil {
		jsonOut(w, 422, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 202, map[string]any{"action": out, "created": created})
}
func (s *Server) verifyAction(w http.ResponseWriter, r *http.Request) {
	a, err := s.Service.Store.GetAction(r.Context(), tenant(r), r.PathValue("id"))
	if err != nil {
		jsonOut(w, 404, map[string]any{"error": err.Error()})
		return
	}
	var in struct {
		State    string         `json:"state"`
		Evidence map[string]any `json:"evidence"`
	}
	_ = decode(r, &in)
	v := domain.Verification{TenantID: tenant(r), EventID: a.EventID, ActionID: a.ID, Verifier: actor(r), State: in.State, Evidence: in.Evidence}
	out, err := s.Service.Verify(r.Context(), v)
	if err != nil {
		jsonOut(w, 422, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, out)
}
func (s *Server) policies(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListPolicies(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) putPolicy(w http.ResponseWriter, r *http.Request) {
	var p domain.Policy
	if err := decode(r, &p); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	if len(p.PayloadSchema) > 0 {
		if _, err := jsonschema.Compile(p.PayloadSchema); err != nil {
			jsonOut(w, 400, map[string]any{"error": "invalid payload_schema: " + err.Error()})
			return
		}
	}
	if p.Compensation != nil {
		p.Compensation.Command = strings.TrimSpace(p.Compensation.Command)
		p.Compensation.Target = strings.TrimSpace(p.Compensation.Target)
		if p.Compensation.Command == "" || len(p.Compensation.Command) > 200 || len(p.Compensation.Target) > 200 {
			jsonOut(w, 400, map[string]any{"error": "invalid compensation: command is required (max 200 characters); target is optional (max 200)"})
			return
		}
	}
	if err := domain.ValidateEventTypes(p.EventTypes); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid event_types: " + err.Error()})
		return
	}
	mode, aerr := service.ValidateApproval(p)
	if aerr != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid approval: " + aerr.Error()})
		return
	}
	if strings.TrimSpace(p.Approval) != "" {
		p.Approval = mode
		p.RequireApproval = mode == service.ApprovalSingle || mode == service.ApprovalDual // keep the legacy flag in step
	}
	if d := p.VerifyDeadlineSeconds; d != 0 && (d < service.MinVerifyDeadline || d > service.MaxVerifyDeadline) {
		jsonOut(w, 400, map[string]any{"error": fmt.Sprintf("verify_deadline_seconds must be 0 (none) or between %d and %d", service.MinVerifyDeadline, service.MaxVerifyDeadline)})
		return
	}
	if len(p.GroupBy) > 5 {
		jsonOut(w, 400, map[string]any{"error": "group_by can list at most 5 keys"})
		return
	}
	for _, k := range p.GroupBy {
		if !suppress.ValidKey(k) {
			jsonOut(w, 400, map[string]any{"error": fmt.Sprintf("group_by key %q must be type, severity, source, tag.<name> or data.<name>", k)})
			return
		}
	}
	if gw := p.GroupWindowSeconds; gw != 0 && (gw < 10 || gw > 86400) {
		jsonOut(w, 400, map[string]any{"error": "group_window_seconds must be 0 (default 300) or between 10 and 86400"})
		return
	}
	if err := s.Service.ValidateTargets(r.Context(), tenant(r), p.InitialTargets); err != nil {
		onCallErr(w, err)
		return
	}
	for _, step := range p.Escalations {
		if err := s.Service.ValidateTargets(r.Context(), tenant(r), step.Targets); err != nil {
			onCallErr(w, err)
			return
		}
	}
	p.ID = r.PathValue("id")
	p.TenantID = tenant(r)
	p.UpdatedAt = time.Now().UTC()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = p.UpdatedAt
	}
	if err := s.Service.Store.PutPolicy(r.Context(), p); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, p)
}
func (s *Server) deletePolicy(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.Store.DeletePolicy(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"deleted": true})
}
func (s *Server) categories(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListCategories(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) putCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if existing, err := s.Service.Store.GetCategory(r.Context(), tenant(r), id); err == nil && existing.Builtin {
		jsonOut(w, 403, map[string]any{"error": "builtin categories cannot be edited — apply it, then edit the resulting policy"})
		return
	}
	var c domain.Category
	if err := decode(r, &c); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	c.ID = id
	c.TenantID = tenant(r)
	c.Builtin = false
	c.UpdatedAt = time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = c.UpdatedAt
	}
	if err := s.Service.Store.PutCategory(r.Context(), c); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, c)
}
func (s *Server) deleteCategory(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if existing, err := s.Service.Store.GetCategory(r.Context(), tenant(r), id); err == nil && existing.Builtin {
		jsonOut(w, 403, map[string]any{"error": "builtin categories cannot be deleted"})
		return
	}
	if err := s.Service.Store.DeleteCategory(r.Context(), tenant(r), id); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"deleted": true})
}
func (s *Server) providers(w http.ResponseWriter, r *http.Request) {
	x := s.Service.Notify.Health(r.Context())
	x = append(x, s.Service.Bus.Health(r.Context()))
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	if s.Settings == nil {
		jsonOut(w, 503, map[string]any{"error": "settings unavailable"})
		return
	}
	out, err := s.Settings.Get(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, out)
}
func (s *Server) getSettingsEnv(w http.ResponseWriter, r *http.Request) {
	if s.Settings == nil {
		jsonOut(w, 503, map[string]any{"error": "settings unavailable"})
		return
	}
	include := r.URL.Query().Get("secrets") == "1"
	body, err := s.Settings.EnvFile(r.Context(), tenant(r), include)
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(200)
	_, _ = w.Write([]byte(body))
}
func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	if s.Settings == nil {
		jsonOut(w, 503, map[string]any{"error": "settings unavailable"})
		return
	}
	var in domain.TenantSettings
	if err := decode(r, &in); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	t := tenant(r)
	out, err := s.Settings.Put(r.Context(), t, in, actor(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	s.logAdminAudit(r, "settings.put", t, "", map[string]any{"restart_required": out.RestartRequired})
	jsonOut(w, 200, out)
}
func (s *Server) scenarios(w http.ResponseWriter, r *http.Request) {
	x, err := s.Service.Store.ListScenarios(r.Context(), tenant(r))
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"items": x})
}
func (s *Server) putScenario(w http.ResponseWriter, r *http.Request) {
	var sc domain.Scenario
	if err := decode(r, &sc); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	sc.ID = r.PathValue("id")
	sc.TenantID = tenant(r)
	sc.UpdatedAt = time.Now().UTC()
	if sc.CreatedAt.IsZero() {
		sc.CreatedAt = sc.UpdatedAt
	}
	if err := s.Service.Store.PutScenario(r.Context(), sc); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, sc)
}
func (s *Server) deleteScenario(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.Store.DeleteScenario(r.Context(), tenant(r), r.PathValue("id")); err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	jsonOut(w, 200, map[string]any{"deleted": true})
}
func (s *Server) simulate(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("scenario")
	sc, err := s.Service.Store.GetScenario(r.Context(), tenant(r), name)
	if err != nil || !sc.Enabled {
		jsonOut(w, 404, map[string]any{"error": "unknown scenario", "scenario": name})
		return
	}
	data := make(map[string]any, len(sc.SampleData))
	for k, v := range sc.SampleData {
		data[k] = v
	}
	ts := time.Now().UTC().Format("20060102T150405.000000000")
	e := domain.Event{
		TenantID: tenant(r), Type: sc.Type, Severity: sc.Severity, Source: sc.Source,
		IdempotencyKey: "sim/" + sc.ID + "/" + ts, Data: data,
	}
	out, created, err := s.Service.AcceptEvent(r.Context(), e)
	if err != nil {
		acceptError(w, err, 422, 422)
		return
	}
	jsonOut(w, 202, map[string]any{"event": out, "created": created, "scenario": name})
}

// Google Pub/Sub push envelope. Protect this endpoint with OIDC/IAM in production; bearer auth is retained for local parity.
func (s *Server) pubsubPush(w http.ResponseWriter, r *http.Request) {
	var env struct {
		Message struct {
			Data       string            `json:"data"`
			Attributes map[string]string `json:"attributes"`
			MessageID  string            `json:"messageId"`
		} `json:"message"`
		Subscription string `json:"subscription"`
	}
	if err := decode(r, &env); err != nil {
		jsonOut(w, 400, map[string]any{"error": err.Error()})
		return
	}
	raw, err := base64.StdEncoding.DecodeString(env.Message.Data)
	if err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid base64"})
		return
	}
	var e domain.Event
	if err := json.Unmarshal(raw, &e); err != nil {
		jsonOut(w, 400, map[string]any{"error": "invalid event"})
		return
	}
	if e.TenantID == "" {
		e.TenantID = tenant(r)
	}
	sanitizeIncoming(&e)
	msgKey := env.Message.MessageID
	if msgKey == "" {
		msgKey = e.IdempotencyKey
	}
	if msgKey == "" {
		msgKey = domain.NewID("push")
	}
	// Accept before claiming inbox so a failed accept does not poison retries.
	out, _, err := s.Service.AcceptEvent(r.Context(), e)
	if err != nil {
		// A payload the policy's schema rejects is a client error (400); anything else is ours (500).
		acceptError(w, err, 400, 500)
		return
	}
	eventID := out.ID
	if eventID == "" {
		eventID = e.ID
	}
	_, _ = s.Service.Store.ClaimInbox(r.Context(), e.TenantID, "pubsub-push", msgKey, eventID, time.Now().UTC())
	w.WriteHeader(204)
}

func (s *Server) stream(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		jsonOut(w, 500, map[string]any{"error": "stream unsupported"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	_, ch, cancel := s.Service.Broadcaster.Subscribe()
	defer cancel()
	fmt.Fprintf(w, "event: ready\ndata: {\"ok\":true}\n\n")
	fl.Flush()
	keep := time.NewTicker(20 * time.Second)
	defer keep.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case v, ok := <-ch:
			if !ok {
				return
			}
			b, _ := json.Marshal(v)
			fmt.Fprintf(w, "event: revati\ndata: %s\n\n", b)
			fl.Flush()
		case <-keep.C:
			fmt.Fprint(w, ": keepalive\n\n")
			fl.Flush()
		}
	}
}
