package main

import (
	"context"
	"net/http"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// gatewayAuth checks a shared-secret bearer token on both the HTTP and gRPC
// surfaces. An empty token disables the check (matches this gateway's
// GATEWAY_AUTH_TOKEN being optional for local dev/tests) — main.go logs a
// startup warning in that case.
type gatewayAuth struct {
	token string
}

func (a gatewayAuth) httpMiddleware(next http.Handler) http.Handler {
	if a.token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" || bearerMatches(r.Header.Get("Authorization"), a.token) {
			next.ServeHTTP(w, r)
			return
		}
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
	})
}

func (a gatewayAuth) unaryInterceptor(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
	if err := a.checkGRPC(ctx); err != nil {
		return nil, err
	}
	return handler(ctx, req)
}

func (a gatewayAuth) streamInterceptor(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
	if err := a.checkGRPC(ss.Context()); err != nil {
		return err
	}
	return handler(srv, ss)
}

func (a gatewayAuth) checkGRPC(ctx context.Context) error {
	if a.token == "" {
		return nil
	}
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing authorization metadata")
	}
	for _, v := range md.Get("authorization") {
		if bearerMatches(v, a.token) {
			return nil
		}
	}
	return status.Error(codes.Unauthenticated, "invalid or missing bearer token")
}

func bearerMatches(header, token string) bool {
	const prefix = "Bearer "
	return strings.HasPrefix(header, prefix) && strings.TrimPrefix(header, prefix) == token
}
