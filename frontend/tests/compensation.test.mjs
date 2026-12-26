// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { buildCompensation, compensationFields } from '../src/utils/compensation.mjs';

test('all blank means no rollback (and clears an existing one)', () => {
  assert.deepEqual(buildCompensation({ command: '', target: '  ', payloadText: '\n' }), { compensation: undefined });
  assert.deepEqual(buildCompensation({}), { compensation: undefined });
});

test('a command alone is enough; fields are trimmed', () => {
  assert.deepEqual(buildCompensation({ command: ' irrigation.stop ' }), { compensation: { command: 'irrigation.stop' } });
  assert.deepEqual(buildCompensation({ command: 'x', target: ' backup ', payloadText: ' {"zone":"A4"} ' }), {
    compensation: { command: 'x', target: 'backup', payload: { zone: 'A4' } },
  });
});

test('target or payload without a command is an error, not a silent no-op', () => {
  assert.match(buildCompensation({ command: '', target: 'backup' }).error, /needs a command/);
  assert.match(buildCompensation({ command: '', payloadText: '{}' }).error, /needs a command/);
});

test('invalid payloads and over-long values are rejected', () => {
  assert.match(buildCompensation({ command: 'x', payloadText: '{oops' }).error, /not valid JSON/);
  for (const bad of ['[]', '"s"', '3', 'null']) assert.match(buildCompensation({ command: 'x', payloadText: bad }).error, /JSON object/, bad);
  assert.match(buildCompensation({ command: 'x'.repeat(201) }).error, /200 characters/);
  assert.match(buildCompensation({ command: 'x', target: 't'.repeat(201) }).error, /200 characters/);
});

test('compensationFields round-trips through buildCompensation', () => {
  assert.deepEqual(compensationFields(undefined), { command: '', target: '', payloadText: '' });
  assert.deepEqual(compensationFields({ command: 'c', payload: {} }), { command: 'c', target: '', payloadText: '' });
  const c = { command: 'stop', target: 'backup', payload: { zone: 'A4', n: 1 } };
  assert.deepEqual(buildCompensation(compensationFields(c)).compensation, c);
});
