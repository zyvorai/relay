// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the policy form's optional "payload schema" field.
// No React, no DOM — unit tested in tests/policyschema.test.mjs.

/** Pretty text for the editor; empty when the policy has no schema. */
export function schemaToText(schema) {
  return schema && typeof schema === 'object' && Object.keys(schema).length ? JSON.stringify(schema, null, 2) : '';
}

/**
 * Parse the editor text. Blank means "no schema" ({ schema: undefined }, which
 * clears it on save). Otherwise returns { schema } or { error } — the server
 * does the real validation and rejects keywords it does not enforce.
 */
export function parseSchemaText(text) {
  const t = String(text ?? '').trim();
  if (!t) return { schema: undefined };
  let v;
  try {
    v = JSON.parse(t);
  } catch (e) {
    return { error: `Not valid JSON: ${e.message}` };
  }
  if (v === null || typeof v !== 'object' || Array.isArray(v)) {
    return { error: 'A schema must be a JSON object, for example {"type":"object","required":["zone"]}.' };
  }
  return { schema: v };
}
