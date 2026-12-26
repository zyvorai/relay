// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

type Receipt struct {
	Provider   string `json:"provider"`
	ProviderID string `json:"provider_id"`
	State      string `json:"state"`
}
type Provider interface {
	Channel() string
	Name() string
	Send(context.Context, domain.NotificationAttempt) (Receipt, error)
	Health(context.Context) domain.ProviderHealth
}

// Sender is the service-facing notify API (Router or Guarded).
type Sender interface {
	Send(context.Context, domain.NotificationAttempt) (Receipt, error)
	Health(context.Context) []domain.ProviderHealth
}

type Router struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

func NewRouter(ps ...Provider) *Router {
	r := &Router{providers: map[string]Provider{}}
	for _, p := range ps {
		r.providers[p.Channel()] = p
	}
	return r
}
func (r *Router) Add(p Provider) { r.mu.Lock(); defer r.mu.Unlock(); r.providers[p.Channel()] = p }
func (r *Router) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	r.mu.RLock()
	p := r.providers[n.Channel]
	r.mu.RUnlock()
	if p == nil {
		return Receipt{}, fmt.Errorf("no provider for %s", n.Channel)
	}
	return p.Send(ctx, n)
}
func (r *Router) Health(ctx context.Context) []domain.ProviderHealth {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []domain.ProviderHealth{}
	for _, p := range r.providers {
		out = append(out, p.Health(ctx))
	}
	return out
}

type MockProvider struct {
	channel   string
	FailEvery int
	mu        sync.Mutex
	sent      int
}

