// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { parseEnv } from '../src/utils/envfile.mjs';

test('parses KEY=value lines in order', () => {
  assert.deepEqual(parseEnv('REVATI_DEMO=true\nREVATI_STORAGE=memory\n'), [
    { key: 'REVATI_DEMO', value: 'true' },
    { key: 'REVATI_STORAGE', value: 'memory' },
  ]);
});

test('skips blanks and comments, tolerates CRLF', () => {
  assert.deepEqual(parseEnv('# header\r\n\r\nA=1\r\n  # indented comment\r\nB=2'), [
    { key: 'A', value: '1' },
    { key: 'B', value: '2' },
  ]);
});

test('only the first = splits, so URLs with query strings survive', () => {
  assert.deepEqual(parseEnv('REVATI_PUBLIC_BASE_URL=https://x.example/?a=b&c=d'), [
    { key: 'REVATI_PUBLIC_BASE_URL', value: 'https://x.example/?a=b&c=d' },
  ]);
});

test('keeps an empty value but drops lines with no key or no =', () => {
  assert.deepEqual(parseEnv('EMPTY=\n=orphan\njust-text'), [{ key: 'EMPTY', value: '' }]);
});

test('non-string input yields no rows', () => {
  assert.deepEqual(parseEnv(undefined), []);
  assert.deepEqual(parseEnv(null), []);
  assert.deepEqual(parseEnv(''), []);
});
