// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the Insights panel. A rate that is null, or a distribution with n == 0, means
// "no data" and must read as such, never as 0% or 0s.

export function formatDuration(seconds, n = 1) {
  if (!n || seconds === null || seconds === undefined || Number.isNaN(seconds)) return 'no data';
  const s = Math.round(seconds);
  if (s < 60) return `${s}s`;
  const m = Math.floor(s / 60);
  if (m < 60) return `${m}m ${s % 60 ? `${s % 60}s` : ''}`.trim();
  const h = Math.floor(m / 60);
  if (h < 48) return `${h}h ${m % 60 ? `${m % 60}m` : ''}`.trim();
  const d = Math.floor(h / 24);
  return `${d}d ${h % 24 ? `${h % 24}h` : ''}`.trim();
}

export function formatRate(rate) {
  if (rate === null || rate === undefined || Number.isNaN(rate)) return 'no data';
  return `${Math.round(rate * 100)}%`;
}

/** Headline cards for a report. */
export function insightCards(r) {
  if (!r) return [];
  return [
    { id: 'mtta', label: 'Time to acknowledge', value: formatDuration(r.mtta?.p50_seconds, r.mtta?.n), hint: r.mtta?.n ? `median of ${r.mtta.n}; slowest 1 in 10 took ${formatDuration(r.mtta.p90_seconds, r.mtta.n)}` : 'nobody has acknowledged yet' },
    { id: 'mttr', label: 'Time to verified', value: formatDuration(r.mttr?.p50_seconds, r.mttr?.n), hint: r.mttr?.n ? `median of ${r.mttr.n}; slowest 1 in 10 took ${formatDuration(r.mttr.p90_seconds, r.mttr.n)}` : 'nothing has been verified yet' },
    { id: 'ack', label: 'Acknowledged', value: formatRate(r.ack_rate), hint: 'of events that needed an acknowledgement' },
    { id: 'verify', label: 'Outcome proven', value: formatRate(r.verify_rate), hint: 'of finished actions' },
  ];
}

/** Largest daily count, at least 1, so bars can be scaled without dividing by zero. */
export function dailyMax(daily = []) {
  return Math.max(1, ...daily.map((d) => d.events || 0));
}
