// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/zyvorai/relay/backend/internal/gateway"
)

func main() {
	logger := log.New(os.Stdout, "action-gateway ", log.LstdFlags|log.LUTC|log.Lmsgprefix)
	addr := env("ACTION_GATEWAY_ADDR", ":8090")
	storePath := env("ACTION_GATEWAY_STORE", filepath.Join(os.TempDir(), "zyvor-action-gateway.json"))
	st, err := gateway.NewFileStore(storePath)
	if err != nil {
		logger.Fatal(err)
	}
	srv := &http.Server{Addr: addr, Handler: gateway.NewServer(st).Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		logger.Printf("listening on %s store=%s", addr, storePath)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdown)
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
