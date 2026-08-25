BEGIN;
ALTER TABLE relay_policies
  ADD COLUMN IF NOT EXISTS decision_backend text NOT NULL DEFAULT 'native';
COMMIT;
