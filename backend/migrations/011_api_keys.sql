BEGIN;
-- Service-account API keys. Only the SHA-256 hash of the secret is stored; the
-- secret itself is shown once at creation. id is the public part of the key.
CREATE TABLE IF NOT EXISTS relay_api_keys (
  id text PRIMARY KEY,
  tenant_id text NOT NULL,
  name text NOT NULL,
  role text NOT NULL,
  secret_hash text NOT NULL,
  created_by text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz,
  expires_at timestamptz,
  revoked_at timestamptz
);
CREATE INDEX IF NOT EXISTS relay_api_keys_tenant_idx ON relay_api_keys(tenant_id, created_at DESC);
COMMIT;
