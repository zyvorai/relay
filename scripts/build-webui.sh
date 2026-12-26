#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Static-export the Expo operator console and drop it where the revati
# binary embeds it (backend/internal/webui/dist, see webui.go). Run before
# any revati build (deploy-remote.sh does this automatically) — without it,
# the binary falls back to API-only, serving the committed .gitkeep only.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${ROOT}/backend/internal/webui/dist"

echo "  💡 Building web console → ${OUT}"
( cd "${ROOT}/frontend" && npx expo export --platform web --output-dir "${OUT}" )
# expo export empties the output dir; keep the committed placeholder so the tree stays clean.
touch "${OUT}/.gitkeep"
[[ -f "${OUT}/index.html" ]] || { echo "  ❌ expo export did not produce index.html" >&2; exit 1; }
echo "  ✅ Web console built ($(du -sh "${OUT}" | cut -f1))"
