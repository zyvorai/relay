// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
	"github.com/zyvorai/zyvor-revati/backend/internal/webhook"
)

const (
	jobWebhookDeliver = "webhook_deliver"
	webhookAttempts   = 8
	webhookCacheTTL   = 5 * time.Second
)

// webhookTopics maps an audit entry to the public topic it is announced as. Only these pairs
// are ever sent, so internal bookkeeping (jobs, outbox, previews) cannot leak into a
// subscriber's feed and a delivery failure cannot trigger another delivery.
var webhookTopics = map[[2]string]string{
	{"ack", "acknowledge"}:       "event.acknowledged",
	{"workflow", "notified"}:     "event.notified",
	{"workflow", "escalated"}:    "event.escalated",
	{"workflow", "failed"}:       "event.failed",
	{"suppress", "silence"}:      "event.suppressed",
	{"suppress", "group"}:        "event.suppressed",
	{"suppress", "inhibit"}:      "event.suppressed",
	{"workflow", "rejected"}:     "event.rejected",
	{"approval", "approved"}:     "approval.approved",
	{"action", "pending"}:        "action.requested",
	{"action", "executed"}:       "action.executed",
	{"action", "failed"}:         "action.failed",
	{"verification", "verified"}: "verification.verified",
	{"verification", "failed"}:   "verification.failed",
	{"compensation", "executed"}: "compensation.executed",
	{"compensation", "failed"}:   "compensation.failed",
}

type webhookCache struct {
	mu    sync.Mutex
	items map[string]cachedHooks
}

type cachedHooks struct {
	hooks   []domain.Webhook
	expires time.Time
}

func (c *webhookCache) get(tenant string, now time.Time) ([]domain.Webhook, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.items[tenant]
	if !ok || now.After(it.expires) {
		return nil, false
	}
	return it.hooks, true
}

func (c *webhookCache) put(tenant string, hooks []domain.Webhook, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items == nil {
		c.items = map[string]cachedHooks{}
	}
	c.items[tenant] = cachedHooks{hooks: hooks, expires: now.Add(webhookCacheTTL)}
}

// InvalidateWebhooks drops the cached subscriptions for tenant. Call it after any change.
func (s *Service) InvalidateWebhooks(tenant string) {
	s.whCache.mu.Lock()
	defer s.whCache.mu.Unlock()
	delete(s.whCache.items, tenant)
}

func (s *Service) activeWebhooks(ctx context.Context, tenant string) []domain.Webhook {
	now := s.Now()
	if h, ok := s.whCache.get(tenant, now); ok {
		return h
	}
	all, err := s.Store.ListWebhooks(ctx, tenant)
	if err != nil {
		s.log().Warn("list webhooks failed", "tenant_id", tenant, "error", err)
		return nil
	}
	on := all[:0:0]
	for _, w := range all {
		if w.Enabled {
			on = append(on, w)
		}
	}
	s.whCache.put(tenant, on, now)
	return on
}

// announce is called for every audit entry; it queues a delivery for each subscription that
// wants the entry's topic. Webhooks are best effort relative to the audit write: a crash between
// the two loses the notification, never the event. The delivery itself is a durable job with
// retries and a dead-letter queue.
func (s *Service) announce(ctx context.Context, tenant, eventID, kind, state string, details map[string]any) {
	topic, ok := webhookTopics[[2]string{kind, state}]
	if !ok {
		return
	}
	s.emitWebhook(ctx, tenant, eventID, topic, details)
}

func (s *Service) emitWebhook(ctx context.Context, tenant, eventID, topic string, details map[string]any) {
	hooks := s.activeWebhooks(ctx, tenant)
	var targets []domain.Webhook
	for _, w := range hooks {
		if webhook.Matches(w.Events, topic) {
			targets = append(targets, w)
		}
	}
	if len(targets) == 0 {
		return
	}
	var ev any
	tp := ""
	if e, err := s.Store.GetEvent(ctx, tenant, eventID); err == nil {
		ev = e
		tp = e.Tags[trace.TagKey]
	}
	now := s.Now()
	for _, w := range targets {
		msgID := domain.NewID("msg")
		body, err := json.Marshal(map[string]any{
			"id": msgID, "type": topic, "created_at": now.Format(time.RFC3339), "tenant_id": tenant,
			"data": map[string]any{"event": ev, "details": details},
		})
		if err != nil {
			s.log().Warn("webhook body not encodable", "topic", topic, "error", err)
			continue
		}
		j := domain.Job{
			ID: domain.NewID("job"), TenantID: tenant, EventID: eventID, Kind: jobWebhookDeliver, RunAt: now, Max: webhookAttempts, Status: "pending",
			Payload:   map[string]any{"webhook_id": w.ID, "topic": topic, "msg_id": msgID, "body": string(body), "traceparent": tp},
			CreatedAt: now, UpdatedAt: now,
		}
		if err := s.Store.ScheduleJob(ctx, j); err != nil {
			s.log().Warn("could not queue webhook delivery", "webhook_id", w.ID, "topic", topic, "error", err)
			continue
		}
		_ = s.Store.PutWebhookDelivery(ctx, domain.WebhookDelivery{ID: msgID, TenantID: tenant, WebhookID: w.ID, EventID: eventID, Topic: topic, Status: "pending", CreatedAt: now, UpdatedAt: now})
	}
}