func NewMock(channel string) *MockProvider { return &MockProvider{channel: channel} }
func (p *MockProvider) Channel() string    { return p.channel }
func (p *MockProvider) Name() string       { return "mock-" + p.channel }
func (p *MockProvider) Send(_ context.Context, n domain.NotificationAttempt) (Receipt, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.sent++
	if n.Variables["force_fail"] == "true" || (p.FailEvery > 0 && p.sent%p.FailEvery == 0) {
		return Receipt{Provider: p.Name(), State: "failed"}, errors.New("simulated provider failure")
	}
	return Receipt{Provider: p.Name(), ProviderID: domain.NewID("msg"), State: "accepted_by_provider"}, nil
}
func (p *MockProvider) Health(_ context.Context) domain.ProviderHealth {
	return domain.ProviderHealth{ID: p.Name(), Type: p.channel, State: "healthy", SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

type TokenSource struct {
	Client      *http.Client
	MetadataURL string
}

func (t TokenSource) Token(ctx context.Context) (string, error) {
	if v := os.Getenv("GOOGLE_OAUTH_ACCESS_TOKEN"); v != "" {
		return v, nil
	}
	u := t.MetadataURL
	if u == "" {
		u = "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token"
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("Metadata-Flavor", "Google")
	c := t.Client
	if c == nil {
		c = &http.Client{Timeout: 3 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("google token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("google token: %s %s", resp.Status, string(b))
	}
	var x struct {
		AccessToken string `json:"access_token"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&x); err != nil {
		return "", err
	}
	if x.AccessToken == "" {
		return "", errors.New("google token missing access_token")
	}
	return x.AccessToken, nil
}

type FCMProvider struct {
	ProjectID string
	Tokens    TokenSource
	Client    *http.Client
}

func (p *FCMProvider) Channel() string { return "fcm" }
func (p *FCMProvider) Name() string    { return "firebase-fcm" }
func (p *FCMProvider) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	if p.ProjectID == "" {
		return Receipt{Provider: p.Name(), State: "failed"}, errors.New("FIREBASE_PROJECT_ID not configured")
	}
	tok, err := p.Tokens.Token(ctx)
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	title := n.Variables["title"]
	if title == "" {
		title = "Zyvor Revati"
	}
	body := n.Variables["body"]
	if body == "" {
		body = n.Template
	}
	data := map[string]string{"event_id": n.EventID, "notification_id": n.ID, "idempotency_key": n.IdempotencyKey, "template": n.Template}
	for k, v := range n.Variables {
		data[k] = v
	}
	payload := map[string]any{"message": map[string]any{"token": n.Recipient, "notification": map[string]string{"title": title, "body": body}, "data": data, "android": map[string]any{"priority": "high"}}}
	b, _ := json.Marshal(payload)
	// FCM_BASE_URL overrides Google for lab/test (e.g. http://127.0.0.1:18084).
	base := strings.TrimRight(os.Getenv("FCM_BASE_URL"), "/")
	if base == "" {
		base = "https://fcm.googleapis.com"
	}
	u := fmt.Sprintf("%s/v1/projects/%s/messages:send", base, p.ProjectID)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode/100 != 2 {
		return Receipt{Provider: p.Name(), State: "failed"}, fmt.Errorf("fcm %s: %s", resp.Status, string(raw))
	}
	var out struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(raw, &out)
	return Receipt{Provider: p.Name(), ProviderID: out.Name, State: "accepted_by_provider"}, nil
}
func (p *FCMProvider) Health(_ context.Context) domain.ProviderHealth {
	state := "healthy"
	if p.ProjectID == "" {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: p.Name(), Type: "fcm", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

type WebhookProvider struct {
	channel, name string
	mu            sync.RWMutex
	urls          map[string]string // tenant -> webhook url
	Client        *http.Client
}

// NewWebhook builds a provider for the given channel; defaultTenant/
// defaultURL seed the process's own tenant so a freshly booted
// single-tenant deployment works before any Settings save.
func NewWebhook(channel, name, defaultTenant, defaultURL string) *WebhookProvider {
	p := &WebhookProvider{channel: channel, name: name, urls: map[string]string{}}
	if defaultTenant != "" {
		p.urls[defaultTenant] = defaultURL
	}
	return p
}
func (p *WebhookProvider) Channel() string { return p.channel }
func (p *WebhookProvider) Name() string    { return p.name }

// SetURLForTenant replaces tenant's webhook URL (admin settings UX).
func (p *WebhookProvider) SetURLForTenant(tenant, url string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.urls[tenant] = url
}
func (p *WebhookProvider) urlFor(tenant string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.urls[tenant]
}
func (p *WebhookProvider) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	url := p.urlFor(n.TenantID)
	if url == "" {
		return Receipt{Provider: p.name, State: "failed"}, errors.New("webhook not configured")
	}
	b, _ := json.Marshal(n)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", n.IdempotencyKey)
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{Provider: p.name, State: "failed"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return Receipt{Provider: p.name, State: "failed"}, fmt.Errorf("%s: %s", p.name, resp.Status)
	}
	return Receipt{Provider: p.name, ProviderID: resp.Header.Get("X-Message-ID"), State: "accepted_by_provider"}, nil
}
func (p *WebhookProvider) Health(_ context.Context) domain.ProviderHealth {
	p.mu.RLock()
	configured := len(p.urls) > 0
	p.mu.RUnlock()
	state := "healthy"
	if !configured {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: p.name, Type: p.channel, State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

// SMTPConfig is one tenant's SMTP settings.
type SMTPConfig struct{ Addr, From, User, Password string }

type SMTPProvider struct {
	mu      sync.RWMutex
	configs map[string]SMTPConfig // tenant -> config
}

// NewSMTP seeds the process's own tenant (defaultTenant) so a freshly
// booted single-tenant deployment works before any Settings save.
func NewSMTP(defaultTenant string, cfg SMTPConfig) *SMTPProvider {
	p := &SMTPProvider{configs: map[string]SMTPConfig{}}
	if defaultTenant != "" {
		p.configs[defaultTenant] = cfg
	}
	return p
}
func (p *SMTPProvider) Channel() string { return "email" }
func (p *SMTPProvider) Name() string    { return "smtp" }

// SetConfigForTenant replaces tenant's SMTP config. An empty Password
// preserves whatever password that tenant already had (write-only field —
// the Settings UI clears it client-side after load/save).
func (p *SMTPProvider) SetConfigForTenant(tenant string, cfg SMTPConfig) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if cfg.Password == "" {
		cfg.Password = p.configs[tenant].Password
	}
	p.configs[tenant] = cfg
}
func (p *SMTPProvider) configFor(tenant string) SMTPConfig {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.configs[tenant]
}
func (p *SMTPProvider) Send(_ context.Context, n domain.NotificationAttempt) (Receipt, error) {
	cfg := p.configFor(n.TenantID)
	if cfg.Addr == "" || cfg.From == "" {
		return Receipt{Provider: "smtp", State: "failed"}, errors.New("smtp not configured")
	}
	host := strings.Split(cfg.Addr, ":")[0]
	var auth smtp.Auth
	if cfg.User != "" {
		auth = smtp.PlainAuth("", cfg.User, cfg.Password, host)
	}
	sub := n.Variables["title"]
	if sub == "" {
		sub = "Zyvor Revati notification"
	}
	body := n.Variables["body"]
	if body == "" {
		body = n.Template
	}
	if u := n.Variables["ack_url"]; u != "" {
		body += "\r\n\r\nAcknowledge this page: " + u
	}
	msg := []byte("To: " + n.Recipient + "\r\nFrom: " + cfg.From + "\r\nSubject: " + sub + "\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" + body + "\r\n")
	if err := smtp.SendMail(cfg.Addr, auth, cfg.From, []string{n.Recipient}, msg); err != nil {
		return Receipt{Provider: "smtp", State: "failed"}, err
	}
	return Receipt{Provider: "smtp", ProviderID: domain.NewID("mail"), State: "accepted_by_provider"}, nil
}
func (p *SMTPProvider) Health(_ context.Context) domain.ProviderHealth {
	p.mu.RLock()
	configured := len(p.configs) > 0
	p.mu.RUnlock()
	state := "healthy"
	if !configured {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: "smtp", Type: "email", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

// SlackProvider posts incoming webhooks (or mock URLs) for Slack channel delivery.
type SlackProvider struct {
	mu     sync.RWMutex
	urls   map[string]string // tenant -> webhook url
	Client *http.Client
}

// NewSlack seeds the process's own tenant (defaultTenant) so a freshly
// booted single-tenant deployment works before any Settings save.
func NewSlack(defaultTenant, defaultURL string) *SlackProvider {
	p := &SlackProvider{urls: map[string]string{}}
	if defaultTenant != "" {
		p.urls[defaultTenant] = defaultURL
	}
	return p
}
func (p *SlackProvider) Channel() string { return "slack" }
func (p *SlackProvider) Name() string    { return "slack-webhook" }
func (p *SlackProvider) SetURLForTenant(tenant, url string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.urls[tenant] = url
}
func (p *SlackProvider) urlFor(tenant string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.urls[tenant]
}
func (p *SlackProvider) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	url := p.urlFor(n.TenantID)
	if url == "" {
		return Receipt{Provider: p.Name(), State: "failed"}, errors.New("slack webhook not configured")
	}
	text := n.Variables["body"]
	if text == "" {
		text = n.Template
	}
	blocks := []any{map[string]any{"type": "section", "text": map[string]string{"type": "mrkdwn", "text": text}}}
	if u := n.Variables["ack_url"]; u != "" {
		// A link button: it opens Revati's confirm page and acknowledges only after a tap there.
		// (An incoming webhook cannot receive button callbacks, and a link must not act on GET.)
		blocks = append(blocks, map[string]any{"type": "actions", "elements": []any{map[string]any{
			"type": "button", "text": map[string]string{"type": "plain_text", "text": "Acknowledge"}, "url": u, "style": "primary"}}})
	}
	payload := map[string]any{"text": text, "blocks": blocks}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return Receipt{Provider: p.Name(), State: "failed"}, fmt.Errorf("slack: %s", resp.Status)
	}
	return Receipt{Provider: p.Name(), ProviderID: domain.NewID("slack"), State: "accepted_by_provider"}, nil
}
func (p *SlackProvider) Health(_ context.Context) domain.ProviderHealth {
	p.mu.RLock()
	configured := len(p.urls) > 0
	p.mu.RUnlock()
	state := "healthy"
	if !configured {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: p.Name(), Type: "slack", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

// TeamsProvider posts Adaptive Card-style payloads to a Teams incoming webhook.
type TeamsProvider struct {
	mu     sync.RWMutex
	urls   map[string]string // tenant -> webhook url
	Client *http.Client
}

// NewTeams seeds the process's own tenant (defaultTenant) so a freshly
// booted single-tenant deployment works before any Settings save.
func NewTeams(defaultTenant, defaultURL string) *TeamsProvider {
	p := &TeamsProvider{urls: map[string]string{}}
	if defaultTenant != "" {
		p.urls[defaultTenant] = defaultURL
	}
	return p
}
func (p *TeamsProvider) Channel() string { return "teams" }
func (p *TeamsProvider) Name() string    { return "teams-webhook" }
func (p *TeamsProvider) SetURLForTenant(tenant, url string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.urls[tenant] = url
}
func (p *TeamsProvider) urlFor(tenant string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.urls[tenant]
}
func (p *TeamsProvider) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	url := p.urlFor(n.TenantID)
	if url == "" {
		return Receipt{Provider: p.Name(), State: "failed"}, errors.New("teams webhook not configured")
	}
	text := n.Variables["body"]
	if text == "" {
		text = n.Template
	}
	if u := n.Variables["ack_url"]; u != "" {
		text += "\n\n[Acknowledge](" + u + ")"
	}
	payload := map[string]any{"@type": "MessageCard", "@context": "http://schema.org/extensions", "summary": "Zyvor Revati", "themeColor": "0076D7", "title": n.Variables["title"], "text": text}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return Receipt{Provider: p.Name(), State: "failed"}, fmt.Errorf("teams: %s", resp.Status)
	}
	return Receipt{Provider: p.Name(), ProviderID: domain.NewID("teams"), State: "accepted_by_provider"}, nil
}
func (p *TeamsProvider) Health(_ context.Context) domain.ProviderHealth {
	p.mu.RLock()
	configured := len(p.urls) > 0
	p.mu.RUnlock()
	state := "healthy"
	if !configured {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: p.Name(), Type: "teams", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

// NtfyProvider posts to an ntfy.sh-compatible server (https://github.com/binwiederhier/ntfy).
// Channel name is "ntfy". Recipient is the topic (or full topic URL override via NTFY topic in recipient).
type NtfyProvider struct {
	mu       sync.RWMutex
	baseURLs map[string]string // tenant -> base url, e.g. https://ntfy.sh or http://ntfy:80
	Client   *http.Client
}

// NewNtfy seeds the process's own tenant (defaultTenant) so a freshly
// booted single-tenant deployment works before any Settings save.
func NewNtfy(defaultTenant, defaultBaseURL string) *NtfyProvider {
	p := &NtfyProvider{baseURLs: map[string]string{}}
	if defaultTenant != "" {
		p.baseURLs[defaultTenant] = defaultBaseURL
	}
	return p
}
func (p *NtfyProvider) Channel() string { return "ntfy" }
func (p *NtfyProvider) Name() string    { return "ntfy" }
func (p *NtfyProvider) SetBaseURLForTenant(tenant, u string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.baseURLs[tenant] = u
}
func (p *NtfyProvider) baseURLFor(tenant string) string {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.baseURLs[tenant]
}
func (p *NtfyProvider) Send(ctx context.Context, n domain.NotificationAttempt) (Receipt, error) {
	base := p.baseURLFor(n.TenantID)
	if base == "" {
		return Receipt{Provider: p.Name(), State: "failed"}, errors.New("NTFY_URL not configured")
	}
	topic := n.Recipient
	if topic == "" {
		topic = "zyvor-revati"
	}
	title := n.Variables["title"]
	if title == "" {
		title = "Zyvor Revati"
	}
	body := n.Variables["body"]
	if body == "" {
		body = n.Template
	}
	u := strings.TrimRight(base, "/") + "/" + strings.TrimPrefix(topic, "/")
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(body))
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	req.Header.Set("Title", title)
	req.Header.Set("Tags", "warning")
	if u := n.Variables["ack_post_url"]; u != "" {
		// ntfy's own http action: the phone POSTs straight to Revati when the button is tapped.
		req.Header.Set("Actions", "http, Acknowledge, "+u+", method=POST, clear=true")
	}
	req.Header.Set("Idempotency-Key", n.IdempotencyKey)
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return Receipt{Provider: p.Name(), State: "failed"}, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
	if resp.StatusCode/100 != 2 {
		return Receipt{Provider: p.Name(), State: "failed"}, fmt.Errorf("ntfy %s: %s", resp.Status, string(raw))
	}
	return Receipt{Provider: p.Name(), ProviderID: domain.NewID("ntfy"), State: "accepted_by_provider"}, nil
}
func (p *NtfyProvider) Health(_ context.Context) domain.ProviderHealth {
	p.mu.RLock()
	configured := len(p.baseURLs) > 0
	p.mu.RUnlock()
	state := "healthy"
	if !configured {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: p.Name(), Type: "ntfy", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}
