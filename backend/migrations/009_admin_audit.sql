BEGIN;
CREATE TABLE IF NOT EXISTS relay_admin_audit (
  seq bigserial PRIMARY KEY,
  tenant_id text NOT NULL DEFAULT '',
  actor text NOT NULL,
  action text NOT NULL,
  target text NOT NULL DEFAULT '',
  at timestamptz NOT NULL,
  details jsonb NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX IF NOT EXISTS relay_admin_audit_tenant_idx ON relay_admin_audit(tenant_id, at DESC);
COMMIT;
