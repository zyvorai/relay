// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
// Live contract check against a running Relay; run by scripts/sdk-test.sh.
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { Relay, RelayError, verifyWebhook } from './relay.mjs';

const { RELAY_URL, RELAY_TOKEN, RELAY_CAPTURE_DIR } = process.env;
const r = new Relay(RELAY_URL, RELAY_TOKEN);
const key = `ts-live-${Date.now()}`;

const first = await r.accept({ type: 'sdk.live', severity: 'info', idempotency_key: key, data: { from: 'ts' } });
assert.equal(first.created, true);
const again = await r.accept({ type: 'sdk.live', severity: 'info', idempotency_key: key });
assert.equal(again.created, false);
assert.equal(again.duplicate, true);
assert.equal(again.event.id, first.event.id);

const detail = await r.event(first.event.id);
assert.equal(detail.event.type, 'sdk.live');
assert.ok((await r.events(50)).some((e) => e.id === first.event.id));
await r.ack(first.event.id, 'acknowledge', 'ts live');

await assert.rejects(r.replay(first.event.id, 'notify', ''), (e) => e instanceof RelayError && e.status === 409);
await assert.rejects(new Relay(RELAY_URL, 'bad').accept({ type: 'x' }), (e) => e.status === 401);

// A delivery really signed by the server (captured by the Go live test).
const dir = RELAY_CAPTURE_DIR;
const ok = verifyWebhook(readFileSync(`${dir}/secret`, 'utf8'), JSON.parse(readFileSync(`${dir}/headers.json`, 'utf8')), readFileSync(`${dir}/body`), Math.floor(Date.now() / 1000));
assert.equal(ok, true);
console.log('typescript sdk live: ok');
