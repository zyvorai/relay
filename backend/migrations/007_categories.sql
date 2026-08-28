BEGIN;
CREATE TABLE IF NOT EXISTS relay_categories (
  tenant_id text NOT NULL, id text NOT NULL, name text NOT NULL, description text NOT NULL DEFAULT '',
  icon text NOT NULL DEFAULT '', tone text NOT NULL DEFAULT '',
  policy_template jsonb NOT NULL DEFAULT '{}'::jsonb,
  action_target_key text NOT NULL DEFAULT '', action_target_url_placeholder text NOT NULL DEFAULT '',
  relay_edge_family text NOT NULL DEFAULT '', builtin boolean NOT NULL DEFAULT false,
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id)
);
COMMIT;
