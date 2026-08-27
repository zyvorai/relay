BEGIN;
CREATE TABLE IF NOT EXISTS relay_settings (
  tenant_id text PRIMARY KEY,
  body jsonb NOT NULL DEFAULT '{}'::jsonb,
  updated_at timestamptz NOT NULL,
  updated_by text NOT NULL DEFAULT ''
);
COMMIT;
