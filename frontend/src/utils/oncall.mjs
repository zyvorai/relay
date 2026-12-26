// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Pure helpers for the On-call screen. No React, no DOM; unit tested in tests/oncall.test.mjs.
// The server validates everything again; these checks are to give a useful message early.

/** The UTC offset, in minutes, that zone `tz` has at the instant `ts` (milliseconds). */
export function zoneOffsetMinutes(ts, tz) {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone: tz, hourCycle: 'h23', year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit',
  }).formatToParts(new Date(ts));
  const g = (t) => Number(parts.find((p) => p.type === t).value);
  const asUtc = Date.UTC(g('year'), g('month') - 1, g('day'), g('hour'), g('minute'), g('second'));
  return Math.round((asUtc - Math.floor(ts / 1000) * 1000) / 60000);
}

/**
 * Convert a wall-clock time in `tz` ("2026-11-02", "09:00") to an ISO instant. Across a daylight
 * saving change a wall time can be skipped (it is moved forward) or happen twice (the first one is used).
 */
export function zonedToUtc(dateStr, timeStr, tz) {
  const d = /^(\d{4})-(\d{2})-(\d{2})$/.exec(dateStr || '');
  const t = /^(\d{2}):(\d{2})$/.exec(timeStr || '');
  if (!d || !t) throw new Error('Enter a date like 2026-11-02 and a time like 09:00.');
  const guess = Date.UTC(+d[1], +d[2] - 1, +d[3], +t[1], +t[2]);
  // A candidate instant is right if the zone's offset there maps it back to the wall time we want.
  const valid = (x) => x === guess - zoneOffsetMinutes(x, tz) * 60000;
  const first = guess - zoneOffsetMinutes(guess, tz) * 60000;
  const second = guess - zoneOffsetMinutes(first, tz) * 60000;
  let ts;
  if (valid(first) && valid(second)) ts = Math.min(first, second); // the hour happens twice: the first time
  else if (valid(first)) ts = first;
  else if (valid(second)) ts = second;
  else ts = Math.max(first, second); // the hour does not exist (clocks jumped): the moment after the jump
  return new Date(ts).toISOString().replace('.000Z', 'Z');
}

