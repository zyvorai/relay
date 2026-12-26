// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { formatDuration, formatRate, insightCards, dailyMax } from '../src/utils/insights.mjs';

test('formatDuration', () => {
  assert.equal(formatDuration(45), '45s');
  assert.equal(formatDuration(60), '1m');
  assert.equal(formatDuration(125), '2m 5s');
  assert.equal(formatDuration(3600), '1h');
  assert.equal(formatDuration(3 * 3600 + 20 * 60), '3h 20m');
  assert.equal(formatDuration(50 * 3600), '2d 2h');
});

test('no data is never shown as zero', () => {
  assert.equal(formatDuration(0, 0), 'no data');
  assert.equal(formatDuration(undefined, 3), 'no data');
  assert.equal(formatRate(null), 'no data');
  assert.equal(formatRate(0), '0%');
  assert.equal(formatRate(2 / 3), '67%');
});

test('insightCards reads a report and explains empty ones', () => {
  const full = insightCards({
    mtta: { n: 4, p50_seconds: 120, p90_seconds: 600 }, mttr: { n: 2, p50_seconds: 1200, p90_seconds: 1800 },
    ack_rate: 0.75, verify_rate: null,
  });
  assert.deepEqual(full.map((c) => c.id), ['mtta', 'mttr', 'ack', 'verify']);
  assert.equal(full[0].value, '2m');
  assert.match(full[0].hint, /median of 4/);
  assert.equal(full[2].value, '75%');
  assert.equal(full[3].value, 'no data');
  const empty = insightCards({ mtta: { n: 0 }, mttr: { n: 0 }, ack_rate: null, verify_rate: null });
  assert.equal(empty[0].value, 'no data');
  assert.match(empty[0].hint, /nobody has acknowledged/);
  assert.deepEqual(insightCards(null), []);
});

test('dailyMax is at least 1', () => {
  assert.equal(dailyMax([]), 1);
  assert.equal(dailyMax([{ events: 0 }]), 1);
  assert.equal(dailyMax([{ events: 3 }, { events: 9 }]), 9);
});
