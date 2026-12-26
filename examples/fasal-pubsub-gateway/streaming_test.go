// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"net"
	"testing"
	"time"

	pubsubpb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// startBufGateway runs a real gRPC server backed by gw over an in-memory
// listener and returns a connected client conn, exercising the actual wire
// protocol (not just direct Go method calls) the way a real Pub/Sub client
// library would.
func startBufGateway(t *testing.T, gw *Gateway) *grpc.ClientConn {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	pubsubpb.RegisterSubscriberServer(srv, gw)
	pubsubpb.RegisterPublisherServer(srv, gw)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestStreamingPullDeliversAndAcks(t *testing.T) {
	gw := newGateway(&revatiClient{})
	topic := topicName("fasal-onprem", "farm-actions")
	sub := subscriptionName("fasal-onprem", "farm-actions-sub")
	gw.registerTopic(topic)
	gw.registerSubscription(sub, topic, time.Minute)
	if err := gw.enqueue(sub, []byte(`{"command":"irrigation.start"}`), map[string]string{"action_id": "act_1"}); err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	conn := startBufGateway(t, gw)
	client := pubsubpb.NewSubscriberClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := client.StreamingPull(ctx)
	if err != nil {
		t.Fatalf("StreamingPull: %v", err)
	}
	if err := stream.Send(&pubsubpb.StreamingPullRequest{Subscription: sub, StreamAckDeadlineSeconds: 30}); err != nil {
		t.Fatalf("send initial request: %v", err)
	}

	resp, err := stream.Recv()
	if err != nil {
		t.Fatalf("recv: %v", err)
	}
	if len(resp.ReceivedMessages) != 1 {
		t.Fatalf("want 1 message, got %d", len(resp.ReceivedMessages))
	}
	rm := resp.ReceivedMessages[0]
	if rm.Message.Attributes["action_id"] != "act_1" {
		t.Fatalf("action_id attribute = %q", rm.Message.Attributes["action_id"])
	}

	if err := stream.Send(&pubsubpb.StreamingPullRequest{AckIds: []string{rm.AckId}}); err != nil {
		t.Fatalf("send ack: %v", err)
	}
	_ = stream.CloseSend()

	// Confirm the ack actually landed: a fresh unary Pull on the same
	// subscription should find nothing left.
	time.Sleep(100 * time.Millisecond)
	after, err := gw.Pull(context.Background(), &pubsubpb.PullRequest{Subscription: sub, MaxMessages: 10})
	if err != nil {
		t.Fatalf("Pull after streaming ack: %v", err)
	}
	if len(after.ReceivedMessages) != 0 {
		t.Fatalf("want empty backlog after streaming ack, got %d", len(after.ReceivedMessages))
	}
}

func TestStreamingPullRequiresSubscriptionOnFirstMessage(t *testing.T) {
	gw := newGateway(&revatiClient{})
	conn := startBufGateway(t, gw)
	client := pubsubpb.NewSubscriberClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	stream, err := client.StreamingPull(ctx)
	if err != nil {
		t.Fatalf("StreamingPull: %v", err)
	}
	if err := stream.Send(&pubsubpb.StreamingPullRequest{}); err != nil {
		t.Fatalf("send: %v", err)
	}
	if _, err := stream.Recv(); err == nil {
		t.Fatal("expected error when first request omits subscription")
	}
}
