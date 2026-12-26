// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { approvalProgressLine, approvalState, approvalsNeeded, approveButtonLabel, tierOf, validateTier } from '../src/utils/approval.mjs';

test('tierOf keeps the legacy require_approval meaning', () => {
  assert.equal(tierOf({}), 'none');
  assert.equal(tierOf({ require_approval: true }), 'single');
  assert.equal(tierOf({ approval: 'dual' }), 'dual');
  assert.equal(tierOf({ approval: ' AUTO ' }), 'auto');
  assert.equal(tierOf({ approval: 'none', require_approval: true }), 'none');
  assert.equal(tierOf({ approval: 'bogus', require_approval: true }), 'single');
  assert.equal(tierOf(undefined), 'none');
});

test('approvalsNeeded', () => {
  assert.deepEqual(['none', 'auto', 'single', 'dual'].map(approvalsNeeded), [0, 0, 1, 2]);
});

test('validateTier mirrors the server: auto may not cover critical events', () => {
  assert.equal(validateTier({ tier: 'dual', severities: ['critical'] }), '');
  assert.equal(validateTier({ tier: 'single', severities: [] }), '');
  assert.equal(validateTier({ tier: 'auto', severities: ['info', 'medium'] }), '');
  assert.match(validateTier({ tier: 'auto', severities: [] }), /explicitly/);
  assert.match(validateTier({ tier: 'auto', severities: ['high', ' Critical '] }), /not allowed for critical/);
  assert.match(validateTier({ tier: 'auto', severities: ['*'] }), /not allowed for critical/);
});

test('approvalState on a dual tier', () => {
  const none = approvalState({ tier: 'dual', approvals: [], user: 'alice' });
  assert.deepEqual([none.needed, none.have, none.remaining, none.youApproved, none.canApprove, none.complete], [2, 0, 2, false, true, false]);
  const one = approvalState({ tier: 'dual', approvals: [{ actor: 'alice' }], user: 'alice' });
  assert.deepEqual([one.have, one.remaining, one.youApproved, one.canApprove], [1, 1, true, false]); // you cannot be your own second
  const other = approvalState({ tier: 'dual', approvals: [{ actor: 'alice' }], user: 'bob' });
  assert.equal(other.canApprove, true);
  const done = approvalState({ tier: 'dual', approvals: [{ actor: 'alice' }, { actor: 'bob' }], user: 'carol' });
  assert.deepEqual([done.complete, done.canApprove], [true, false]);
});

test('approvalState on other tiers', () => {
  assert.equal(approvalState({ tier: 'single', approvals: [], user: 'a' }).canApprove, true);
  assert.equal(approvalState({ tier: 'single', approvals: [{ actor: 'a' }], user: 'a' }).canApprove, false);
  for (const tier of ['none', 'auto']) {
    const s = approvalState({ tier, approvals: [], user: 'a' });
    assert.deepEqual([s.needed, s.canApprove], [0, false], tier);
  }
});

test('button label and progress line', () => {
  assert.equal(approveButtonLabel(approvalState({ tier: 'single' })), 'Approve & execute');
  assert.equal(approveButtonLabel(approvalState({ tier: 'dual', approvals: [], user: 'a' })), 'Approve (1 of 2)');
  assert.equal(approveButtonLabel(approvalState({ tier: 'dual', approvals: [{ actor: 'a' }], user: 'b' })), 'Approve (2 of 2)');
  assert.equal(approveButtonLabel(approvalState({ tier: 'dual', approvals: [{ actor: 'a' }], user: 'a' })), 'You approved. Waiting for another person');
  assert.equal(approvalProgressLine(approvalState({ tier: 'single' })), '');
  assert.equal(approvalProgressLine(approvalState({ tier: 'dual', approvals: [] })), 'Needs two different operators to approve.');
  assert.equal(approvalProgressLine(approvalState({ tier: 'dual', approvals: [{ actor: 'alice' }] })), '1 of 2 approved (alice). Needs one more person.');
  assert.equal(approvalProgressLine(approvalState({ tier: 'dual', approvals: [{ actor: 'alice' }, { actor: 'bob' }] })), 'Approved by alice and bob.');
});
