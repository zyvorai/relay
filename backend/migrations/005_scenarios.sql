BEGIN;
CREATE TABLE IF NOT EXISTS relay_scenarios (
  tenant_id text NOT NULL, id text NOT NULL, label text NOT NULL, description text NOT NULL DEFAULT '',
  tag text NOT NULL DEFAULT '', type text NOT NULL, severity text NOT NULL DEFAULT 'info',
  source text NOT NULL DEFAULT '', sample_data jsonb NOT NULL DEFAULT '{}'::jsonb,
  policy_id text NOT NULL DEFAULT '', enabled boolean NOT NULL DEFAULT true,
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id)
);
COMMIT;
