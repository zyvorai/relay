BEGIN;
-- Seconds after an action executes by which its outcome must be verified; 0 = no deadline.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS verify_deadline_seconds integer NOT NULL DEFAULT 0;
COMMIT;
