// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import test from 'node:test';
import assert from 'node:assert/strict';
import {
  stateTone,
  progressForState,
  humanState,
  ago,
  filterEvents,
  integrityScore,
} from '../src/utils/reliability.mjs';

test('verified is green and completes the control loop', () => {
  assert.equal(stateTone('verified'), 'green');
  assert.equal(progressForState('verified'), 5);
});
test('awaiting acknowledgement is attention state', () => {
  assert.equal(stateTone('awaiting_ack'), 'amber');
  assert.equal(progressForState('awaiting_ack'), 2);
});
test('human state is readable', () => assert.equal(humanState('action_pending'), 'Action Pending'));
test('relative age is deterministic', () =>
  assert.equal(ago('2026-08-24T10:00:00Z', Date.parse('2026-08-24T10:02:00Z')), '2m ago'));
test('filterEvents attention and search', () => {
  const items = [
    { id: '1', type: 'irrigation.required', source: 'farm', severity: 'critical', state: 'awaiting_ack', policy_id: 'p1' },
    { id: '2', type: 'crop.advisory', source: 'sensor', severity: 'info', state: 'verified', policy_id: 'p2' },
    { id: '3', type: 'disease.risk', source: 'farm', severity: 'critical', state: 'failed', policy_id: 'p1' },
  ];
  assert.equal(filterEvents(items, 'attention').length, 2);
  assert.equal(filterEvents(items, 'critical').length, 2);
  assert.equal(filterEvents(items, 'all', 'advisory')[0].id, '2');
});
test('integrityScore penalizes DLQ', () => {
  const healthy = integrityScore({ accepted_events: 100, verified_actions: 90, dlq: 0 });
  const dirty = integrityScore({ accepted_events: 100, verified_actions: 90, dlq: 5 });
  assert.ok(healthy > dirty);
});

test('pct uses two decimals from 99 and one below, tolerating empties', async () => {
  const { pct } = await import('../src/utils/reliability.mjs');
  assert.equal(pct(99.123), '99.12%');
  assert.equal(pct(100), '100.00%');
  assert.equal(pct(85.04), '85.0%');
  assert.equal(pct(0), '0.0%');
  assert.equal(pct(undefined), '0.0%');
  assert.equal(pct(null), '0.0%');
});

test('progressForState defaults unknown states to the first stage and stays within 1..5', async () => {
  const { progressForState, terminalStates } = await import('../src/utils/reliability.mjs');
  assert.equal(progressForState('???'), 1);
  assert.equal(progressForState(undefined), 1);
  for (const s of ['accepted', 'notifying', 'awaiting_ack', 'acknowledged', 'action_pending', 'action_executed', 'verifying', 'verified', 'escalated', 'failed']) {
    const p = progressForState(s);
    assert.ok(p >= 1 && p <= 5, `${s} -> ${p}`);
  }
  assert.ok(terminalStates.has('verified') && terminalStates.has('failed'));
  assert.ok(!terminalStates.has('accepted'));
});

test('healthStatus collapses readiness and stream state', async () => {
  const { healthStatus } = await import('../src/utils/reliability.mjs');
  assert.equal(healthStatus({ status: 'ready' }, 'live').tone, 'green');
  assert.equal(healthStatus({ status: 'ready' }, 'live').label, 'Live');
  assert.equal(healthStatus({ status: 'ready' }, 'polling').label, 'Polling');
  assert.equal(healthStatus({ status: 'ready' }, undefined).tone, 'amber');
  assert.equal(healthStatus({ status: 'unready', error: 'db down' }, 'live').tone, 'red');
  assert.match(healthStatus({ status: 'unready', error: 'db down' }, 'live').detail, /db down/);
  assert.equal(healthStatus({ status: 'unknown' }, 'live').label, 'Checking');
  assert.equal(healthStatus(undefined, undefined).tone, 'amber');
});

test('rollback states are terminal-aware, visible and drawn at the verify stage', async () => {
  const { terminalStates, stateTone, progressForState, filterEvents } = await import('../src/utils/reliability.mjs');
  assert.equal(terminalStates.has('compensated'), true);
  assert.equal(terminalStates.has('compensating'), false);
  assert.equal(stateTone('compensating'), 'amber');
  assert.equal(stateTone('compensated'), 'lavender');
  assert.equal(progressForState('compensating'), 4);
  assert.equal(progressForState('compensated'), 4);
  const evs = [{ id: 'a', state: 'compensated' }, { id: 'b', state: 'compensating' }, { id: 'c', state: 'verified' }];
  assert.deepEqual(filterEvents(evs, 'attention').map((e) => e.id), ['a', 'b']);
});
