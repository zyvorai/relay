// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

func TestHTTPMiddlewareRequiresToken(t *testing.T) {
	auth := gatewayAuth{token: "secret"}
	ok := auth.httpMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"missing", "", http.StatusUnauthorized},
		{"wrong token", "Bearer nope", http.StatusUnauthorized},
		{"correct token", "Bearer secret", http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/actions", nil)
			if c.header != "" {
				req.Header.Set("Authorization", c.header)
			}
			rec := httptest.NewRecorder()
			ok.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}

func TestHTTPMiddlewareAcceptsBasicAuthPassword(t *testing.T) {
	// Mirrors Revati's own Action Gateway caller: net/http sends Basic auth
	// automatically for URL userinfo, with no Authorization header set
	// explicitly and no support for adding one — this is the only auth this
	// specific caller can ever produce.
	auth := gatewayAuth{token: "secret"}
	wrapped := auth.httpMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	cases := []struct {
		name       string
		user, pass string
		want       int
	}{
		{"correct password, any username", "gateway", "secret", http.StatusOK},
		{"wrong password", "gateway", "nope", http.StatusUnauthorized},
		{"empty username still checked on password", "", "secret", http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/v1/actions", nil)
			req.SetBasicAuth(c.user, c.pass)
			rec := httptest.NewRecorder()
			wrapped.ServeHTTP(rec, req)
			if rec.Code != c.want {
				t.Fatalf("status = %d, want %d", rec.Code, c.want)
			}
		})
	}
}

func TestHTTPMiddlewareHealthzAlwaysOpen(t *testing.T) {
	auth := gatewayAuth{token: "secret"}
	wrapped := auth.httpMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz should bypass auth, got status %d", rec.Code)
	}
}

func TestHTTPMiddlewareOpenWhenTokenUnset(t *testing.T) {
	auth := gatewayAuth{}
	wrapped := auth.httpMiddleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodPost, "/v1/actions", nil)
	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unset GATEWAY_AUTH_TOKEN should leave the gateway open, got status %d", rec.Code)
	}
}

func TestGRPCUnaryInterceptorRequiresToken(t *testing.T) {
	auth := gatewayAuth{token: "secret"}
	handler := func(ctx context.Context, req any) (any, error) { return "ok", nil }

	if _, err := auth.unaryInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, handler); err == nil {
		t.Fatal("expected Unauthenticated error with no metadata")
	}

	badCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer wrong"))
	if _, err := auth.unaryInterceptor(badCtx, nil, &grpc.UnaryServerInfo{}, handler); err == nil {
		t.Fatal("expected Unauthenticated error with wrong token")
	}

	goodCtx := metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer secret"))
	out, err := auth.unaryInterceptor(goodCtx, nil, &grpc.UnaryServerInfo{}, handler)
	if err != nil {
		t.Fatalf("unexpected error with correct token: %v", err)
	}
	if out != "ok" {
		t.Fatalf("handler result = %v", out)
	}
}

func TestGRPCInterceptorOpenWhenTokenUnset(t *testing.T) {
	auth := gatewayAuth{}
	handler := func(ctx context.Context, req any) (any, error) { return "ok", nil }
	if _, err := auth.unaryInterceptor(context.Background(), nil, &grpc.UnaryServerInfo{}, handler); err != nil {
		t.Fatalf("unset GATEWAY_AUTH_TOKEN should leave gRPC open, got: %v", err)
	}
}
