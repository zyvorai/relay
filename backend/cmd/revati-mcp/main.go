// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// revati-mcp is a Model Context Protocol server that lets an AI agent propose events to Zyvor
// Revati and watch what happens to them, without any way to approve or run an action.
//
//	REVATI_URL=https://revati.example REVATI_TOKEN=zrk_... revati-mcp
//
// Use an API key with the "agent" role (Settings → API keys). The server speaks MCP over
// standard input and output; register it with your agent as a stdio server.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/zyvorai/zyvor-revati/backend/internal/mcp"
	"github.com/zyvorai/zyvor-revati/backend/pkg/revati"
)

// version is set at release time: -ldflags "-X main.version=v1.2.3".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "version") {
		fmt.Println(version)
		return
	}
	url, token := os.Getenv("REVATI_URL"), os.Getenv("REVATI_TOKEN")
	if url == "" || token == "" {
		fmt.Fprintln(os.Stderr, "revati-mcp: set REVATI_URL and REVATI_TOKEN (an API key with the agent role)")
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	srv := &mcp.Server{B: revati.New(url, token), Name: os.Getenv("REVATI_MCP_NAME"), Version: version}
	// stdout carries the protocol; anything human-readable goes to stderr.
	fmt.Fprintln(os.Stderr, "revati-mcp: serving MCP on stdio, talking to", url)
	if err := srv.Serve(ctx, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "revati-mcp:", err)
		os.Exit(1)
	}
}
