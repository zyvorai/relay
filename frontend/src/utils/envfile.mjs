// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helper for the Settings "effective environment" panel: turn the
// revati's KEY=value text (GET /v1/settings/env) into rows. No React, no DOM.

/**
 * Parse env-file text into [{ key, value }]. Blank lines and `#` comments are
 * skipped, only the first `=` splits (values may contain `=`, e.g. URLs with
 * query strings), and lines without a key are ignored. Order is preserved.
 */
export function parseEnv(text) {
  const rows = [];
  for (const raw of String(text ?? '').split(/\r?\n/)) {
    const line = raw.trim();
    if (!line || line.startsWith('#')) continue;
    const eq = line.indexOf('=');
    if (eq <= 0) continue;
    rows.push({ key: line.slice(0, eq).trim(), value: line.slice(eq + 1).trim() });
  }
  return rows;
}
