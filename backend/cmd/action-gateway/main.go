// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/gateway"
)

// version is set at release time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
	logger := log.New(os.Stdout, "action-gateway ", log.LstdFlags|log.LUTC|log.Lmsgprefix)
	addr := env("ACTION_GATEWAY_ADDR", ":8090")
	storePath := env("ACTION_GATEWAY_STORE", filepath.Join(os.TempDir(), "zyvor-action-gateway.json"))
	st, err := gateway.NewFileStore(storePath)
	if err != nil {
		logger.Fatal(err)
	}
	srv := &http.Server{Addr: addr, Handler: gateway.NewServer(st).Handler(), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		logger.Printf("listening on %s store=%s version=%s", addr, storePath, version)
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
