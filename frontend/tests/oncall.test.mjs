// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { zoneOffsetMinutes, zonedToUtc, parseChannels, slug, buildContact, buildTeam, buildRotation, buildOverride, formatWhen, buildQuietHours, contactBody } from '../src/utils/oncall.mjs';

test('zone offsets follow daylight saving', () => {
  assert.equal(zoneOffsetMinutes(Date.parse('2026-10-26T13:00:00Z'), 'America/New_York'), -240); // EDT
  assert.equal(zoneOffsetMinutes(Date.parse('2026-11-02T14:00:00Z'), 'America/New_York'), -300); // EST after 1 Nov
  assert.equal(zoneOffsetMinutes(Date.parse('2026-07-01T00:00:00Z'), 'Europe/Berlin'), 120);
  assert.equal(zoneOffsetMinutes(Date.parse('2026-01-01T00:00:00Z'), 'Asia/Kolkata'), 330);
  assert.equal(zoneOffsetMinutes(Date.parse('2026-01-01T00:00:00Z'), 'UTC'), 0);
});

test('wall-clock time in a zone converts to the right instant (same fixtures as the Go tests)', () => {
  assert.equal(zonedToUtc('2026-10-26', '09:00', 'America/New_York'), '2026-10-26T13:00:00Z'); // EDT
  assert.equal(zonedToUtc('2026-11-02', '09:00', 'America/New_York'), '2026-11-02T14:00:00Z'); // EST
  assert.equal(zonedToUtc('2026-03-02', '09:00', 'America/New_York'), '2026-03-02T14:00:00Z');
  assert.equal(zonedToUtc('2026-03-08', '09:00', 'America/New_York'), '2026-03-08T13:00:00Z'); // after spring forward
  assert.equal(zonedToUtc('2026-07-01', '09:00', 'Europe/Berlin'), '2026-07-01T07:00:00Z');
  assert.equal(zonedToUtc('2026-11-02', '09:00', 'Asia/Kolkata'), '2026-11-02T03:30:00Z');
  assert.equal(zonedToUtc('2026-11-02', '09:00', 'UTC'), '2026-11-02T09:00:00Z');
});

test('a wall time that does not exist (spring forward) lands on a real instant after the change', () => {
  // 02:30 on 8 Mar 2026 does not exist in New York; it must map to a valid instant, and round-trip to 03:30 EDT.
  const iso = zonedToUtc('2026-03-08', '02:30', 'America/New_York');
  assert.equal(iso, '2026-03-08T07:30:00Z');
});

test('an hour that happens twice resolves to its first occurrence; Berlin gap resolves too', () => {
  // 01:30 on 1 Nov 2026 happens twice in New York (EDT then EST); the first is 05:30Z.
  assert.equal(zonedToUtc('2026-11-01', '01:30', 'America/New_York'), '2026-11-01T05:30:00Z');
  // Berlin: 02:30 on 29 Mar 2026 does not exist; the moment after the jump is 03:30 CEST = 01:30Z.
  assert.equal(zonedToUtc('2026-03-29', '02:30', 'Europe/Berlin'), '2026-03-29T01:30:00Z');
  // And the hour before the jump is unaffected: 01:30 CET = 00:30Z.
  assert.equal(zonedToUtc('2026-03-29', '01:30', 'Europe/Berlin'), '2026-03-29T00:30:00Z');
});

test('bad dates and times are refused with a message', () => {
  assert.throws(() => zonedToUtc('02/11/2026', '09:00', 'UTC'), /date like/);
  assert.throws(() => zonedToUtc('2026-11-02', '9am', 'UTC'), /time like/);
});

test('channels parse from lines or commas and reject malformed ones', () => {
  assert.deepEqual(parseChannels('SMS=+4915100123\nemail = a@b.c').channels, { sms: '+4915100123', email: 'a@b.c' });
  assert.deepEqual(parseChannels('fcm=tok, ntfy=topic').channels, { fcm: 'tok', ntfy: 'topic' });
  assert.deepEqual(parseChannels('').channels, {});
  assert.match(parseChannels('+4915100123').error, /channel=address/);
  assert.match(parseChannels('sms=').error, /channel=address/);
});

test('slug', () => {
  assert.equal(slug('  Night Shift (EU) '), 'night-shift-eu');
  assert.equal(slug('!!!'), '');
  assert.equal(slug('x'.repeat(100)).length, 48);
});

test('buildContact', () => {
  const ok = buildContact({ name: 'Ann Lee', channelsText: 'sms=+4915100123' });
  assert.equal(ok.id, 'ann-lee');
  assert.deepEqual(ok.body, { name: 'Ann Lee', channels: { sms: '+4915100123' }, enabled: true });
  assert.match(buildContact({ name: ' ', channelsText: 'sms=1' }).error, /name/);
  assert.match(buildContact({ name: 'A', channelsText: '' }).error, /at least one way/);
  assert.match(buildContact({ name: '!!!', channelsText: 'sms=1' }).error, /letter or digit/);
});

test('buildTeam', () => {
  assert.deepEqual(buildTeam({ name: 'Ops', members: ['a', 'b', 'a'] }), { id: 'ops', body: { name: 'Ops', members: ['a', 'b'] } });
  assert.match(buildTeam({ name: 'Ops', members: [] }).error, /member/);
});

