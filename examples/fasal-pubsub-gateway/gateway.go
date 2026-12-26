// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	pubsubpb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Gateway implements the Google Pub/Sub Publisher and Subscriber gRPC services
// (cloud.google.com/go/pubsub/v2/apiv1/pubsubpb) on top of Revati's real API:
// publish -> POST /v1/events, and an in-memory pull queue for the outbound
// (Revati Action Gateway -> Fasal) direction. Topics/subscriptions are simple
// in-memory bookkeeping since Revati has no such resources of its own.
type Gateway struct {
	pubsubpb.UnimplementedPublisherServer
	pubsubpb.UnimplementedSubscriberServer

	revati *revatiClient
	seq   uint64

	mu            sync.Mutex
	topics        map[string]bool
	subscriptions map[string]*subscriptionQueue
}

type queuedMessage struct {
	msg        *pubsubpb.PubsubMessage
	deliveries int32
}

type pendingAck struct {
	msg      queuedMessage
	deadline time.Time
}

type subscriptionQueue struct {
	mu          sync.Mutex
	topic       string
	ackDeadline time.Duration
	backlog     []queuedMessage
	pending     map[string]*pendingAck
}

func newGateway(revati *revatiClient) *Gateway {
	return &Gateway{
		revati:         revati,
		topics:        map[string]bool{},
		subscriptions: map[string]*subscriptionQueue{},
	}
}

func topicName(project, topic string) string {
	return "projects/" + project + "/topics/" + topic
}

func subscriptionName(project, sub string) string {
	return "projects/" + project + "/subscriptions/" + sub
}

func shortName(full string) string {
	if i := strings.LastIndex(full, "/"); i >= 0 {
		return full[i+1:]
	}
	return full
}

func (g *Gateway) nextID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, atomic.AddUint64(&g.seq, 1))
}

// registerTopic/registerSubscription seed the fixed Fasal catalog at startup,
// bypassing the gRPC Create* calls.
func (g *Gateway) registerTopic(name string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.topics[name] = true
}

func (g *Gateway) registerSubscription(name, topic string, ackDeadline time.Duration) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.subscriptions[name] = &subscriptionQueue{topic: topic, ackDeadline: ackDeadline, pending: map[string]*pendingAck{}}
}

// enqueue places a message directly onto a subscription's backlog, used by the
// Action Gateway HTTP handler (Revati -> Fasal direction) instead of Publish
// (which is for the Fasal -> Revati direction).
func (g *Gateway) enqueue(subFullName string, data []byte, attrs map[string]string) error {
	g.mu.Lock()
	q, ok := g.subscriptions[subFullName]
	g.mu.Unlock()
	if !ok {
		return fmt.Errorf("subscription %s not registered", subFullName)
	}
	msg := &pubsubpb.PubsubMessage{
		Data:        data,
		Attributes:  attrs,
		MessageId:   g.nextID("msg"),
		PublishTime: timestamppb.Now(),
	}
	q.mu.Lock()
	q.backlog = append(q.backlog, queuedMessage{msg: msg})
	q.mu.Unlock()
	return nil
}

// sweepExpired requeues messages whose ack deadline passed without an Ack,
// approximating real Pub/Sub redelivery semantics.
func (g *Gateway) sweepExpired() {
	g.mu.Lock()
	subs := make([]*subscriptionQueue, 0, len(g.subscriptions))
	for _, q := range g.subscriptions {
		subs = append(subs, q)
	}
	g.mu.Unlock()
	now := time.Now()
	for _, q := range subs {
		q.mu.Lock()
		for id, p := range q.pending {
			if now.After(p.deadline) {
				q.backlog = append(q.backlog, p.msg)
				delete(q.pending, id)
			}
		}
		q.mu.Unlock()
	}
}

// --- Publisher ---

func (g *Gateway) CreateTopic(_ context.Context, t *pubsubpb.Topic) (*pubsubpb.Topic, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.topics[t.GetName()] {
		return nil, status.Errorf(codes.AlreadyExists, "topic %s already exists", t.GetName())
	}
	g.topics[t.GetName()] = true
	return t, nil
}

