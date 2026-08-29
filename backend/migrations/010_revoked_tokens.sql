BEGIN;
CREATE TABLE IF NOT EXISTS relay_revoked_tokens (
  jti text PRIMARY KEY,
  expires_at timestamptz NOT NULL
);
CREATE INDEX IF NOT EXISTS relay_revoked_tokens_expires_idx ON relay_revoked_tokens(expires_at);
COMMIT;
