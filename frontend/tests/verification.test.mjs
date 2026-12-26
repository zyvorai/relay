// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { describeDeadline, parseDeadlineSeconds } from '../src/utils/verification.mjs';

test('blank and 0 mean no deadline', () => {
  for (const t of ['', '   ', '0', undefined, null]) assert.deepEqual(parseDeadlineSeconds(t), { seconds: 0 }, String(t));
});

test('whole seconds inside the allowed range are accepted', () => {
  assert.deepEqual(parseDeadlineSeconds('5'), { seconds: 5 });
  assert.deepEqual(parseDeadlineSeconds(' 90 '), { seconds: 90 });
  assert.deepEqual(parseDeadlineSeconds('604800'), { seconds: 604800 });
});

test('out-of-range and non-numeric values are rejected with a message', () => {
  for (const t of ['4', '604801', '-5', '1.5', '1e3', 'soon', '10s']) {
    assert.match(parseDeadlineSeconds(t).error, /Verification deadline/, t);
  }
});

test('describeDeadline gives a short readable form', () => {
  assert.equal(describeDeadline(0), '');
  assert.equal(describeDeadline(undefined), '');
  assert.equal(describeDeadline(45), '45s');
  assert.equal(describeDeadline(90), '1m 30s');
  assert.equal(describeDeadline(3600), '1h');
  assert.equal(describeDeadline(90061), '1d 1h 1m 1s');
});