test('buildRotation makes a one-layer schedule starting at local wall time', () => {
  const r = buildRotation({ name: 'Primary', timezone: 'America/New_York', people: ['ann', 'bob'], every: '7', unit: 'days', startDate: '2026-10-26', startTime: '09:00', fallback: 'boss' });
  assert.equal(r.id, 'primary');
  assert.deepEqual(r.body.layers[0], { name: 'rotation', participants: ['ann', 'bob'], start: '2026-10-26T13:00:00Z', rotation: { every: 7, unit: 'days' } });
  assert.equal(r.body.fallback, 'boss');
  const base = { name: 'P', timezone: 'UTC', people: ['a'], every: 1, unit: 'days', startDate: '2026-11-02' };
  assert.match(buildRotation({ ...base, name: '' }).error, /name/);
  assert.match(buildRotation({ ...base, people: [] }).error, /who takes part/);
  assert.match(buildRotation({ ...base, every: 0 }).error, /1 to 365/);
  assert.match(buildRotation({ ...base, every: 1.5 }).error, /1 to 365/);
  assert.match(buildRotation({ ...base, unit: 'weeks' }).error, /days or hours/);
  assert.match(buildRotation({ ...base, startDate: 'soon' }).error, /date like/);
  assert.equal(buildRotation(base).body.fallback, undefined);
});

test('buildOverride reads times in the schedule zone and checks order', () => {
  const o = buildOverride({ contact: 'bob', fromDate: '2026-11-02', fromTime: '00:00', toDate: '2026-11-03', toTime: '00:00', timezone: 'America/New_York', note: ' swap ' });
  assert.deepEqual(o.body, { contact: 'bob', from: '2026-11-02T05:00:00Z', to: '2026-11-03T05:00:00Z', note: 'swap' }); // clocks went back on 1 Nov: EST, UTC-5
  assert.match(buildOverride({ contact: '', fromDate: '2026-11-02', toDate: '2026-11-03', timezone: 'UTC' }).error, /who goes/);
  assert.match(buildOverride({ contact: 'bob', fromDate: '2026-11-03', toDate: '2026-11-02', timezone: 'UTC' }).error, /after the start/);
});

test('formatWhen shows the schedule zone', () => {
  assert.match(formatWhen('2026-11-02T14:00:00Z', 'America/New_York'), /Mon.*2 Nov.*09:00/);
  assert.match(formatWhen('2026-11-02T14:00:00Z', 'Asia/Kolkata'), /19:30/);
});

import { parseTargets, formatTargets, parseEscalations, formatEscalations } from '../src/utils/oncall.mjs';

test('targets parse and format', () => {
  assert.deepEqual(parseTargets('schedule/primary, team/ops').targets, [{ kind: 'schedule', id: 'primary' }, { kind: 'team', id: 'ops' }]);
  assert.deepEqual(parseTargets('').targets, []);
  assert.equal(formatTargets([{ kind: 'contact', id: 'ann' }, { kind: 'team', id: 'ops' }]), 'contact/ann, team/ops');
  assert.match(parseTargets('robot/x').error, /should look like/);
  assert.match(parseTargets('team/').error, /should look like/);
  assert.match(parseTargets('ann').error, /should look like/);
});

test('escalations keep their targets when the policy form is saved unchanged', () => {
  const steps = [
    { channel: 'sms', after_seconds: 300, targets: [{ kind: 'schedule', id: 'primary' }, { kind: 'team', id: 'ops' }], template: 'urgent' },
    { channel: 'email', after_seconds: 900 },
  ];
  const text = formatEscalations(steps);
  assert.equal(text, 'sms:300>schedule/primary+team/ops, email:900');
  assert.deepEqual(parseEscalations(text, steps).steps, steps); // targets AND the template survive a round trip
});

test('the old channel:seconds form still works', () => {
  assert.deepEqual(parseEscalations('sms:300, email:900').steps, [{ channel: 'sms', after_seconds: 300 }, { channel: 'email', after_seconds: 900 }]);
  assert.deepEqual(parseEscalations('').steps, []);
  assert.match(parseEscalations('sms:300>nope/x').error, /should look like/);
});

test('saving one thing about a person keeps the rest', () => {
  const c = { name: 'Ann', channels: { sms: '+1' }, enabled: true, quiet_hours: { timezone: 'UTC', from: '22:00', to: '07:00' } };
  assert.deepEqual(contactBody(c, { enabled: false }).quiet_hours, c.quiet_hours);
  assert.equal('quiet_hours' in contactBody(c, { quiet_hours: null }), false);
});

test('quiet hours are checked before saving', () => {
  assert.ok(buildQuietHours({ from: '25:00', to: '07:00', timezone: 'UTC' }).error);
  assert.ok(buildQuietHours({ from: '07:00', to: '07:00', timezone: 'UTC' }).error);
  assert.deepEqual(buildQuietHours({ from: '22:00', to: '07:00', timezone: 'UTC', days: [1] }).quiet_hours, { timezone: 'UTC', from: '22:00', to: '07:00', days: [1] });
});
