BEGIN;
-- Grouping of repeated events per policy. Silences and inhibition rules are stored as documents in
-- relay_oncall (kinds silence and inhibit), so they need no table of their own.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS group_by jsonb;
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS group_window_seconds integer NOT NULL DEFAULT 0;
COMMIT;
