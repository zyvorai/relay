// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { groupTopics, buildWebhookBody, deliveryTone, deliveryLabel, summarizeDeliveries } from '../src/utils/webhooks.mjs';

test('groupTopics keeps order and groups by prefix', () => {
  const g = groupTopics(['event.accepted', 'action.failed', 'event.failed', 'webhook.test']);
  assert.deepEqual(g.map((x) => x.group), ['event', 'action', 'webhook']);
  assert.deepEqual(g[0].topics, ['event.accepted', 'event.failed']);
});

test('buildWebhookBody validates like the server', () => {
  const ok = { name: ' ops ', url: 'https://hooks.example.com/revati', events: ['event.failed', 'event.failed', 'verification.*'] };
  const r = buildWebhookBody(ok);
  assert.equal(r.error, undefined);
  assert.deepEqual(r.body.events, ['event.failed', 'verification.*']);
  assert.equal(r.body.name, 'ops');
  assert.equal(r.body.enabled, true);
  assert.match(buildWebhookBody({ ...ok, name: ' ' }).error, /name/i);
  assert.match(buildWebhookBody({ ...ok, url: 'hooks.example.com' }).error, /full URL/);
  assert.match(buildWebhookBody({ ...ok, url: 'ftp://x/y' }).error, /https/);
  assert.match(buildWebhookBody({ ...ok, url: 'https://u:p@x.example/h' }).error, /username/);
  assert.match(buildWebhookBody({ ...ok, events: [] }).error, /at least one/);
  assert.equal(buildWebhookBody({ ...ok, url: 'http://10.0.0.5:9000/x' }).error, undefined);
});

test('delivery tone, label and summary', () => {
  assert.equal(deliveryTone('delivered'), 'green');
  assert.equal(deliveryTone('failed'), 'red');
  assert.equal(deliveryTone('retrying'), 'amber');
  assert.equal(deliveryTone('pending'), 'amber');
  assert.equal(deliveryTone('weird'), 'muted');
  assert.equal(deliveryLabel({ status: 'delivered', attempts: 1 }), 'Delivered');
  assert.equal(deliveryLabel({ status: 'delivered', attempts: 3 }), 'Delivered after 3 tries');
  assert.equal(deliveryLabel({ status: 'retrying', attempts: 2 }), 'Retrying (2 so far)');
  assert.equal(deliveryLabel({ status: 'failed', attempts: 8 }), 'Failed after 8 tries');
  assert.equal(deliveryLabel({ status: 'pending', attempts: 0 }), 'Waiting to send');
  assert.deepEqual(summarizeDeliveries([{ status: 'delivered' }, { status: 'failed' }, { status: 'retrying' }, { status: 'pending' }]), { delivered: 1, failed: 1, waiting: 2 });
});
