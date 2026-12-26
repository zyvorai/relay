# Alertmanager and Grafana receivers

Revati accepts Prometheus Alertmanager and Grafana webhooks directly. No adapter process is needed
(`examples/alertmanager-webhook` still works but is no longer required).

## Alertmanager

1. Create an API key with the **operator** role in Settings → API keys.
2. Add a receiver:

```yaml
receivers:
  - name: revati
    webhook_configs:
      - url: https://revati.example.com/v1/ingest/alertmanager
        send_resolved: true
        http_config:
          authorization: {type: Bearer, credentials_file: /etc/alertmanager/revati-key}
route:
  receiver: revati
```

## Grafana

Contact points → New → Webhook. URL `https://revati.example.com/v1/ingest/grafana`, HTTP method POST,
Authorization header scheme `Bearer`, credentials = the API key. Grafana unified alerting only; the
legacy single-alert format is not supported.

## What an alert becomes

| Alert field | Event field |
|---|---|
| `labels.alertname` | `type` = `alert.<alertname>` (`alert.unknown` if missing) |
| `labels.severity` | `severity`: critical/page/p1/high → critical; warning/p2/medium → warning; info/none/low → info; **missing → critical**; anything else → warning |
| status `resolved` | severity **info** whatever the label says; `occurred_at` = `endsAt` |
| `fingerprint` (or a hash of the labels) | `correlation_id` = `<source>-<fingerprint>`, so firing and resolved group together |
| `annotations.summary` / `description` / `message` | `data.body` |
| labels, annotations, URLs, Grafana `values` | `data.*`; `instance`, `job`, `namespace`, `service`, `cluster`, `device`, `site` also become tags |

Match them with a normal policy: event type `alert.HighTemp`, or whatever your alert names are.

## Delivery guarantees

- The idempotency key is `<source>/<fingerprint>/<status>/<startsAt>`. Retrying a whole batch is safe.
  An alert that fires, resolves and fires again is a new event each episode.
- `200` means every alert was accepted, was already known, or was refused by its policy (for example
  its payload schema). Refusals are listed in `rejected` and are **not** retried, because retrying
  cannot fix them. Fix the policy or the alert.
- `503` means at least one alert could not be stored. Alertmanager and Grafana retry; duplicates are
  impossible by key.
- At most 500 alerts per request (`413` above that). Requests share the normal event rate limit.
- An unlabelled alert is critical on purpose: an alert with no severity should never be silently quiet.
