#!/usr/bin/env bash
# Alertmanager (or Grafana) sends alerts straight to Revati, which keeps paging until
# someone acknowledges.
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
source "$(dirname "$0")/lib.sh"

alert='{"version":"4","status":"firing","alerts":[{"status":"firing",
 "labels":{"alertname":"HighTemp","severity":"critical","instance":"rack-3"},
 "annotations":{"summary":"Rack 3 is at 41 C"},
 "startsAt":"2026-01-01T00:00:00Z","fingerprint":"'$RUN'"}]}'

say "Alertmanager posts its webhook"
api POST /v1/ingest/alertmanager "$alert" | cut -c1-200
say "It retries the same batch"
api POST /v1/ingest/alertmanager "$alert" | cut -c1-200
id=$(api GET "/v1/events?limit=100" | json 'next(e["id"] for e in d["items"] if e["type"]=="alert.HighTemp" and e["correlation_id"].endswith("'$RUN'"))')
say "A person acknowledges"
api POST "/v1/events/$id/ack" '{"decision":"acknowledge"}' >/dev/null
api GET "/v1/events/$id" | json '"state: %s" % d.get("event",d)["state"]'
