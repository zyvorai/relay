BEGIN;
-- Optional JSON-schema subset that event payloads (data) must satisfy for events
-- matched by this policy. NULL means no validation. See internal/jsonschema.
ALTER TABLE relay_policies ADD COLUMN IF NOT EXISTS payload_schema jsonb;
COMMIT;
