// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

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
