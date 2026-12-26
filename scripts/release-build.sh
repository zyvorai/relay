#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
#
# Build release artifacts into dist-release/:
#   revati-<version>-linux-{amd64,arm64}.tar.gz   (revati + action-gateway + revati-agent + revatictl + revati-mcp + migrations + openapi.yaml)
#   SHA256SUMS
#   image/{revati,action-gateway}                 (linux/amd64 binaries for the container images)
#
# The revati binary is built with the postgres tag and embeds the web console, so
# the console is exported first (SKIP_CONSOLE=1 reuses the last export).
#
#   scripts/release-build.sh v1.2.3
#
# Pure Go cross-compile (CGO off): no extra toolchains or emulation needed.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
VERSION="${1:-}"
OUT="$ROOT/dist-release"
PLATFORMS="${PLATFORMS:-linux/amd64 linux/arm64}"

if ! [[ "$VERSION" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$ ]]; then
  echo "usage: $0 vMAJOR.MINOR.PATCH[-prerelease]   (got: '${VERSION}')" >&2
  exit 2
fi

rm -rf "$OUT"
mkdir -p "$OUT/image"

if [[ -z "${SKIP_CONSOLE:-}" ]]; then
  [[ -d "$ROOT/frontend/node_modules" ]] || (cd "$ROOT/frontend" && npm ci --no-audit --no-fund)
  "$ROOT/scripts/build-webui.sh"
fi
[[ -f "$ROOT/backend/internal/webui/dist/index.html" ]] || { echo "console export missing; release binaries would be API-only" >&2; exit 1; }

LDFLAGS="-s -w -X main.version=${VERSION}"
for plat in $PLATFORMS; do
  os="${plat%/*}"; arch="${plat#*/}"
  stage="$OUT/stage/revati-${VERSION}-${os}-${arch}"
  mkdir -p "$stage"
  echo "== $plat =="
  (cd "$ROOT/backend" &&
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -tags postgres -ldflags "$LDFLAGS" -o "$stage/revati" ./cmd/revati &&
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" -o "$stage/action-gateway" ./cmd/action-gateway &&
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" -o "$stage/revati-agent" ./cmd/revati-agent &&
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" -o "$stage/revatictl" ./cmd/revatictl &&
    CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" -o "$stage/revati-mcp" ./cmd/revati-mcp)
  cp -R "$ROOT/backend/migrations" "$stage/migrations"
  cp "$ROOT/backend/openapi.yaml" "$stage/"
  for f in LICENSE NOTICE README.md; do [[ -f "$ROOT/$f" ]] && cp "$ROOT/$f" "$stage/"; done
  if [[ "$plat" == "linux/amd64" ]]; then
    cp "$stage/revati" "$stage/action-gateway" "$stage/revati-agent" "$stage/revatictl" "$stage/revati-mcp" "$OUT/image/"
  fi
  tar -C "$OUT/stage" -czf "$OUT/revati-${VERSION}-${os}-${arch}.tar.gz" "revati-${VERSION}-${os}-${arch}"
done
rm -rf "$OUT/stage"

(cd "$OUT" && if command -v sha256sum >/dev/null; then sha256sum ./*.tar.gz; else shasum -a 256 ./*.tar.gz; fi | sed 's#\./##' > SHA256SUMS)
echo
cat "$OUT/SHA256SUMS"
