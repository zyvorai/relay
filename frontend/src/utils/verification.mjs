// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the policy form's verification deadline field.
// No React, no DOM — unit tested in tests/verification.test.mjs.

export const MIN_DEADLINE_SECONDS = 5;
export const MAX_DEADLINE_SECONDS = 7 * 24 * 3600;

/** Blank or 0 means no deadline. Otherwise a whole number of seconds in range. */
export function parseDeadlineSeconds(text) {
  const t = String(text ?? '').trim();
  if (t === '' || t === '0') return { seconds: 0 };
  if (!/^\d+$/.test(t)) return { error: 'Verification deadline must be a whole number of seconds (or 0 for none).' };
  const n = Number(t);
  if (n < MIN_DEADLINE_SECONDS || n > MAX_DEADLINE_SECONDS) {
    return { error: `Verification deadline must be 0 (none) or between ${MIN_DEADLINE_SECONDS} and ${MAX_DEADLINE_SECONDS} seconds.` };
  }
  return { seconds: n };
}

/** Short human form for a card: 45 → "45s", 90 → "1m 30s", 3600 → "1h", 0 → "". */
export function describeDeadline(seconds) {
  const s = Number(seconds) || 0;
  if (s <= 0) return '';
  const parts = [];
  const d = Math.floor(s / 86400);
  const h = Math.floor((s % 86400) / 3600);
  const m = Math.floor((s % 3600) / 60);
  const sec = s % 60;
  if (d) parts.push(`${d}d`);
  if (h) parts.push(`${h}h`);
  if (m) parts.push(`${m}m`);
  if (sec) parts.push(`${sec}s`);
  return parts.join(' ');
}
