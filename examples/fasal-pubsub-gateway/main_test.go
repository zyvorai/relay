// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	pubsubpb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
)

func TestPublishMapsToRelayEvent(t *testing.T) {
	var captured RelayEvent
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/events" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(relaySrv.Close)

	gw := newGateway(&relayClient{baseURL: relaySrv.URL, http: relaySrv.Client()})
	topic := topicName("fasal-onprem", "irrigation.required")
	gw.registerTopic(topic)

	_, err := gw.Publish(context.Background(), &pubsubpb.PublishRequest{
		Topic: topic,
		Messages: []*pubsubpb.PubsubMessage{{
			Data:       []byte(`{"zone":"A4","recommended_action":{"target":"farm-controller","command":"irrigation.start"}}`),
			Attributes: map[string]string{"severity": "critical", "source": "fasal/Farm184/A4", "idempotency_key": "fasal/irrigation/184/A4/1"},
		}},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}

	if captured.Type != "irrigation.required" {
		t.Errorf("Type = %q, want irrigation.required", captured.Type)
	}
	if captured.Severity != "critical" {
		t.Errorf("Severity = %q, want critical", captured.Severity)
	}
	if captured.IdempotencyKey != "fasal/irrigation/184/A4/1" {
		t.Errorf("IdempotencyKey = %q", captured.IdempotencyKey)
	}
	if captured.Data["zone"] != "A4" {
		t.Errorf("Data[zone] = %v, want A4", captured.Data["zone"])
	}
}

// TestPublishAllCatalogEventTypes proves every entry in the fixed Fasal
// catalog (docs/FASAL_ACCOMMODATION.md #4.1/#4.2 in tt/relay, mirrored in
// fasalCatalog) maps correctly — not just the one representative type
// (irrigation.required) every other test/live check exercises. Publish
// doesn't gate on catalog membership, so this also covers topics outside
// the fixed list behaving the same way.
func TestPublishAllCatalogEventTypes(t *testing.T) {
	for _, eventType := range fasalCatalog {
		t.Run(eventType, func(t *testing.T) {
			var captured RelayEvent
			relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewDecoder(r.Body).Decode(&captured)
				w.WriteHeader(http.StatusAccepted)
			}))
			t.Cleanup(relaySrv.Close)

			gw := newGateway(&relayClient{baseURL: relaySrv.URL, http: relaySrv.Client()})
			topic := topicName("fasal-onprem", eventType)
			gw.registerTopic(topic)

			idempotencyKey := "fasal/" + eventType + "/184/A4/1"
			_, err := gw.Publish(context.Background(), &pubsubpb.PublishRequest{
				Topic: topic,
				Messages: []*pubsubpb.PubsubMessage{{
					Data:       []byte(`{"zone":"A4"}`),
					Attributes: map[string]string{"severity": "critical", "source": "fasal/Farm184/A4", "idempotency_key": idempotencyKey},
				}},
			})
			if err != nil {
				t.Fatalf("Publish: %v", err)
			}

			if captured.Type != eventType {
				t.Errorf("Type = %q, want %q", captured.Type, eventType)
			}
			if captured.Severity != "critical" {
				t.Errorf("Severity = %q, want critical", captured.Severity)
			}
			if captured.IdempotencyKey != idempotencyKey {
				t.Errorf("IdempotencyKey = %q, want %q", captured.IdempotencyKey, idempotencyKey)
			}
			if captured.Data["zone"] != "A4" {
				t.Errorf("Data[zone] = %v, want A4", captured.Data["zone"])
			}
		})
	}
}

func TestPublishRetryWithoutIdempotencyKeyDedupes(t *testing.T) {
	var keys []string
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var e RelayEvent
		_ = json.NewDecoder(r.Body).Decode(&e)
		keys = append(keys, e.IdempotencyKey)
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(relaySrv.Close)

	gw := newGateway(&relayClient{baseURL: relaySrv.URL, http: relaySrv.Client()})
	topic := topicName("fasal-onprem", "irrigation.required")
	gw.registerTopic(topic)

	publish := func() {
		_, err := gw.Publish(context.Background(), &pubsubpb.PublishRequest{
			Topic: topic,
			Messages: []*pubsubpb.PubsubMessage{{
				Data:       []byte(`{"zone":"A4"}`),
				Attributes: map[string]string{"severity": "critical", "source": "fasal/Farm184/A4"},
			}},
		})
		if err != nil {
			t.Fatalf("Publish: %v", err)
		}
	}
	publish()
	publish() // simulates a client retry of the identical logical message

	if len(keys) != 2 {
		t.Fatalf("want 2 relay calls, got %d", len(keys))
	}
	if keys[0] != keys[1] {
		t.Fatalf("retried publish of identical content got different idempotency keys: %q vs %q — dedup broken", keys[0], keys[1])
	}

	// A different payload must NOT collapse onto the same key.
	_, err := gw.Publish(context.Background(), &pubsubpb.PublishRequest{
		Topic: topic,
		Messages: []*pubsubpb.PubsubMessage{{
			Data:       []byte(`{"zone":"B1"}`),
			Attributes: map[string]string{"severity": "critical", "source": "fasal/Farm184/A4"},
		}},
	})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if keys[2] == keys[0] {
		t.Fatalf("distinct message content produced the same idempotency key %q", keys[0])
	}
}

