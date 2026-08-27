// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Command fasal-pubsub-gateway is an on-prem Google Pub/Sub-protocol-compatible
// gateway in front of Zyvor Relay, for customers (Fasal) whose tooling is
// already built against Pub/Sub semantics with no real Google Cloud project
// involved. See docs/FASAL_PUBSUB_GATEWAY.md.
//
// Inbound (Fasal publishes -> Relay events): the topic name a message is
// published to IS the Relay event type (e.g. "irrigation.required"); message
// attributes/data map onto docs/FASAL_ACCOMMODATION.md #5 Step A's event
// schema, and each publish becomes a POST /v1/events call.
//
// Outbound (Relay actions -> Fasal pulls): this binary also implements
// Relay's Action Gateway HTTP contract (docs/ACTION_GATEWAY_CONTRACT.md).
// Each action POSTed by Relay is queued as a Pub/Sub message that Fasal's
// on-prem consumer pulls and acks with the standard Pub/Sub client library.
package main

import (
	"crypto/tls"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	pubsubpb "cloud.google.com/go/pubsub/v2/apiv1/pubsubpb"
	"google.golang.org/grpc"
)

// fasalCatalog is the fixed set of inbound event types from
// docs/FASAL_ACCOMMODATION.md #4.1 (critical, action-gated) and #4.2
// (advisory, notify-only). Topic name == Relay event type.
var fasalCatalog = []string{
	"irrigation.required",
	"soil.moisture.critical",
	"fertigation.required",
	"disease.risk.critical",
	"device.control.required",
	"crop.advisory",
	"weather.advisory",
	"spray.advisory",
	"frost.alert",
	"pest.advisory",
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func main() {
	project := env("FASAL_GCP_PROJECT", "fasal-onprem")
	relayBase := env("RELAY_BASE_URL", "http://127.0.0.1:8080")
	relayToken := env("RELAY_AUTH_TOKEN", "demo-token")
	grpcAddr := env("GATEWAY_GRPC_ADDR", ":7051")
	httpAddr := env("GATEWAY_HTTP_ADDR", ":7080")
	actionsTopic := env("FASAL_ACTIONS_TOPIC", "farm-actions")
	actionsSub := env("FASAL_ACTIONS_SUBSCRIPTION", "farm-actions-sub")
	auth := gatewayAuth{token: env("GATEWAY_AUTH_TOKEN", "")}
	if auth.token == "" {
		log.Print("GATEWAY_AUTH_TOKEN not set — gRPC/HTTP surfaces are unauthenticated; do not expose beyond a trusted network")
	}

	gw := newGateway(&relayClient{baseURL: relayBase, token: relayToken, http: relayHTTPClient()})

	for _, t := range fasalCatalog {
		gw.registerTopic(topicName(project, t))
	}
	actionsTopicName := topicName(project, actionsTopic)
	actionsSubName := subscriptionName(project, actionsSub)
	gw.registerTopic(actionsTopicName)
	gw.registerSubscription(actionsSubName, actionsTopicName, 30*time.Second)

	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for range t.C {
			gw.sweepExpired()
		}
	}()

	ag := newActionGateway(gw, actionsSubName)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "product": "fasal-pubsub-gateway",
			"relay_base_url": relayBase, "actions_subscription": actionsSubName,
		})
	})
	mux.HandleFunc("POST /v1/actions", ag.handle)
	mux.HandleFunc("POST /v1/projects/{project}/topics/{topicVerb}", gw.httpPublish)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(auth.unaryInterceptor),
		grpc.StreamInterceptor(auth.streamInterceptor),
	)
	pubsubpb.RegisterPublisherServer(grpcServer, gw)
	pubsubpb.RegisterSubscriberServer(grpcServer, gw)

	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}
	go func() {
		log.Printf("fasal-pubsub-gateway grpc listening on %s", grpcAddr)
		log.Fatal(grpcServer.Serve(lis))
	}()

	log.Printf("fasal-pubsub-gateway http listening on %s (relay=%s)", httpAddr, relayBase)
	log.Fatal(http.ListenAndServe(httpAddr, auth.httpMiddleware(mux)))
}

func relayHTTPClient() *http.Client {
	insecure := strings.EqualFold(os.Getenv("RELAY_TLS_INSECURE"), "1") ||
		strings.EqualFold(os.Getenv("RELAY_TLS_INSECURE"), "true") ||
		strings.EqualFold(os.Getenv("RELAY_TLS_INSECURE"), "yes")
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if insecure {
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // PoV / self-signed lab only
	}
	return &http.Client{Timeout: 10 * time.Second, Transport: tr}
}
