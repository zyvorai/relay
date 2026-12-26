// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { parseMatchers, formatMatchers, buildSilence, silenceStatus, untilText, windowText, buildInhibition, parseGroupBy, suppressionReason } from '../src/utils/silences.mjs';

test('matchers parse, format and round-trip', () => {
  const r = parseMatchers('tag.site=north, type~hvac.*\nseverity!=info, type!~sensor.*, data.zone = A4');
  assert.deepEqual(r.matchers, [
    { key: 'tag.site', op: '=', value: 'north' },
    { key: 'type', op: 'glob', value: 'hvac.*' },
    { key: 'severity', op: '!=', value: 'info' },
    { key: 'type', op: '!glob', value: 'sensor.*' },
    { key: 'data.zone', op: '=', value: 'A4' },
  ]);
  assert.equal(formatMatchers(r.matchers), 'tag.site=north, type~hvac.*, severity!=info, type!~sensor.*, data.zone=A4');
  assert.deepEqual(parseMatchers(formatMatchers(r.matchers)).matchers, r.matchers);
  assert.deepEqual(parseMatchers('').matchers, []);
  assert.match(parseMatchers('north').error, /should look like/);
  assert.match(parseMatchers('state=open').error, /not something to match on/);
});

test('buildSilence needs a reason and a matcher, and ends after the chosen time', () => {
  const now = Date.UTC(2026, 10, 4, 10, 0, 0);
  const r = buildSilence({ reason: ' pump swap ', name: 'P7', matchersText: 'tag.site=north', duration: '4h', now });
  assert.deepEqual(r.body, { reason: 'pump swap', name: 'P7', matchers: [{ key: 'tag.site', op: '=', value: 'north' }], to: '2026-11-04T14:00:00Z' });
  assert.equal(buildSilence({ reason: 'x', matchersText: 'type=a', duration: '7d', now }).body.to, '2026-11-11T10:00:00Z');
  assert.equal(buildSilence({ reason: 'x', matchersText: 'type=a', now }).body.name, undefined);
  assert.match(buildSilence({ reason: ' ', matchersText: 'type=a' }).error, /Say why/);
  assert.match(buildSilence({ reason: 'x', matchersText: '' }).error, /mute everything/);
  assert.match(buildSilence({ reason: 'x', matchersText: 'nope' }).error, /should look like/);
  assert.match(buildSilence({ reason: 'x', matchersText: 'type=a', duration: 'forever' }).error, /how long/);
});

test('status and wording', () => {
  const now = Date.UTC(2026, 10, 4, 10, 0, 0);
  const at = (h) => new Date(now + h * 3600000).toISOString();
  assert.equal(silenceStatus({ from: at(-1), to: at(3) }, now), 'active');
  assert.equal(silenceStatus({ from: at(1), to: at(3) }, now), 'scheduled');
  assert.equal(silenceStatus({ from: at(-5), to: at(-1) }, now), 'expired');
  assert.equal(untilText({ from: at(-1), to: at(3) }, now), 'ends in 3h');
  assert.equal(untilText({ from: at(1), to: at(3) }, now), 'starts in 1h');
  assert.equal(untilText({ from: at(-72), to: at(-48) }, now), 'ended 2d ago');
  assert.equal(windowText({}), '');
  assert.equal(windowText({ recurring: { from: '02:00', to: '04:00', days: [2] }, timezone: 'Europe/Berlin' }), 'Tue 02:00-04:00 (Europe/Berlin)');
  assert.equal(windowText({ recurring: { from: '22:00', to: '06:00' }, timezone: 'UTC' }), 'every day 22:00-06:00 (UTC)');
});

test('buildInhibition', () => {
  const r = buildInhibition({ name: 'Site down hides sensors', sourceText: 'type=site.down', targetText: 'type~sensor.*', equalText: 'tag.site' });
  assert.equal(r.id, 'site-down-hides-sensors');
  assert.deepEqual(r.body, { name: 'Site down hides sensors', source: [{ key: 'type', op: '=', value: 'site.down' }], target: [{ key: 'type', op: 'glob', value: 'sensor.*' }], equal: ['tag.site'], enabled: true });
  const base = { name: 'n', sourceText: 'type=a', targetText: 'type=b' };
  assert.match(buildInhibition({ ...base, name: '' }).error, /name/);
  assert.match(buildInhibition({ ...base, sourceText: '' }).error, /causes/);
  assert.match(buildInhibition({ ...base, targetText: 'x' }).error, /Hides:/);
  assert.match(buildInhibition({ ...base, equalText: 'state' }).error, /compare/);
});

test('group_by and the suppression reason', () => {
  assert.deepEqual(parseGroupBy('type, tag.site').keys, ['type', 'tag.site']);
  assert.deepEqual(parseGroupBy('').keys, []);
  assert.match(parseGroupBy('state').error, /not something to group by/);
  assert.match(parseGroupBy('type,severity,source,tag.a,tag.b,tag.c').error, /at most 5/);
  assert.equal(suppressionReason([{ kind: 'event' }, { kind: 'suppress', message: 'Silenced by P7: pump' }]), 'Silenced by P7: pump');
  assert.equal(suppressionReason([{ kind: 'event' }]), '');
  assert.equal(suppressionReason(undefined), '');
});