/** "Mon 2 Nov, 09:00" in the schedule's zone. */
export function formatWhen(iso, tz) {
  return new Intl.DateTimeFormat('en-GB', { timeZone: tz, weekday: 'short', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(new Date(iso));
}

export function formatShift(s, tz) {
  return `${formatWhen(s.from, tz)} to ${formatWhen(s.to, tz)}`;
}

/** Parse "sms=+4915100\nemail=a@b.c" into a channel map; blank lines are ignored. */
export function parseChannels(text) {
  const out = {};
  for (const raw of String(text || '').split(/[\n,]/)) {
    const line = raw.trim();
    if (!line) continue;
    const i = line.indexOf('=');
    if (i < 1 || i === line.length - 1) return { error: `"${line}" should look like sms=+4915100123 (channel=address).` };
    out[line.slice(0, i).trim().toLowerCase()] = line.slice(i + 1).trim();
  }
  return { channels: out };
}

export function slug(name) {
  return String(name || '').toLowerCase().trim().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '').slice(0, 48);
}

export function buildContact({ name, channelsText, enabled = true }) {
  const n = String(name || '').trim();
  if (!n) return { error: 'Give the person a name.' };
  const id = slug(n);
  if (!id) return { error: 'The name needs at least one letter or digit.' };
  const parsed = parseChannels(channelsText);
  if (parsed.error) return { error: parsed.error };
  if (Object.keys(parsed.channels).length === 0) return { error: 'Add at least one way to reach them, for example sms=+4915100123.' };
  return { id, body: { name: n, channels: parsed.channels, enabled } };
}

export function buildTeam({ name, members }) {
  const n = String(name || '').trim();
  if (!n) return { error: 'Give the team a name.' };
  if (!members || members.length === 0) return { error: 'Choose at least one member.' };
  return { id: slug(n), body: { name: n, members: [...new Set(members)] } };
}

/** A one-layer rotation: `people` take turns every `every` `unit`, the first starting at date+time local. */
export function buildRotation({ name, timezone, people, every, unit, startDate, startTime, fallback }) {
  const n = String(name || '').trim();
  if (!n) return { error: 'Give the schedule a name.' };
  if (!timezone) return { error: 'Choose a time zone.' };
  if (!people || people.length === 0) return { error: 'Choose who takes part in the rotation.' };
  const e = Number(every);
  if (!Number.isInteger(e) || e < 1 || e > 365) return { error: 'Rotate every a whole number from 1 to 365.' };
  if (unit !== 'days' && unit !== 'hours') return { error: 'Rotate in days or hours.' };
  let start;
  try {
    start = zonedToUtc(startDate, startTime || '09:00', timezone);
  } catch (err) {
    return { error: err.message };
  }
  const body = { name: n, timezone, layers: [{ name: 'rotation', participants: [...people], start, rotation: { every: e, unit } }] };
  if (fallback) body.fallback = fallback;
  return { id: slug(n), body };
}

/** An override for a period given as local date+time in the schedule's zone. */
export function buildOverride({ contact, fromDate, fromTime, toDate, toTime, timezone, note }) {
  if (!contact) return { error: 'Choose who goes on call.' };
  let from, to;
  try {
    from = zonedToUtc(fromDate, fromTime || '00:00', timezone);
    to = zonedToUtc(toDate, toTime || '00:00', timezone);
  } catch (err) {
    return { error: err.message };
  }
  if (Date.parse(to) <= Date.parse(from)) return { error: 'The end must be after the start.' };
  return { body: { contact, from, to, ...(note ? { note: String(note).trim().slice(0, 300) } : {}) } };
}

export const COMMON_ZONES = ['UTC', 'Europe/London', 'Europe/Berlin', 'Asia/Kolkata', 'Asia/Singapore', 'Asia/Tokyo', 'Australia/Sydney', 'America/New_York', 'America/Chicago', 'America/Los_Angeles'];

const KINDS = ['contact', 'team', 'schedule'];

/** "schedule/primary, team/ops" -> [{kind, id}]. Blank is no targets. */
export function parseTargets(text) {
  const out = [];
  for (const raw of String(text || '').split(/[,+]/)) {
    const part = raw.trim();
    if (!part) continue;
    const [kind, ...rest] = part.split('/');
    const id = rest.join('/').trim();
    if (!KINDS.includes(kind.trim().toLowerCase()) || !id) return { error: `"${part}" should look like schedule/primary, team/ops or contact/ann.` };
    out.push({ kind: kind.trim().toLowerCase(), id });
  }
  return { targets: out };
}

export function formatTargets(targets = []) {
  return targets.map((t) => `${t.kind}/${t.id}`).join(', ');
}

/** "sms:300>schedule/primary+team/ops, email:900" -> steps. A step without ">" has no targets. */
export function parseEscalations(text, previous = []) {
  const steps = [];
  for (const raw of String(text || '').split(',')) {
    const part = raw.trim();
    if (!part) continue;
    const [head, targetText] = part.split('>');
    const [channel, after] = head.split(':');
    const ch = (channel || '').trim();
    if (!ch) continue;
    const parsed = parseTargets(targetText || '');
    if (parsed.error) return { error: parsed.error };
    const step = { channel: ch, after_seconds: parseInt(after, 10) || 0 };
    // Keep what the editor does not show (a template) when the same step is still there.
    const old = previous.find((p) => p.channel === step.channel && p.after_seconds === step.after_seconds);
    if (old?.template) step.template = old.template;
    if (parsed.targets.length) step.targets = parsed.targets;
    steps.push(step);
  }
  return { steps };
}

export function formatEscalations(steps = []) {
  return steps
    .map((e) => `${e.channel}:${e.after_seconds}${e.targets?.length ? '>' + e.targets.map((t) => `${t.kind}/${t.id}`).join('+') : ''}`)
    .join(', ');
}

/** The body that re-saves a person, so changing one thing does not drop the others. */
export function contactBody(c, patch = {}) {
  const body = { name: c.name, channels: c.channels, preferred: c.preferred, enabled: c.enabled, quiet_hours: c.quiet_hours, ...patch };
  if (!body.quiet_hours) delete body.quiet_hours;
  return body;
}

/** Daily quiet hours in the person's zone; a window may run past midnight. Days already set are kept. */
export function buildQuietHours({ from, to, timezone, days }) {
  const time = /^([01]\d|2[0-3]):[0-5]\d$/;
  if (!time.test(from || '') || !time.test(to || '')) return { error: 'Enter times like 22:00 and 07:00.' };
  if (from === to) return { error: 'The start and end must differ.' };
  if (!timezone) return { error: 'Choose a time zone.' };
  return { quiet_hours: { timezone, from, to, ...(days?.length ? { days } : {}) } };
}
