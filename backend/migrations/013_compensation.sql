BEGIN;
-- Compensation (rollback) for failed verification. A policy may name a command to run
-- when an executed action fails verification; the rollback is recorded as its own
-- action row that points back at the forward action.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS compensation jsonb;
ALTER TABLE relay_actions ADD COLUMN IF NOT EXISTS kind text NOT NULL DEFAULT '';
ALTER TABLE relay_actions ADD COLUMN IF NOT EXISTS compensates_action_id text NOT NULL DEFAULT '';
COMMIT;
