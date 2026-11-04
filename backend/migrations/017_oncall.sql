BEGIN;
-- On-call configuration: contacts, teams, schedules and schedule overrides, one JSON document each.
-- kind is contact, team, schedule or override; the document carries the typed fields.
CREATE TABLE IF NOT EXISTS relay_oncall (
  tenant_id text NOT NULL,
  kind text NOT NULL,
  id text NOT NULL,
  doc jsonb NOT NULL,
  updated_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, kind, id)
);
-- Policies can name who to notify (contacts, teams, schedules) instead of a recipient in the event.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS initial_targets jsonb;
COMMIT;