// SendTestWebhook queues a webhook.test message to one endpoint, whether or not it subscribes
// to it, so an operator can check the URL and the signature before relying on it.
func (s *Service) SendTestWebhook(ctx context.Context, tenant, id string) (string, error) {
	w, err := s.Store.GetWebhook(ctx, tenant, id)
	if err != nil {
		return "", err
	}
	now := s.Now()
	msgID := domain.NewID("msg")
	body, _ := json.Marshal(map[string]any{
		"id": msgID, "type": "webhook.test", "created_at": now.Format(time.RFC3339), "tenant_id": tenant,
		"data": map[string]any{"message": "Test message from Zyvor Revati", "webhook_id": w.ID},
	})
	j := domain.Job{
		ID: domain.NewID("job"), TenantID: tenant, EventID: "-", Kind: jobWebhookDeliver, RunAt: now, Max: webhookAttempts, Status: "pending",
		Payload:   map[string]any{"webhook_id": w.ID, "topic": "webhook.test", "msg_id": msgID, "body": string(body)},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.Store.ScheduleJob(ctx, j); err != nil {
		return "", err
	}
	_ = s.Store.PutWebhookDelivery(ctx, domain.WebhookDelivery{ID: msgID, TenantID: tenant, WebhookID: w.ID, Topic: "webhook.test", Status: "pending", CreatedAt: now, UpdatedAt: now})
	return msgID, nil
}

func (s *Service) processWebhookDeliver(ctx context.Context, j domain.Job) error {
	str := func(k string) string { v, _ := j.Payload[k].(string); return v }
	hookID, topic, msgID, body := str("webhook_id"), str("topic"), str("msg_id"), str("body")
	if hookID == "" || msgID == "" || body == "" {
		return nil // malformed job: retrying cannot fix it
	}
	d := domain.WebhookDelivery{ID: msgID, TenantID: j.TenantID, WebhookID: hookID, EventID: j.EventID, Topic: topic, Attempts: j.Attempts, CreatedAt: j.CreatedAt, UpdatedAt: s.Now()}
	w, err := s.Store.GetWebhook(ctx, j.TenantID, hookID)
	if errors.Is(err, store.ErrNotFound) {
		return nil // endpoint deleted since the message was queued
	}
	if err != nil {
		return err
	}
	if !w.Enabled && topic != "webhook.test" {
		d.Status, d.LastError = "failed", "endpoint disabled before delivery"
		_ = s.Store.PutWebhookDelivery(ctx, d)
		return nil
	}
	ctx = trace.WithHeader(ctx, str("traceparent"))
	c := s.WebhookHTTP
	if c == nil {
		c = webhook.NewClient(10 * time.Second)
	}
	res, sendErr := webhook.Send(ctx, c, w.URL, w.Secret, msgID, s.Now(), []byte(body))
	d.HTTPStatus, d.Response = res.Status, res.Body
	switch {
	case sendErr == nil:
		d.Status = "delivered"
	case j.Attempts >= j.Max:
		d.Status, d.LastError = "failed", sendErr.Error()
	default:
		d.Status, d.LastError = "retrying", sendErr.Error()
	}
	_ = s.Store.PutWebhookDelivery(ctx, d)
	if sendErr != nil {
		return fmt.Errorf("webhook %s: %w", w.ID, sendErr)
	}
	return nil
}

// traced returns ctx carrying the event's trace context, so outbound calls made for the event
// (action gateway, probes) join the trace of the request that created it.
func (s *Service) traced(ctx context.Context, tenant, eventID string) context.Context {
	if e, err := s.Store.GetEvent(ctx, tenant, eventID); err == nil {
		return trace.WithHeader(ctx, e.Tags[trace.TagKey])
	}
	return ctx
}
