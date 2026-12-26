// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the Settings → API keys panel. No React, no DOM — unit
// tested in tests/apikeys.test.mjs.

export const KEY_ROLES = [
  { id: 'viewer', label: 'Viewer', help: 'Read events, policies and the dashboard.' },
  { id: 'agent', label: 'Agent', help: 'For AI agents and scripts that propose work. Can read and send events; can never approve, run an action or change settings.' },
  { id: 'operator', label: 'Operator', help: 'Send events, acknowledge and verify. Typical for sensor gateways.' },
  { id: 'admin', label: 'Admin', help: 'Everything an admin can do except manage API keys.' },
];

export const KEY_EXPIRIES = [
  { days: 0, label: 'Never' },
  { days: 30, label: '30 days' },
  { days: 90, label: '90 days' },
  { days: 365, label: '1 year' },
];

const ts = (iso) => {
  const t = Date.parse(iso || '');
  return Number.isNaN(t) ? null : t;
};

/** 'active' | 'revoked' | 'expired' — revoked wins over expired. */
export function keyStatus(key, now = Date.now()) {
  if (key?.revoked_at) return 'revoked';
  const exp = ts(key?.expires_at);
  if (exp !== null && exp <= now) return 'expired';
  return 'active';
}

/** How many keys can still authenticate. */
export function activeKeyCount(keys = [], now = Date.now()) {
  return keys.filter((k) => keyStatus(k, now) === 'active').length;
}

/** Short relative time: 'never', 'just now', '5m ago', '3h ago', '2d ago', 'in 12d'. */
export function relativeWhen(iso, now = Date.now(), { never = 'never' } = {}) {
  const t = ts(iso);
  if (t === null) return never;
  const diff = Math.round((t - now) / 1000);
  const abs = Math.abs(diff);
  if (abs < 60) return 'just now';
  const unit = abs < 3600 ? [60, 'm'] : abs < 86400 ? [3600, 'h'] : [86400, 'd'];
  const n = Math.floor(abs / unit[0]);
  return diff < 0 ? `${n}${unit[1]} ago` : `in ${n}${unit[1]}`;
}

/** Request body for POST /v1/api-keys, or an error message when the form is not valid. */
export function buildCreateBody({ name, role, days }) {
  const trimmed = String(name ?? '').trim();
  if (!trimmed) return { error: 'Give the key a name so you can recognise it later.' };
  if (trimmed.length > 64) return { error: 'Name must be 64 characters or fewer.' };
  if (!KEY_ROLES.some((r) => r.id === role)) return { error: 'Choose a role.' };
  return { body: { name: trimmed, role, expires_in_days: Number(days) || 0 } };
}
