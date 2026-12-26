# Insights and trace context

## Insights: `GET /v1/insights?days=7`

Response times and outcome rates for the last 1 to 90 days, computed from the events you already have.
Viewer role and up. It is rate limited to 60 requests per minute per tenant.

| Field | Meaning |
|---|---|
| `mtta` | Accepted → first acknowledgement, over events that were acknowledged. |
| `mttr` | Accepted → verified, over events that **ended verified**. It is not time-to-resolution of failures. |
| `ack_rate` | Acknowledged ÷ events whose policy **required** an acknowledgement. Others are left out. |
| `verify_rate` | Verified ÷ (verified + failed + compensated): of the finished actions, the share whose outcome was proven. |
| `by_state`, `by_type` (top 10), `daily` | Counts for the same window. |

Each distribution gives `n`, mean, p50, p90 and max in seconds, using nearest-rank percentiles. A rate is
`null` and a distribution has `n: 0` when there is no data: that means unknown, not zero or instant.

Limits, stated plainly: at most the newest 3000 events in the window are analysed (`truncated: true` says
so); MTTR uses the event's last update as the time it became verified; it is an operational summary, not a
contractual SLA report.

## Trace context

Revati propagates the W3C `traceparent` header so one trace follows an event end to end. It does **not**
export spans or speak OTLP; a collector or APM that understands `traceparent` joins Revati's calls to your
trace.

1. `POST /v1/events` and the Alertmanager/Grafana receivers read `traceparent`. A valid header is kept; a
   missing or invalid one is replaced by a fresh trace. The result is stored on the event as the tag
   `traceparent` and echoed in the response header.
2. Every outbound HTTP call made for that event carries a **child** `traceparent` (same trace id, new span
   id): the action gateway call (and its dry run), verification probes, and outbound webhooks.

So when a controller's gateway logs the trace id it received, you can find the Revati event that caused it,
and your own request that created the event shares the same id. The correlation id (`corr_…`) is still
Revati's own and is unrelated.

Not done: OTLP export of Revati's internal spans, and tracing of inbound webhooks you receive from Revati
beyond the header above. Prometheus metrics at `/metrics` remain the metrics surface.
