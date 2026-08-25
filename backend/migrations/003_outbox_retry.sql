-- Outbox publish retry: attempts + next_attempt_at (jobs.run_at equivalent for outbox).
BEGIN;
ALTER TABLE relay_outbox ADD COLUMN IF NOT EXISTS attempts INT NOT NULL DEFAULT 0;
ALTER TABLE relay_outbox ADD COLUMN IF NOT EXISTS next_attempt_at TIMESTAMPTZ;
ALTER TABLE relay_outbox ADD COLUMN IF NOT EXISTS last_error TEXT;
CREATE INDEX IF NOT EXISTS relay_outbox_due_idx ON relay_outbox(status, next_attempt_at, created_at)
  WHERE status = 'pending';
COMMIT;
