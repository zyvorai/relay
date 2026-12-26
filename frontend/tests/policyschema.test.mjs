// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { parseSchemaText, schemaToText } from '../src/utils/policyschema.mjs';

test('blank text means no schema', () => {
  assert.deepEqual(parseSchemaText(''), { schema: undefined });
  assert.deepEqual(parseSchemaText('   \n '), { schema: undefined });
  assert.deepEqual(parseSchemaText(undefined), { schema: undefined });
});

test('a JSON object is accepted as-is', () => {
  const r = parseSchemaText('{"type":"object","required":["zone"],"properties":{"zone":{"type":"string"}}}');
  assert.deepEqual(r.schema, { type: 'object', required: ['zone'], properties: { zone: { type: 'string' } } });
  assert.equal(r.error, undefined);
});

test('invalid JSON and non-objects are rejected with a message', () => {
  assert.match(parseSchemaText('{oops').error, /Not valid JSON/);
  for (const bad of ['[]', '"x"', '3', 'null', 'true']) {
    assert.match(parseSchemaText(bad).error, /must be a JSON object/, bad);
  }
});

test('schemaToText round-trips and is empty for no schema', () => {
  assert.equal(schemaToText(undefined), '');
  assert.equal(schemaToText(null), '');
  assert.equal(schemaToText({}), '');
  const schema = { type: 'object', required: ['a'] };
  assert.deepEqual(parseSchemaText(schemaToText(schema)).schema, schema);
});
