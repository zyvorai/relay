// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import test from 'node:test';
import assert from 'node:assert/strict';
import { createHmac } from 'node:crypto';
import { Revati, RevatiError, verifyWebhook } from './revati.mjs';

const res = (status, body, headers = {}) => new Response(typeof body === 'string' ? body : JSON.stringify(body), { status, headers });
const noSleep = { sleep: async () => {} };

test('accept reuses one generated key across retries', async () => {
  const keys = [];
  let n = 0;
  const fetch = async (_url, init) => {
    keys.push(JSON.parse(init.body).idempotency_key);
    assert.equal(init.headers.Authorization, 'Bearer tok');
    return ++n < 3 ? res(503, {}) : res(202, { event: { id: 'evt_1' }, created: true, duplicate: false });
  };
  const r = new Revati('http://x/', 'tok', { fetch, ...noSleep });
  const out = await r.accept({ type: 'x', severity: 'high' });
  assert.deepEqual(out, { event: { id: 'evt_1' }, created: true, duplicate: false });
  assert.equal(keys.length, 3);
  assert.match(keys[0], /^sdk-[0-9a-f]{24}$/);
  assert.ok(keys.every((k) => k === keys[0]));
});

test('accept keeps a caller key and reports duplicates', async () => {
  const fetch = async (_u, init) => {
    assert.equal(JSON.parse(init.body).idempotency_key, 'mine');
    return res(200, { event: { id: 'e' }, created: false, duplicate: true });
  };
  const out = await new Revati('http://x', '', { fetch }).accept({ type: 'x', idempotency_key: 'mine' });
  assert.equal(out.created, false);
  assert.equal(out.duplicate, true);
});

test('client errors are thrown immediately with the server message', async () => {
  let n = 0;
  const fetch = async () => { n++; return res(422, { error: 'payload does not match', violations: ['zone'] }); };
  await assert.rejects(new Revati('http://x', '', { fetch, ...noSleep }).accept({ type: 'x' }), (e) => {
    assert.ok(e instanceof RevatiError);
    assert.equal(e.status, 422);
    assert.deepEqual(e.body.violations, ['zone']);
    return true;
  });
  assert.equal(n, 1);
});

test('429 honours Retry-After then gives up', async () => {
  const waits = [];
  let n = 0;
  const fetch = async () => { n++; return res(429, {}, { 'retry-after': '7' }); };
  const r = new Revati('http://x', '', { fetch, retries: 2, sleep: async (ms) => { waits.push(ms); } });
  await assert.rejects(r.accept({ type: 'x' }), (e) => e.status === 429);
  assert.equal(n, 3);
  assert.deepEqual(waits, [7000, 7000]);
});

test('network failures are retried', async () => {
  let n = 0;
  const fetch = async () => { if (++n < 2) throw new TypeError('fetch failed'); return res(202, { event: { id: 'e' }, created: true }); };
  const out = await new Revati('http://x', '', { fetch, ...noSleep }).accept({ type: 'x' });
  assert.equal(out.event.id, 'e');
  assert.equal(n, 2);
});

test('accept requires a type', async () => {
  await assert.rejects(new Revati('http://x').accept({}), TypeError);
});

test('replay is not retried', async () => {
  let n = 0;
  const fetch = async () => { n++; return res(503, {}); };
  await assert.rejects(new Revati('http://x', '', { fetch, ...noSleep }).replay('e', 'notify', 'why'));
  assert.equal(n, 1);
});

test('paths are encoded', async () => {
  const seen = [];
  const fetch = async (u, init) => { seen.push(`${init.method} ${u.replace('http://x', '')}`); return res(200, { items: [] }); };
  const r = new Revati('http://x', '', { fetch });
  await r.event('a b'); await r.events(5); await r.ack('e/1', 'approve', 'ok');
  assert.deepEqual(seen, ['GET /v1/events/a%20b', 'GET /v1/events?limit=5', 'POST /v1/events/e%2F1/ack']);
});

// A vector computed independently with openssl (see backend/internal/webhook tests).
const SECRET = 'whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=';
test('verifyWebhook matches the independently computed signature', () => {
  const body = '{"a":1}';
  const headers = { 'webhook-id': 'msg_1', 'webhook-timestamp': '1700000000', 'webhook-signature': 'v1,rkwp5YuvdrMkcu0ZhuMsXoTg44mHAr1Q0+FFgFpXsjY=' };
  assert.equal(verifyWebhook(SECRET, headers, body, 1700000000), true);
  assert.equal(verifyWebhook(SECRET, { ...headers, 'webhook-signature': 'v1,AAAA ' + headers['webhook-signature'] }, body, 1700000100), true);
  assert.throws(() => verifyWebhook(SECRET, headers, '{"a":2}', 1700000000), /no matching/);
  assert.throws(() => verifyWebhook(SECRET, headers, body, 1700000000 + 301), /tolerance/);
  assert.throws(() => verifyWebhook(SECRET, headers, body, 1700000000 - 301), /tolerance/);
  assert.throws(() => verifyWebhook(SECRET, {}, body), /missing/);
  assert.throws(() => verifyWebhook('whsec_QUJD', headers, body, 1700000000), /no matching/);
  const h = new Headers(headers);
  assert.equal(verifyWebhook(SECRET, h, body, 1700000000), true);
});

test('verifyWebhook agrees with a locally signed message', () => {
  const body = '{"type":"event.accepted"}';
  const sig = 'v1,' + createHmac('sha256', Buffer.from(SECRET.slice(6), 'base64')).update(`m.1700000000.${body}`).digest('base64');
  assert.equal(verifyWebhook(SECRET, { 'webhook-id': 'm', 'webhook-timestamp': '1700000000', 'webhook-signature': sig }, Buffer.from(body), 1700000000), true);
});
