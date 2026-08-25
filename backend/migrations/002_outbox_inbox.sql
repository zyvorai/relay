-- Outbox + inbox for transactional publish and consumer dedupe.
BEGIN;
CREATE TABLE IF NOT EXISTS relay_outbox (
  tenant_id text NOT NULL,
  id text NOT NULL,
  event_id text NOT NULL,
  topic text NOT NULL,
  payload jsonb NOT NULL DEFAULT '{}'::jsonb,
  attributes jsonb NOT NULL DEFAULT '{}'::jsonb,
  status text NOT NULL DEFAULT 'pending',
  created_at timestamptz NOT NULL,
  published_at timestamptz,
  PRIMARY KEY (tenant_id, id)
);
CREATE INDEX IF NOT EXISTS relay_outbox_pending_idx ON relay_outbox(status, created_at) WHERE status = 'pending';

CREATE TABLE IF NOT EXISTS relay_inbox (
  tenant_id text NOT NULL,
  consumer text NOT NULL,
  message_key text NOT NULL,
  event_id text NOT NULL DEFAULT '',
  received_at timestamptz NOT NULL,
  PRIMARY KEY (tenant_id, consumer, message_key)
);
COMMIT;
