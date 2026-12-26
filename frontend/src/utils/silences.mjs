// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the Silences screen. No React, no DOM; unit tested in tests/silences.test.mjs.

const OPS = { '=': '=', '!=': '!=', '~': 'glob', '!~': '!glob' };
const OP_TEXT = { '=': '=', '!=': '!=', glob: '~', '!glob': '!~' };
const LINE = /^([a-z0-9_.-]+)\s*(!~|!=|~|=)\s*(.+)$/i;
const KEY = /^(type|severity|source|tag\.[^\s]+|data\.[^\s]+)$/;

/**
 * Parse "tag.site=north, type~hvac.*, severity!=info" into matchers.
 * `=` equals, `!=` differs, `~` matches a pattern (hvac.*), `!~` does not.
 */
export function parseMatchers(text) {
  const out = [];
  for (const raw of String(text || '').split(/[\n,]/)) {
    const line = raw.trim();
    if (!line) continue;
    const m = LINE.exec(line);
    if (!m) return { error: `"${line}" should look like tag.site=north, type~hvac.* or severity!=info.` };
    if (!KEY.test(m[1])) return { error: `"${m[1]}" is not something to match on. Use type, severity, source, tag.<name> or data.<name>.` };
    out.push({ key: m[1], op: OPS[m[2]], value: m[3].trim() });
  }
  return { matchers: out };
}

export function formatMatchers(ms = []) {
  return ms.map((m) => `${m.key}${OP_TEXT[m.op] || m.op}${m.value}`).join(', ');
}

export const DURATIONS = [
  { id: '1h', label: '1 hour', hours: 1 },
  { id: '4h', label: '4 hours', hours: 4 },
  { id: '8h', label: '8 hours', hours: 8 },
  { id: '24h', label: '1 day', hours: 24 },
  { id: '7d', label: '7 days', hours: 168 },
];

/** Build a one-off silence starting now for a preset duration. */
export function buildSilence({ reason, name, matchersText, duration = '4h', now = Date.now() }) {
  const why = String(reason || '').trim();
  if (!why) return { error: 'Say why. It is shown on every muted event so people know nobody was paged on purpose.' };
  const parsed = parseMatchers(matchersText);
  if (parsed.error) return { error: parsed.error };
  if (parsed.matchers.length === 0) return { error: 'Choose what to mute, for example tag.site=north. A silence with nothing to match would mute everything.' };
  const d = DURATIONS.find((x) => x.id === duration);
  if (!d) return { error: 'Choose how long.' };
  const to = new Date(now + d.hours * 3600 * 1000).toISOString().replace(/\.\d{3}Z$/, 'Z');
  return { body: { reason: why, ...(name && String(name).trim() ? { name: String(name).trim() } : {}), matchers: parsed.matchers, to } };
}

/** 'active' | 'scheduled' | 'expired', from the silence's own bounds (the server also says `active`). */
export function silenceStatus(s, now = Date.now()) {
  const from = Date.parse(s.from || '');
  const to = Date.parse(s.to || '');
  if (Number.isFinite(to) && to <= now) return 'expired';
  if (Number.isFinite(from) && from > now) return 'scheduled';
  return 'active';
}

/** "ends in 3h", "ended 2d ago", "starts in 30m". */
export function untilText(s, now = Date.now()) {
  const st = silenceStatus(s, now);
  const t = Date.parse(st === 'scheduled' ? s.from : s.to);
  if (!Number.isFinite(t)) return '';
  const secs = Math.round(Math.abs(t - now) / 1000);
  const span = secs < 3600 ? `${Math.max(1, Math.round(secs / 60))}m` : secs < 172800 ? `${Math.round(secs / 3600)}h` : `${Math.round(secs / 86400)}d`;
  if (st === 'scheduled') return `starts in ${span}`;
  return st === 'expired' ? `ended ${span} ago` : `ends in ${span}`;
}

/** A one-line description of the recurring window, or ''. */
export function windowText(s) {
  const w = s.recurring;
  if (!w) return '';
  const names = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
  const days = w.days?.length ? w.days.map((d) => names[d]).join(', ') : 'every day';
  return `${days} ${w.from}-${w.to} (${s.timezone})`;
}

/** Build an inhibition rule from the three text boxes. */
export function buildInhibition({ name, sourceText, targetText, equalText }) {
  const n = String(name || '').trim();
  if (!n) return { error: 'Give the rule a name.' };
  const src = parseMatchers(sourceText);
  const tgt = parseMatchers(targetText);
  if (src.error) return { error: `Cause: ${src.error}` };
  if (tgt.error) return { error: `Hides: ${tgt.error}` };
  if (!src.matchers.length) return { error: 'Describe the event that causes the others, for example type=site.down.' };
  if (!tgt.matchers.length) return { error: 'Describe the events to hide, for example type~sensor.*.' };
  const equal = String(equalText || '').split(/[\n,]/).map((x) => x.trim()).filter(Boolean);
  const bad = equal.find((k) => !KEY.test(k));
  if (bad) return { error: `"${bad}" is not something to compare. Use type, severity, source, tag.<name> or data.<name>.` };
  const id = n.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 48);
  if (!id) return { error: 'The name needs at least one letter or digit.' };
  return { id, body: { name: n, source: src.matchers, target: tgt.matchers, equal, enabled: true } };
}

/** "tag.site, type" -> ['tag.site','type'] for a policy's group_by. */
export function parseGroupBy(text) {
  const keys = String(text || '').split(/[\n,]/).map((x) => x.trim()).filter(Boolean);
  const bad = keys.find((k) => !KEY.test(k));
  if (bad) return { error: `"${bad}" is not something to group by. Use type, severity, source, tag.<name> or data.<name>.` };
  if (keys.length > 5) return { error: 'Group by at most 5 things.' };
  return { keys };
}

/** The explanation to show on a suppressed event, from its timeline. */
export function suppressionReason(timeline = []) {
  const e = [...timeline].reverse().find((t) => t.kind === 'suppress');
  return e ? e.message : '';
}
