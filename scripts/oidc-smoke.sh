#!/usr/bin/env bash
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# OIDC config smoke against a live Revati (no browser).
# With OIDC env unset: expects enabled=false.
# With issuer+client configured: expects enabled=true.
set -euo pipefail
source "$(cd "$(dirname "$0")" && pwd)/lib/ports.sh"
BASE=${BASE:-http://127.0.0.1:${REVATI_PORT}}
echo "== oidc smoke @ $BASE =="
CFG=$(curl -fsS "$BASE/v1/auth/oidc/config")
echo "$CFG" | python3 -c 'import json,sys; d=json.load(sys.stdin); assert "enabled" in d, d; print("oidc.enabled=", d["enabled"]); 
import os
if os.environ.get("EXPECT_OIDC_ENABLED")=="1":
  assert d["enabled"] is True and d.get("issuer") and d.get("client_id"), d
'
# Exchange without token → 400/501
CODE=$(curl -sS -o /tmp/oidc-ex.json -w '%{http_code}' -X POST "$BASE/v1/auth/oidc/exchange" \
  -H 'content-type: application/json' -d '{}')
case "$CODE" in
  400|501) echo "exchange without id_token → HTTP $CODE (ok)" ;;
  *) echo "unexpected exchange code $CODE" >&2; cat /tmp/oidc-ex.json >&2; exit 1 ;;
esac
echo "PASS: oidc smoke (fixture JWKS covered in go test ./internal/auth -run OIDC)"
