// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { approvalLine, impactSections, rollbackLine, verificationLine } from '../src/utils/impact.mjs';

const full = {
  action: { target: 'farm-controller', command: 'irrigation.start', payload: { zone: 'A4' }, source: 'recommended_action' },
  approval: { mode: 'single', required: true },
  rollback: { available: true, command: 'irrigation.stop', target: 'farm-controller', source: 'event' },
  verification: { mode: 'probe', signals: 3, quorum: 2, stable_seconds: 30, deadline_seconds: 120 },
  gateway: { supported: true, would_execute: true, summary: 'would open valve A4', affected: [{ kind: 'valve', id: 'A4', change: 'closed -> open' }], warnings: ['pump P1 shares the line'] },
  warnings: [],
};

const byTitle = (sections) => Object.fromEntries(sections.map((s) => [s.title, s]));

test('a complete preview yields the five sections and no heads-up', () => {
  const s = impactSections(full);
  assert.deepEqual(s.map((x) => x.title), ['What will run', 'What it will touch', 'Can it be undone', 'How success is verified', 'Who approves']);
  const t = byTitle(s);
  assert.deepEqual(t['What will run'].lines, ['irrigation.start on farm-controller', '{"zone":"A4"}']);
  assert.deepEqual(t['What it will touch'].lines, ['would open valve A4', 'valve A4: closed -> open', 'Warning: pump P1 shares the line']);
  assert.equal(t['What it will touch'].tone, 'warn'); // a gateway warning deserves attention
  assert.equal(t['Can it be undone'].tone, 'good');
});

test('missing rollback and an unpreviewable gateway are shown as warnings, not hidden', () => {
  const t = byTitle(
    impactSections({
      ...full,
      rollback: { available: false },
      gateway: { supported: false, message: 'This action target has no dry-run endpoint, so Revati cannot show what it would change.' },
      warnings: ['No rollback is defined: if this action goes wrong, nothing will undo it automatically.'],
    }),
  );
  assert.equal(t['Can it be undone'].tone, 'warn');
  assert.match(t['Can it be undone'].lines[0], /^No\./);
  assert.match(t['What it will touch'].lines[0], /no dry-run endpoint/);
  assert.equal(t['What it will touch'].tone, 'warn');
  assert.equal(t['Heads up'].lines.length, 1);
});

test('an event with no action says nothing will run and skips the gateway section', () => {
  const s = impactSections({ ...full, action: undefined, gateway: {} });
  assert.deepEqual(s.map((x) => x.title).slice(0, 2), ['What will run', 'Can it be undone']);
  assert.match(s[0].lines[0], /no recommended action/);
  assert.equal(s[0].tone, 'warn');
});

test('an already-created action is called out', () => {
  const s = impactSections({ ...full, action: { ...full.action, source: 'existing' } });
  assert.match(s[0].lines.join(' '), /already been created/);
});

test('gateway answers with nothing listed are not shown as an empty box', () => {
  const t = byTitle(impactSections({ ...full, gateway: { supported: true, would_execute: true } }));
  assert.deepEqual(t['What it will touch'].lines, ['The gateway answered but listed nothing it would change.']);
});

test('verificationLine covers every mode', () => {
  assert.equal(verificationLine({ mode: 'probe', signals: 1 }), 'Revati checks one telemetry signal.');
  assert.equal(verificationLine({ mode: 'probe', signals: 3, quorum: 2, stable_seconds: 30, deadline_seconds: 120 }),
    'Revati checks 3 signals; 2 must agree. They must still agree after 30s. Unverified after 120s counts as failed.');
  assert.equal(verificationLine({ mode: 'demo' }), 'A synthetic check (demo only), not real telemetry.');
  assert.equal(verificationLine({ mode: 'operator' }), 'A person must verify the outcome.');
  assert.equal(verificationLine({ mode: 'operator', deadline_seconds: 60 }), 'A person must verify the outcome. Unverified after 60s counts as failed.');
  assert.match(verificationLine({ mode: 'probe', error: 'verification_quorum 4 is outside 1..2' }), /cannot succeed/);
  assert.equal(verificationLine(undefined), 'Unknown.');
});

test('rollbackLine and approvalLine', () => {
  assert.match(rollbackLine({ available: true, command: 'stop', target: 'x', source: 'policy' }), /stop on x runs automatically \(the policy's rollback\)/);
  assert.match(rollbackLine({ available: true, command: 'stop', source: 'event' }), /the event's own inverse/);
  assert.match(rollbackLine(undefined), /^No\./);
  assert.match(approvalLine({ required: true }), /One operator must approve/);
  assert.match(approvalLine({ required: false }), /No approval step/);
  assert.match(approvalLine(undefined), /No approval step/);
  assert.match(approvalLine({ mode: 'auto', required: false }), /approves automatically/);
  assert.match(approvalLine({ mode: 'dual', required: true, needed: 2, approvers: [] }), /Two different operators must approve before/);
  assert.match(approvalLine({ mode: 'dual', required: true, needed: 2, approvers: ['alice'] }), /1 so far \(alice\)/);
});

test('impactSections tolerates a missing preview', () => {
  assert.deepEqual(impactSections(undefined), []);
});
