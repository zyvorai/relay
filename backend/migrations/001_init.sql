BEGIN;
CREATE TABLE IF NOT EXISTS relay_events (
  tenant_id text NOT NULL, id text NOT NULL, type text NOT NULL, source text NOT NULL, severity text NOT NULL,
  state text NOT NULL, correlation_id text, idempotency_key text NOT NULL, data jsonb NOT NULL DEFAULT '{}'::jsonb,
  occurred_at timestamptz NOT NULL, accepted_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  policy_id text, tags jsonb NOT NULL DEFAULT '{}'::jsonb,
  PRIMARY KEY (tenant_id,id), UNIQUE (tenant_id,idempotency_key)
);
CREATE INDEX IF NOT EXISTS relay_events_recent_idx ON relay_events(tenant_id,accepted_at DESC);
CREATE INDEX IF NOT EXISTS relay_events_state_idx ON relay_events(tenant_id,state);

CREATE TABLE IF NOT EXISTS relay_audit (
  seq bigserial PRIMARY KEY, tenant_id text NOT NULL, event_id text NOT NULL, at timestamptz NOT NULL,
  kind text NOT NULL, state text NOT NULL, actor text NOT NULL DEFAULT '', message text NOT NULL DEFAULT '', details jsonb NOT NULL DEFAULT '{}'::jsonb
);
CREATE INDEX IF NOT EXISTS relay_audit_event_idx ON relay_audit(tenant_id,event_id,seq);

CREATE TABLE IF NOT EXISTS relay_acks (
  tenant_id text NOT NULL, event_id text NOT NULL, id text NOT NULL, actor text NOT NULL, decision text NOT NULL,
  note text NOT NULL DEFAULT '', created_at timestamptz NOT NULL, PRIMARY KEY(tenant_id,event_id), UNIQUE(tenant_id,id)
);

CREATE TABLE IF NOT EXISTS relay_notifications (
  tenant_id text NOT NULL, id text NOT NULL, event_id text NOT NULL, channel text NOT NULL, recipient text NOT NULL,
  template text NOT NULL, variables jsonb NOT NULL DEFAULT '{}'::jsonb, idempotency_key text NOT NULL, attempt int NOT NULL,
  state text NOT NULL, provider text NOT NULL, provider_id text NOT NULL DEFAULT '', error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,idempotency_key)
);
CREATE INDEX IF NOT EXISTS relay_notifications_event_idx ON relay_notifications(tenant_id,event_id,created_at);

CREATE TABLE IF NOT EXISTS relay_actions (
  tenant_id text NOT NULL, id text NOT NULL, event_id text NOT NULL, target text NOT NULL, command text NOT NULL,
  idempotency_key text NOT NULL, payload jsonb NOT NULL DEFAULT '{}'::jsonb, state text NOT NULL,
  provider_id text NOT NULL DEFAULT '', error text NOT NULL DEFAULT '', created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id), UNIQUE(tenant_id,idempotency_key)
);
CREATE INDEX IF NOT EXISTS relay_actions_event_idx ON relay_actions(tenant_id,event_id,created_at);

CREATE TABLE IF NOT EXISTS relay_verifications (
  tenant_id text NOT NULL, id text NOT NULL, event_id text NOT NULL, action_id text NOT NULL, verifier text NOT NULL,
  state text NOT NULL, evidence jsonb NOT NULL DEFAULT '{}'::jsonb, observed_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id)
);
CREATE INDEX IF NOT EXISTS relay_verifications_event_idx ON relay_verifications(tenant_id,event_id,observed_at);

CREATE TABLE IF NOT EXISTS relay_policies (
  tenant_id text NOT NULL, id text NOT NULL, name text NOT NULL, description text NOT NULL DEFAULT '',
  event_types jsonb NOT NULL DEFAULT '[]'::jsonb, severities jsonb NOT NULL DEFAULT '[]'::jsonb,
  initial_channels jsonb NOT NULL DEFAULT '[]'::jsonb, ack_required boolean NOT NULL DEFAULT false,
  ack_timeout_seconds int NOT NULL DEFAULT 300, escalations jsonb NOT NULL DEFAULT '[]'::jsonb,
  require_approval boolean NOT NULL DEFAULT false, verify_action boolean NOT NULL DEFAULT false,
  verification_ttl_seconds int NOT NULL DEFAULT 300, max_attempts int NOT NULL DEFAULT 5, enabled boolean NOT NULL DEFAULT true,
  labels jsonb NOT NULL DEFAULT '{}'::jsonb, created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL,
  PRIMARY KEY(tenant_id,id)
);

CREATE TABLE IF NOT EXISTS relay_jobs (
  tenant_id text NOT NULL, id text NOT NULL, event_id text NOT NULL, kind text NOT NULL, run_at timestamptz NOT NULL,
  attempts int NOT NULL DEFAULT 0, max_attempts int NOT NULL DEFAULT 5, status text NOT NULL DEFAULT 'pending',
  lease_until timestamptz, payload jsonb NOT NULL DEFAULT '{}'::jsonb, last_error text NOT NULL DEFAULT '',
  created_at timestamptz NOT NULL, updated_at timestamptz NOT NULL, PRIMARY KEY(tenant_id,id)
);
CREATE INDEX IF NOT EXISTS relay_jobs_due_idx ON relay_jobs(status,run_at) WHERE status IN ('pending','retry','leased');

CREATE TABLE IF NOT EXISTS relay_counters (
  tenant_id text NOT NULL, name text NOT NULL, value bigint NOT NULL DEFAULT 0, PRIMARY KEY(tenant_id,name)
);
COMMIT;
