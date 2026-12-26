// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { evidenceLines, proofChain } from '../src/utils/proof.mjs';

const NOW = Date.parse('2026-11-04T12:00:00Z');
const at = (s) => new Date(NOW - s * 1000).toISOString();
const fwd = { id: 'act_f', kind: undefined, command: 'irrigation.start', target: 'farm', state: 'executed', provider_id: 'ctrl_1' };

test('a verified event reads as a complete chain', () => {
  const chain = proofChain(
    {
      event: { state: 'verified' },
      approvals: [{ actor: 'alice' }, { actor: 'bob' }],
      actions: [fwd],
      verifications: [{ id: 'v1', verifier: 'revati-http-probe', state: 'verified', observed_at: at(30), evidence: { probe_url: 'http://valve/state', matched_value: 'open', status_code: 200 } }],
    },
    { tier: 'dual', now: NOW },
  );
  assert.equal(chain.verdict, 'verified');
  assert.deepEqual(chain.steps.map((s) => [s.title, s.status]), [['Approval (two people)', 'ok'], ['Action', 'ok'], ['Verification', 'ok']]);
  assert.match(chain.steps[0].lines[0], /Approved by alice and bob/);
  assert.match(chain.steps[1].lines.join(' '), /executed \(ctrl_1\)/);
  assert.match(chain.steps[2].lines.join(' '), /revati-http-probe · verified · 30s ago/);
  assert.match(chain.steps[2].lines.join(' '), /probe http:\/\/valve\/state → matched open/);
});

test('an executed but unverified action is shown as unproven', () => {
  const chain = proofChain({ event: { state: 'action_executed' }, actions: [fwd], verifications: [] }, { now: NOW });
  assert.equal(chain.verdict, 'in_progress');
  const v = chain.steps.find((s) => s.title === 'Verification');
  assert.equal(v.status, 'pending');
  assert.match(v.lines[0], /no evidence the action had its effect/);
});

test('a rollback shows the failed verification, then the undo, and the verdict says so', () => {
  const chain = proofChain(
    {
      event: { state: 'compensated' },
      approvals: [{ actor: 'alice' }],
      actions: [fwd, { id: 'act_c', kind: 'compensation', command: 'irrigation.stop', target: 'farm', state: 'executed', compensates_action_id: 'act_f' }],
      verifications: [{ id: 'v1', verifier: 'revati-deadline', state: 'failed', observed_at: at(5), evidence: { deadline_seconds: 60, state_at_deadline: 'action_executed' } }],
    },
    { tier: 'single', now: NOW },
  );
  assert.equal(chain.verdict, 'rolled_back');
  assert.match(chain.headline, /Rolled back/);
  assert.deepEqual(chain.steps.map((s) => [s.title, s.status]), [['Approval', 'ok'], ['Action', 'ok'], ['Verification', 'fail'], ['Rollback', 'warn']]);
  assert.match(chain.steps[2].lines.join(' '), /deadline 60s, event was action_executed/);
  assert.match(chain.steps[3].lines.join(' '), /undoing act_f/);
});

test('a rollback that could not run is a failure that asks for a person', () => {
  const chain = proofChain(
    { event: { state: 'failed' }, actions: [fwd, { id: 'act_c', kind: 'compensation', command: 'stop', target: 'farm', state: 'failed', error: 'gateway down' }], verifications: [] },
    { now: NOW },
  );
  assert.equal(chain.verdict, 'failed');
  assert.match(chain.headline, /Manual intervention is needed/);
  assert.equal(chain.steps.find((s) => s.title === 'Rollback').status, 'fail');
});

test('approval steps: dual waiting for the second person, and auto', () => {
  const waiting = proofChain({ event: { state: 'acknowledged' }, approvals: [{ actor: 'alice' }], actions: [], verifications: [] }, { tier: 'dual' });
  assert.equal(waiting.steps[0].status, 'pending');
  assert.match(waiting.steps[0].lines.join(' '), /1 more person must approve \(different from those above\)/);
  const none = proofChain({ event: { state: 'accepted' }, approvals: [], actions: [], verifications: [] }, { tier: 'single' });
  assert.match(none.steps[0].lines[0], /Not approved yet/);
  const auto = proofChain({ event: { state: 'action_pending' }, approvals: [{ actor: 'policy:auto' }], actions: [], verifications: [] }, { tier: 'auto' });
  assert.equal(auto.steps[0].status, 'info');
  assert.match(auto.steps[0].lines[0], /Automatic/);
  // No approval step when the tier needs none.
  assert.equal(proofChain({ event: { state: 'accepted' }, actions: [], verifications: [] }, { tier: 'none' }).steps.length, 0);
});

test('verifications are shown oldest first, and a failed action is a failed step', () => {
  const chain = proofChain(
    { event: { state: 'failed' }, actions: [{ ...fwd, state: 'failed', error: 'boom' }], verifications: [
      { id: 'v2', verifier: 'b', state: 'failed', observed_at: at(1) }, { id: 'v1', verifier: 'a', state: 'failed', observed_at: at(100) }] },
    { now: NOW },
  );
  const titles = chain.steps.map((s) => s.title);
  assert.deepEqual(titles, ['Action', 'Verification', 'Verification']);
  assert.match(chain.steps[1].lines[0], /^a /);
  assert.equal(chain.steps[0].status, 'fail');
  assert.match(chain.steps[0].lines.join(' '), /error: boom/);
});

test('evidenceLines: several signals list every one, including the dissenters', () => {
  const lines = evidenceLines({
    passed: 2, quorum: 2, total: 3,
    signals: [{ url: 'http://a', ok: true, observed: 'open' }, { url: 'http://b', ok: true }, { url: 'http://c', ok: false, error: 'got "closed" want "open"' }],
    stable_for_seconds: 30,
  });
  assert.equal(lines[0], '2 of 3 signals agreed (needed 2)');
  assert.equal(lines[1], 'ok   http://a → open');
  assert.equal(lines[2], 'ok   http://b');
  assert.match(lines[3], /^FAIL http:\/\/c → got "closed" want "open"/);
  assert.equal(lines[4], 'held for 30s without changing');
});

test('evidenceLines: a flap, an error, extras, and bad input', () => {
  assert.deepEqual(evidenceLines({ stable_since: '2026-11-04T10:00:00Z' }), ['first agreed 2026-11-04T10:00:00Z, then stopped agreeing']);
  assert.deepEqual(evidenceLines({ error: 'x', attempts: 3 }), ['error: x', 'after 3 attempts']);
  assert.deepEqual(evidenceLines({ signal: 'controller.state', observed: 'expected_state' }), ['signal: controller.state', 'observed: expected_state']);
  assert.deepEqual(evidenceLines(null), []);
  assert.deepEqual(evidenceLines(undefined), []);
  assert.deepEqual(evidenceLines('text'), []);
  const many = evidenceLines({ a: 1, b: 2, c: 3, d: 4, e: 5, f: 6 });
  assert.equal(many.length, 4); // capped so a huge evidence object cannot flood the page
});
