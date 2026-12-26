// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

export const terminalStates = new Set(['verified', 'failed', 'compensated']);
export function stateTone(state) {
  if (state === 'verified' || state === 'healthy' || state === 'accepted_by_provider') return 'green';
  if (state === 'failed' || state === 'dlq' || state === 'unhealthy') return 'red';
  if (state === 'escalated' || state === 'compensated') return 'lavender';
  if (state === 'notifying') return 'mistBlue';
  if (state === 'awaiting_ack' || state === 'degraded' || state === 'compensating') return 'amber';
  return 'blue';
}
export function progressForState(state) {
  const map = {
    accepted: 1,
    notifying: 2,
    awaiting_ack: 2,
    acknowledged: 3,
    action_pending: 3,
    action_executed: 4,
    verifying: 4,
    verified: 5,
    compensating: 4,
    compensated: 4,
    escalated: 2,
    failed: 1,
  };
  return map[state] || 1;
}
export function humanState(state = '') {
  return state.replaceAll('_', ' ').replace(/\b\w/g, (m) => m.toUpperCase());
}
export function pct(v) {
  return `${Number(v || 0).toFixed(v >= 99 ? 2 : 1)}%`;
}
export function ago(iso, now = Date.now()) {
  const t = new Date(iso).getTime();
  if (!Number.isFinite(t)) return '—';
  const s = Math.max(0, Math.floor((now - t) / 1000));
  if (s < 60) return `${s}s ago`;
  if (s < 3600) return `${Math.floor(s / 60)}m ago`;
  if (s < 86400) return `${Math.floor(s / 3600)}h ago`;
  return `${Math.floor(s / 86400)}d ago`;
}
/** Demo integrity: penalize DLQ and reward verified share of accepted. */
export function integrityScore(d) {
  const accepted = Number(d?.accepted_events || 0);
  const verified = Number(d?.verified_actions || 0);
  const dlq = Number(d?.dlq || 0);
  const base = Math.max(0, 100 - dlq * 2);
  if (accepted <= 0) return base;
  const share = Math.min(1, verified / accepted);
  return Math.max(0, Math.min(100, base * (0.85 + 0.15 * share)));
}
export function filterEvents(events = [], filter = 'all', q = '') {
  const query = String(q || '')
    .trim()
    .toLowerCase();
  return events.filter((e) => {
    if (filter === 'critical' && e.severity !== 'critical') return false;
    if (filter === 'attention' && !['awaiting_ack', 'escalated', 'failed', 'compensating', 'compensated'].includes(e.state)) return false;
    if (filter !== 'all' && filter !== 'critical' && filter !== 'attention' && e.state !== filter) return false;
    if (!query) return true;
    const hay = [e.id, e.type, e.source, e.policy_id, e.state, e.severity].join(' ').toLowerCase();
    return hay.includes(query);
  });
}

/**
 * Collapse /readyz and the live-stream state into one indicator.
 * ready: { status: 'ready' | 'unready' | 'unknown', error? }, live: 'live' | other.
 */
export function healthStatus(ready, live) {
  const status = ready?.status;
  if (status === 'unready') return { tone: 'red', label: 'Unavailable', detail: ready?.error || 'The Revati API is not ready.' };
  if (status !== 'ready') return { tone: 'amber', label: 'Checking', detail: 'Waiting for the Revati API.' };
  if (live !== 'live') return { tone: 'amber', label: 'Polling', detail: 'API ready; live stream is not connected, polling instead.' };
  return { tone: 'green', label: 'Live', detail: 'API ready and live stream connected.' };
}
