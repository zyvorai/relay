// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the Events / DLQ / Actions screens: filtering, sorting,
// export and selection. No React, no DOM — unit tested in tests/events.test.mjs.

export const SEVERITIES = ['critical', 'high', 'medium', 'info'];
const SEVERITY_RANK = { critical: 0, high: 1, medium: 2, info: 3 };

export const SORTS = [
  ['newest', 'Newest'],
  ['oldest', 'Oldest'],
  ['severity', 'Severity'],
];

const stamp = (e) => Date.parse(e?.accepted_at || e?.occurred_at || '') || 0;

/** Narrow events by severity ('all' keeps everything). */
export function filterBySeverity(events = [], severity = 'all') {
  if (!severity || severity === 'all') return events;
  return events.filter((e) => e.severity === severity);
}

/** Stable sort; never mutates the input. Unknown severities sort last. */
export function sortEvents(events = [], sort = 'newest') {
  const list = events.map((e, i) => [e, i]);
  const rank = (e) => SEVERITY_RANK[e.severity] ?? 99;
  list.sort(([a, ai], [b, bi]) => {
    let d = 0;
    if (sort === 'oldest') d = stamp(a) - stamp(b);
    else if (sort === 'severity') d = rank(a) - rank(b) || stamp(b) - stamp(a);
    else d = stamp(b) - stamp(a);
    return d || ai - bi;
  });
  return list.map(([e]) => e);
}

const CSV_COLUMNS = ['id', 'type', 'source', 'severity', 'state', 'occurred_at', 'accepted_at', 'correlation_id', 'idempotency_key'];

/** Escape one CSV cell (RFC 4180) and neutralise spreadsheet formula injection. */
export function csvCell(value) {
  let s = value == null ? '' : String(value);
  if (/^[=+\-@\t\r]/.test(s)) s = `'${s}`;
  return /[",\n\r]/.test(s) ? `"${s.replaceAll('"', '""')}"` : s;
}

export function eventsToCsv(events = []) {
  const rows = [CSV_COLUMNS.join(',')];
  for (const e of events) rows.push(CSV_COLUMNS.map((c) => csvCell(e?.[c])).join(','));
  return `${rows.join('\n')}\n`;
}

export function eventsToJson(events = []) {
  return `${JSON.stringify(events, null, 2)}\n`;
}

/** e.g. revati-events-20261102-143005.csv (UTC). */
export function exportFilename(prefix, ext, now = new Date()) {
  const p = (n) => String(n).padStart(2, '0');
  const d = `${now.getUTCFullYear()}${p(now.getUTCMonth() + 1)}${p(now.getUTCDate())}`;
  const t = `${p(now.getUTCHours())}${p(now.getUTCMinutes())}${p(now.getUTCSeconds())}`;
  return `${prefix}-${d}-${t}.${ext}`;
}

/** Move a highlighted row by delta, clamped to [0, count-1]; -1 when empty. */
export function moveIndex(current, count, delta) {
  if (!count) return -1;
  if (current < 0) return delta >= 0 ? 0 : count - 1;
  return Math.min(count - 1, Math.max(0, current + delta));
}

/** Toggle membership of id in a Set-like array, returning a new array. */
export function toggleId(selected = [], id) {
  return selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id];
}

/** 'none' | 'some' | 'all' for a header checkbox. */
export function selectionState(selected = [], ids = []) {
  if (!ids.length) return 'none';
  const n = ids.filter((id) => selected.includes(id)).length;
  return n === 0 ? 'none' : n === ids.length ? 'all' : 'some';
}

/** Select-all toggles: if everything is selected, clear it; otherwise select all. */
export function toggleAll(selected = [], ids = []) {
  return selectionState(selected, ids) === 'all' ? [] : [...ids];
}

/** Drop selections that no longer exist (e.g. after a refresh). */
export function pruneSelection(selected = [], ids = []) {
  const live = new Set(ids);
  return selected.filter((id) => live.has(id));
}

/** Case-insensitive search across the useful fields of DLQ jobs. */
export function filterDlq(items = [], q = '') {
  const needle = String(q || '').trim().toLowerCase();
  if (!needle) return items;
  return items.filter((j) =>
    [j.id, j.kind, j.event_id, j.last_error, j.error, j.state]
      .filter(Boolean)
      .some((v) => String(v).toLowerCase().includes(needle)),
  );
}

/** Counts per state, e.g. for the Actions screen header. */
export function countByState(items = []) {
  const out = {};
  for (const it of items) out[it.state || 'unknown'] = (out[it.state || 'unknown'] || 0) + 1;
  return out;
}

/** Actions the operator can still verify (not yet terminal). */
export function isVerifiableAction(a) {
  // A rollback is the system's own correction; there is nothing for an operator to verify on it.
  return !!a && a.kind !== 'compensation' && !['verified', 'failed', 'cancelled', 'rolled_back', 'rolling_back'].includes(a.state);
}

/** Case-insensitive tenant search over id, name and description. */
export function filterTenants(tenants = [], q = '') {
  const needle = String(q || '').trim().toLowerCase();
  if (!needle) return tenants;
  return tenants.filter((t) => [t.id, t.name, t.description].filter(Boolean).some((v) => String(v).toLowerCase().includes(needle)));
}

/**
 * An action's own state stays `executed` after verification; the outcome lives
 * on its event. Show `verified` once the event is verified (unless the action
 * already failed), otherwise fall back to the action state.
 */
export function effectiveActionState(action, eventState) {
  if (!action) return 'unknown';
  // A rollback is its own action: show its own state. Only the action it undoes is "rolled back".
  if (action.kind !== 'compensation') {
    if (eventState === 'compensated') return 'rolled_back';
    if (eventState === 'compensating') return 'rolling_back';
  }
  if (eventState === 'verified' && action.state !== 'failed') return 'verified';
  return action.state || 'unknown';
}

/** 'Rollback' for compensation actions, '' for forward actions. */
export function actionKindLabel(action) {
  return action?.kind === 'compensation' ? 'Rollback' : '';
}
