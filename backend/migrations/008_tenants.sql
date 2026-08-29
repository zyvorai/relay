BEGIN;
CREATE TABLE IF NOT EXISTS relay_tenants (
  id text PRIMARY KEY, name text NOT NULL, description text NOT NULL DEFAULT '',
  status text NOT NULL DEFAULT 'active', builtin boolean NOT NULL DEFAULT false,
  template_id text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL
);
COMMIT;
