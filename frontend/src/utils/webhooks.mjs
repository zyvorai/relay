// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for Settings → Webhooks. No React, no DOM; unit tested in tests/webhooks.test.mjs.
// The checks mirror the server's (the server is the authority and re-validates everything).

/** Group topics by their prefix: event.accepted + event.failed -> { event: [...] }. */
export function groupTopics(topics = []) {
  const groups = [];
  for (const t of topics) {
    const g = t.split('.')[0];
    let row = groups.find((x) => x.group === g);
    if (!row) groups.push((row = { group: g, topics: [] }));
    row.topics.push(t);
  }
  return groups;
}

/** Validate the create/edit form and build the request body. Returns { error } or { body }. */
export function buildWebhookBody({ name, url, events, enabled = true }) {
  const n = String(name || '').trim();
  if (!n) return { error: 'Give the endpoint a name.' };
  let u;
  try {
    u = new URL(String(url || '').trim());
  } catch {
    return { error: 'Enter the full URL, starting with https:// (or http:// for a receiver on your own network).' };
  }
  if (u.protocol !== 'https:' && u.protocol !== 'http:') return { error: 'The URL must start with https:// or http://.' };
  if (u.username || u.password) return { error: 'Do not put a username or password in the URL. Revati signs every request instead.' };
  const ev = [...new Set(events || [])];
  if (ev.length === 0) return { error: 'Choose at least one thing to be told about.' };
  return { body: { name: n, url: u.toString(), events: ev, enabled: !!enabled } };
}

/** green = delivered, amber = still trying or waiting, red = gave up. */
export function deliveryTone(status) {
  if (status === 'delivered') return 'green';
  if (status === 'failed') return 'red';
  if (status === 'retrying' || status === 'pending') return 'amber';
  return 'muted';
}

export function deliveryLabel(d) {
  const tries = d.attempts > 1 ? ` after ${d.attempts} tries` : '';
  switch (d.status) {
    case 'delivered':
      return `Delivered${tries}`;
    case 'failed':
      return `Failed${tries}`;
    case 'retrying':
      return `Retrying (${d.attempts} so far)`;
    default:
      return 'Waiting to send';
  }
}

/** Counts for the one-line summary above the delivery list. */
export function summarizeDeliveries(ds = []) {
  const out = { delivered: 0, failed: 0, waiting: 0 };
  for (const d of ds) {
    if (d.status === 'delivered') out.delivered++;
    else if (d.status === 'failed') out.failed++;
    else out.waiting++;
  }
  return out;
}
