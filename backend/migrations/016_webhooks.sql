BEGIN;
-- Outbound webhook subscriptions. The signing secret is stored as given because Revati must
-- compute an HMAC with it on every delivery; it is never returned after creation or rotation.
CREATE TABLE IF NOT EXISTS relay_webhooks (
  tenant_id text NOT NULL,
  id text NOT NULL,
  name text NOT NULL,
  url text NOT NULL,
  secret text NOT NULL,
  events text[] NOT NULL DEFAULT '{}',
  enabled boolean NOT NULL DEFAULT true,
  created_by text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, id)
);
-- One row per message and endpoint, updated on every attempt. id is the webhook-id header.
CREATE TABLE IF NOT EXISTS relay_webhook_deliveries (
  tenant_id text NOT NULL,
  id text NOT NULL,
  webhook_id text NOT NULL,
  event_id text NOT NULL DEFAULT '',
  topic text NOT NULL,
  status text NOT NULL,
  attempts int NOT NULL DEFAULT 0,
  http_status int NOT NULL DEFAULT 0,
  response text NOT NULL DEFAULT '',
  last_error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL,
  updated_at timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS relay_webhook_deliveries_hook_idx ON relay_webhook_deliveries(tenant_id, webhook_id, created_at DESC);
COMMIT;
