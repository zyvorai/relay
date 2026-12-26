# Edge via Nodra

[Nodra](https://github.com/zyvorai/nodra) is Zyvor’s open edge runtime (MQTT/HTTP ingress, offline WAL, twins, fleet console). Revati does **not** speak MQTT — Nodra does that at the site and forwards matched cloud routes into Revati **Accept**.

```text
edge MQTT/HTTP → nodrad → nodra-server → nodra-revati-bridge → POST /v1/events
```

## How to wire

1. Run `nodra-revati-bridge` with `REVATI_BASE_URL` + `REVATI_AUTH_TOKEN` (or `GATEWAY_BASE_URL` for relay-pubsub).
2. Create a Nodra cloud route whose `target_url` is `http://<bridge>:8095/v1/nodra/delivery`.
3. Publish on the edge topic; Nodra retries/DLQ until Accept returns 2xx.

Field mapping and env tables: [Nodra docs/REVATI.md](https://github.com/zyvorai/nodra/blob/main/docs/REVATI.md).

Stamp farm context (`site_id`, `zone_id`, `device_id`, …) either in the Nodra payload (copied into Accept `data`) or via relay-edge when that path is used instead.

## Act / verify

Point `REVATI_ACTION_TARGETS` and `data.verification_probe.url` at Nodra local HTTP or twin endpoints when you need Act→edge and Verify. The v1 bridge covers **Accept ingest only**.
