export const terminalStates = new Set(['verified', 'failed']);
export function stateTone(state) {
  if (state === 'verified' || state === 'healthy' || state === 'accepted_by_provider') return 'green';
  if (state === 'failed' || state === 'dlq' || state === 'unhealthy') return 'red';
  if (state === 'escalated' || state === 'awaiting_ack' || state === 'degraded') return 'amber';
  return 'blue';
}
export function progressForState(state) {
  const map = {accepted: 1, notifying: 2, awaiting_ack: 2, acknowledged: 3, action_pending: 3, action_executed: 4, verifying: 4, verified: 5, escalated: 2, failed: 1};
  return map[state] || 1;
}
export function humanState(state='') { return state.replaceAll('_', ' ').replace(/\b\w/g, m => m.toUpperCase()); }
export function pct(v) { return `${Number(v || 0).toFixed(v >= 99 ? 2 : 1)}%`; }
export function ago(iso, now=Date.now()) {
  const t = new Date(iso).getTime(); if (!Number.isFinite(t)) return '—';
  const s = Math.max(0, Math.floor((now-t)/1000));
  if (s < 60) return `${s}s ago`; if (s < 3600) return `${Math.floor(s/60)}m ago`; if (s < 86400) return `${Math.floor(s/3600)}h ago`; return `${Math.floor(s/86400)}d ago`;
}