func TestPublishSurfacesRelayError(t *testing.T) {
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"boom"}`, http.StatusUnauthorized)
	}))
	t.Cleanup(relaySrv.Close)

	gw := newGateway(&relayClient{baseURL: relaySrv.URL, http: relaySrv.Client()})
	topic := topicName("fasal-onprem", "irrigation.required")
	gw.registerTopic(topic)

	_, err := gw.Publish(context.Background(), &pubsubpb.PublishRequest{
		Topic:    topic,
		Messages: []*pubsubpb.PubsubMessage{{Data: []byte(`{}`)}},
	})
	if err == nil {
		t.Fatal("expected error when Relay rejects the event")
	}
}

func TestActionGatewayIdempotencyAndPull(t *testing.T) {
	gw := newGateway(&relayClient{})
	topic := topicName("fasal-onprem", "farm-actions")
	sub := subscriptionName("fasal-onprem", "farm-actions-sub")
	gw.registerTopic(topic)
	gw.registerSubscription(sub, topic, time.Minute)
	ag := newActionGateway(gw, sub)

	body := []byte(`{"action_id":"act_1","event_id":"evt_1","command":"irrigation.start","payload":{"zone":"A4"}}`)
	do := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/actions", strings.NewReader(string(body)))
		req.Header.Set("Idempotency-Key", "key-1")
		rec := httptest.NewRecorder()
		ag.handle(rec, req)
		return rec
	}

	first := do()
	if first.Code != http.StatusOK {
		t.Fatalf("status %d: %s", first.Code, first.Body.String())
	}
	var firstRes actionResult
	_ = json.Unmarshal(first.Body.Bytes(), &firstRes)

	second := do()
	if second.Header().Get("X-Idempotent-Replay") != "true" {
		t.Fatal("expected replay header on retried Idempotency-Key")
	}
	var secondRes actionResult
	_ = json.Unmarshal(second.Body.Bytes(), &secondRes)
	if firstRes.ProviderID != secondRes.ProviderID {
		t.Fatalf("provider mismatch %s vs %s", firstRes.ProviderID, secondRes.ProviderID)
	}

	pulled, err := gw.Pull(context.Background(), &pubsubpb.PullRequest{Subscription: sub, MaxMessages: 10})
	if err != nil {
		t.Fatalf("Pull: %v", err)
	}
	if len(pulled.ReceivedMessages) != 1 {
		t.Fatalf("want 1 queued action message (retry must not re-enqueue), got %d", len(pulled.ReceivedMessages))
	}
	rm := pulled.ReceivedMessages[0]
	if rm.Message.Attributes["command"] != "irrigation.start" {
		t.Errorf("command attribute = %q", rm.Message.Attributes["command"])
	}

	if _, err := gw.Acknowledge(context.Background(), &pubsubpb.AcknowledgeRequest{Subscription: sub, AckIds: []string{rm.AckId}}); err != nil {
		t.Fatalf("Acknowledge: %v", err)
	}
	afterAck, err := gw.Pull(context.Background(), &pubsubpb.PullRequest{Subscription: sub, MaxMessages: 10})
	if err != nil {
		t.Fatalf("Pull after ack: %v", err)
	}
	if len(afterAck.ReceivedMessages) != 0 {
		t.Fatalf("want empty backlog after ack, got %d", len(afterAck.ReceivedMessages))
	}
}

func TestActionGatewayMissingIdempotencyKey(t *testing.T) {
	gw := newGateway(&relayClient{})
	sub := subscriptionName("fasal-onprem", "farm-actions-sub")
	gw.registerSubscription(sub, topicName("fasal-onprem", "farm-actions"), time.Minute)
	ag := newActionGateway(gw, sub)

	req := httptest.NewRequest(http.MethodPost, "/v1/actions", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	ag.handle(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", rec.Code)
	}
}

func TestRedeliveryAfterAckDeadline(t *testing.T) {
	gw := newGateway(&relayClient{})
	topic := topicName("fasal-onprem", "farm-actions")
	sub := subscriptionName("fasal-onprem", "farm-actions-sub")
	gw.registerTopic(topic)
	gw.registerSubscription(sub, topic, 10*time.Millisecond)

	if err := gw.enqueue(sub, []byte(`{"command":"irrigation.start"}`), nil); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	first, err := gw.Pull(context.Background(), &pubsubpb.PullRequest{Subscription: sub, MaxMessages: 10})
	if err != nil || len(first.ReceivedMessages) != 1 {
		t.Fatalf("first pull: %v %d messages", err, len(first.ReceivedMessages))
	}

	time.Sleep(30 * time.Millisecond)
	gw.sweepExpired()

	second, err := gw.Pull(context.Background(), &pubsubpb.PullRequest{Subscription: sub, MaxMessages: 10})
	if err != nil {
		t.Fatalf("second pull: %v", err)
	}
	if len(second.ReceivedMessages) != 1 {
		t.Fatalf("want redelivered message after ack-deadline expiry, got %d", len(second.ReceivedMessages))
	}
	if second.ReceivedMessages[0].DeliveryAttempt != 2 {
		t.Errorf("DeliveryAttempt = %d, want 2", second.ReceivedMessages[0].DeliveryAttempt)
	}
}
