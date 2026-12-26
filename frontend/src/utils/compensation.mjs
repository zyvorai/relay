// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the policy form's optional "rollback" (compensation) fields.
// No React, no DOM — unit tested in tests/compensation.test.mjs.

const MAX = 200;

/** Form field values for an existing policy's compensation. */
export function compensationFields(c) {
  return {
    command: c?.command || '',
    target: c?.target || '',
    payloadText: c?.payload && Object.keys(c.payload).length ? JSON.stringify(c.payload, null, 2) : '',
  };
}

/**
 * Turn the three form fields into the policy's `compensation` value.
 * All blank means "no rollback" ({ compensation: undefined }, which clears it on save).
 * Otherwise returns { compensation } or { error }.
 */
export function buildCompensation({ command, target, payloadText }) {
  const cmd = String(command ?? '').trim();
  const tgt = String(target ?? '').trim();
  const raw = String(payloadText ?? '').trim();
  if (!cmd && !tgt && !raw) return { compensation: undefined };
  if (!cmd) return { error: 'A rollback needs a command, for example "irrigation.stop". Clear the other rollback fields to disable it.' };
  if (cmd.length > MAX || tgt.length > MAX) return { error: `Rollback command and target must be ${MAX} characters or fewer.` };
  let payload;
  if (raw) {
    try {
      payload = JSON.parse(raw);
    } catch (e) {
      return { error: `Rollback payload is not valid JSON: ${e.message}` };
    }
    if (payload === null || typeof payload !== 'object' || Array.isArray(payload)) {
      return { error: 'Rollback payload must be a JSON object, for example {"zone":"A4"}.' };
    }
  }
  return { compensation: { command: cmd, ...(tgt ? { target: tgt } : {}), ...(payload ? { payload } : {}) } };
}
