// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package bus

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
)

type Message struct {
	ID, Key    string
	Body       []byte
	Attributes map[string]string
}
type Publisher interface {
	Publish(context.Context, string, Message) (string, error)
	Health(context.Context) domain.ProviderHealth
}

type MockPublisher struct{}

func (MockPublisher) Publish(_ context.Context, _ string, _ Message) (string, error) {
	return domain.NewID("pub"), nil
}
func (MockPublisher) Health(_ context.Context) domain.ProviderHealth {
	return domain.ProviderHealth{ID: "mock-pubsub", Type: "event_bus", State: "healthy", SuccessRate: 100, CheckedAt: time.Now().UTC()}
}

type GCPPubSub struct {
	ProjectID string
	Tokens    notify.TokenSource
	Client    *http.Client
}

func (p *GCPPubSub) Publish(ctx context.Context, topic string, m Message) (string, error) {
	if p.ProjectID == "" {
		return "", errors.New("GCP_PROJECT_ID not configured")
	}
	tok, err := p.Tokens.Token(ctx)
	if err != nil {
		return "", err
	}
	attrs := m.Attributes
	if attrs == nil {
		attrs = map[string]string{}
	}
	attrs["zyvor_message_id"] = m.ID
	attrs["idempotency_key"] = m.Key
	payload := map[string]any{"messages": []any{map[string]any{"data": base64.StdEncoding.EncodeToString(m.Body), "attributes": attrs, "orderingKey": m.Key}}}
	b, _ := json.Marshal(payload)
	u := fmt.Sprintf("https://pubsub.googleapis.com/v1/projects/%s/topics/%s:publish", p.ProjectID, topic)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(b))
	req.Header.Set("Authorization", "Bearer "+tok)
	req.Header.Set("Content-Type", "application/json")
	c := p.Client
	if c == nil {
		c = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("pubsub %s: %s", resp.Status, string(raw))
	}
	var out struct {
		MessageIDs []string `json:"messageIds"`
	}
	_ = json.Unmarshal(raw, &out)
	if len(out.MessageIDs) > 0 {
		return out.MessageIDs[0], nil
	}
	return "", nil
}
func (p *GCPPubSub) Health(_ context.Context) domain.ProviderHealth {
	state := "healthy"
	if p.ProjectID == "" {
		state = "unconfigured"
	}
	return domain.ProviderHealth{ID: "google-pubsub", Type: "event_bus", State: state, SuccessRate: 100, CheckedAt: time.Now().UTC()}
}