func (g *Gateway) Publish(ctx context.Context, req *pubsubpb.PublishRequest) (*pubsubpb.PublishResponse, error) {
	ids := make([]string, 0, len(req.GetMessages()))
	for _, m := range req.GetMessages() {
		id, err := g.publishOne(ctx, req.GetTopic(), m)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "revati accept event: %v", err)
		}
		ids = append(ids, id)
	}
	return &pubsubpb.PublishResponse{MessageIds: ids}, nil
}

func (g *Gateway) publishOne(ctx context.Context, fullTopic string, m *pubsubpb.PubsubMessage) (string, error) {
	id := g.nextID("msg")
	m.MessageId = id
	m.PublishTime = timestamppb.Now()
	g.mu.Lock()
	g.topics[fullTopic] = true
	g.mu.Unlock()
	if err := g.revati.AcceptEvent(ctx, eventFromMessage(shortName(fullTopic), m)); err != nil {
		return "", err
	}
	return id, nil
}

// eventFromMessage maps a Pub/Sub message onto a Revati event using the wire
// contract this gateway defines: topic name is the Revati event type, and
// attributes/data map 1:1 onto Revati's event schema.
func eventFromMessage(topic string, m *pubsubpb.PubsubMessage) RevatiEvent {
	data := map[string]any{}
	if len(m.GetData()) > 0 {
		if err := json.Unmarshal(m.GetData(), &data); err != nil {
			data = map[string]any{"raw": base64.StdEncoding.EncodeToString(m.GetData())}
		}
	}
	attrs := m.GetAttributes()
	idempotencyKey := attrs["idempotency_key"]
	if idempotencyKey == "" {
		// No caller-supplied key: derive a stable one from the message content
		// (not the Pub/Sub message ID, which is fresh on every retry) so a
		// retried publish of the same logical message dedupes at Revati instead
		// of silently creating a duplicate event.
		h := sha256.Sum256([]byte(topic + "|" + attrs["source"] + "|" + attrs["severity"] + "|" + string(m.GetData())))
		idempotencyKey = "auto/" + hex.EncodeToString(h[:16])
	}
	return RevatiEvent{
		Type:           topic,
		Source:         attrs["source"],
		Severity:       attrs["severity"],
		IdempotencyKey: idempotencyKey,
		Data:           data,
	}
}

// --- Subscriber ---

func (g *Gateway) CreateSubscription(_ context.Context, s *pubsubpb.Subscription) (*pubsubpb.Subscription, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, ok := g.subscriptions[s.GetName()]; ok {
		return nil, status.Errorf(codes.AlreadyExists, "subscription %s already exists", s.GetName())
	}
	if !g.topics[s.GetTopic()] {
		return nil, status.Errorf(codes.NotFound, "topic %s not found", s.GetTopic())
	}
	deadline := s.GetAckDeadlineSeconds()
	if deadline <= 0 {
		deadline = 10
	}
	g.subscriptions[s.GetName()] = &subscriptionQueue{
		topic: s.GetTopic(), ackDeadline: time.Duration(deadline) * time.Second, pending: map[string]*pendingAck{},
	}
	return s, nil
}

func (g *Gateway) Pull(_ context.Context, req *pubsubpb.PullRequest) (*pubsubpb.PullResponse, error) {
	g.mu.Lock()
	q, ok := g.subscriptions[req.GetSubscription()]
	g.mu.Unlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "subscription %s not found", req.GetSubscription())
	}
	max := int(req.GetMaxMessages())
	if max <= 0 {
		max = 10
	}
	return &pubsubpb.PullResponse{ReceivedMessages: q.pull(g, max)}, nil
}

func (q *subscriptionQueue) pull(g *Gateway, max int) []*pubsubpb.ReceivedMessage {
	q.mu.Lock()
	defer q.mu.Unlock()
	n := max
	if n > len(q.backlog) {
		n = len(q.backlog)
	}
	out := make([]*pubsubpb.ReceivedMessage, 0, n)
	for i := 0; i < n; i++ {
		item := q.backlog[i]
		item.deliveries++
		ackID := g.nextID("ack")
		q.pending[ackID] = &pendingAck{msg: item, deadline: time.Now().Add(q.ackDeadline)}
		out = append(out, &pubsubpb.ReceivedMessage{AckId: ackID, Message: item.msg, DeliveryAttempt: item.deliveries})
	}
	q.backlog = q.backlog[n:]
	return out
}

