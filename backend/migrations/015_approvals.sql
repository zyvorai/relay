BEGIN;
-- Approval tier of a policy: '' (legacy: require_approval decides), none, single, dual or auto.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS approval text NOT NULL DEFAULT '';
-- One row per person who approved an event's action. A second distinct approver is what
-- unlocks a dual-approval action; the primary key stops anyone approving twice.
CREATE TABLE IF NOT EXISTS relay_approvals (
  tenant_id text NOT NULL,
  event_id text NOT NULL,
  actor text NOT NULL,
  note text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (tenant_id, event_id, actor)
);
COMMIT;
