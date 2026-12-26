// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package webui embeds the operator console's static web build (see
// scripts/build-webui.sh) directly into the revati binary — single-binary
// edge deploy, no separate web server or reverse proxy.
package webui

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed all:dist
var distFS embed.FS

// Handler serves the embedded console build, falling back to index.html
// for client-side routes (SPA). ok is false when dist/ only holds its
// placeholder — i.e. scripts/build-webui.sh hasn't run — so callers can
// skip mounting it and stay API-only.
func Handler() (handler http.Handler, ok bool) {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil, false
	}
	if _, err := fs.Stat(sub, "index.html"); err != nil {
		return nil, false
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p != "" {
			if _, err := fs.Stat(sub, p); err != nil {
				r = r.Clone(r.Context())
				r.URL.Path = "/"
			}
		}
		fileServer.ServeHTTP(w, r)
	}), true
}