func (g *Gateway) Acknowledge(_ context.Context, req *pubsubpb.AcknowledgeRequest) (*emptypb.Empty, error) {
	g.mu.Lock()
	q, ok := g.subscriptions[req.GetSubscription()]
	g.mu.Unlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "subscription %s not found", req.GetSubscription())
	}
	q.mu.Lock()
	for _, id := range req.GetAckIds() {
		delete(q.pending, id)
	}
	q.mu.Unlock()
	return &emptypb.Empty{}, nil
}

func (g *Gateway) ModifyAckDeadline(_ context.Context, req *pubsubpb.ModifyAckDeadlineRequest) (*emptypb.Empty, error) {
	g.mu.Lock()
	q, ok := g.subscriptions[req.GetSubscription()]
	g.mu.Unlock()
	if !ok {
		return nil, status.Errorf(codes.NotFound, "subscription %s not found", req.GetSubscription())
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	for _, id := range req.GetAckIds() {
		p, ok := q.pending[id]
		if !ok {
			continue
		}
		if req.GetAckDeadlineSeconds() <= 0 {
			q.backlog = append(q.backlog, p.msg)
			delete(q.pending, id)
			continue
		}
		p.deadline = time.Now().Add(time.Duration(req.GetAckDeadlineSeconds()) * time.Second)
	}
	return &emptypb.Empty{}, nil
}

// StreamingPull is what real Pub/Sub client libraries use by default for
// subscribing (unlike unary Pull, which they only use if explicitly
// configured). It reuses Acknowledge/ModifyAckDeadline for anything the
// client sends back, and subscriptionQueue.pull for delivery — no duplicated
// queue-mutation logic.
func (g *Gateway) StreamingPull(stream pubsubpb.Subscriber_StreamingPullServer) error {
	first, err := stream.Recv()
	if err != nil {
		return err
	}
	subName := first.GetSubscription()
	if subName == "" {
		return status.Error(codes.InvalidArgument, "first StreamingPullRequest must set subscription")
	}
	g.mu.Lock()
	q, ok := g.subscriptions[subName]
	g.mu.Unlock()
	if !ok {
		return status.Errorf(codes.NotFound, "subscription %s not found", subName)
	}
	if err := g.applyStreamingPullRequest(stream.Context(), subName, first); err != nil {
		return err
	}

	errCh := make(chan error, 1)
	go func() {
		for {
			req, err := stream.Recv()
			if err != nil {
				if err != io.EOF {
					select {
					case errCh <- err:
					default:
					}
				}
				return
			}
			if err := g.applyStreamingPullRequest(stream.Context(), subName, req); err != nil {
				select {
				case errCh <- err:
				default:
				}
				return
			}
		}
	}()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	ctx := stream.Context()
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			return err
		case <-ticker.C:
			msgs := q.pull(g, 10)
			if len(msgs) == 0 {
				continue
			}
			if err := stream.Send(&pubsubpb.StreamingPullResponse{ReceivedMessages: msgs}); err != nil {
				return err
			}
		}
	}
}

// applyStreamingPullRequest handles the ack/modify-deadline fields a
// StreamingPullRequest can carry after the first one, by delegating to the
// same Acknowledge/ModifyAckDeadline RPCs the unary surface uses.
func (g *Gateway) applyStreamingPullRequest(ctx context.Context, subName string, req *pubsubpb.StreamingPullRequest) error {
	if ids := req.GetAckIds(); len(ids) > 0 {
		if _, err := g.Acknowledge(ctx, &pubsubpb.AcknowledgeRequest{Subscription: subName, AckIds: ids}); err != nil {
			return err
		}
	}
	ackIDs := req.GetModifyDeadlineAckIds()
	secs := req.GetModifyDeadlineSeconds()
	if len(ackIDs) != len(secs) {
		return status.Error(codes.InvalidArgument, "modify_deadline_ack_ids/modify_deadline_seconds length mismatch")
	}
	for i, id := range ackIDs {
		if _, err := g.ModifyAckDeadline(ctx, &pubsubpb.ModifyAckDeadlineRequest{Subscription: subName, AckIds: []string{id}, AckDeadlineSeconds: secs[i]}); err != nil {
			return err
		}
	}
	return nil
}
