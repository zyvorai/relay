// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import test from 'node:test';
import assert from 'node:assert/strict';
import { activeKeyCount, buildCreateBody, keyStatus, relativeWhen } from '../src/utils/apikeys.mjs';

const NOW = Date.parse('2026-11-03T12:00:00Z');
const iso = (offsetSeconds) => new Date(NOW + offsetSeconds * 1000).toISOString();

test('keyStatus: active, expired, revoked, and revoked wins', () => {
  assert.equal(keyStatus({}, NOW), 'active');
  assert.equal(keyStatus({ expires_at: iso(3600) }, NOW), 'active');
  assert.equal(keyStatus({ expires_at: iso(-1) }, NOW), 'expired');
  assert.equal(keyStatus({ revoked_at: iso(-60) }, NOW), 'revoked');
  assert.equal(keyStatus({ revoked_at: iso(-60), expires_at: iso(-30) }, NOW), 'revoked');
  assert.equal(keyStatus(undefined, NOW), 'active');
});

test('activeKeyCount ignores revoked and expired keys', () => {
  const keys = [{}, { revoked_at: iso(-1) }, { expires_at: iso(-1) }, { expires_at: iso(86400) }];
  assert.equal(activeKeyCount(keys, NOW), 2);
  assert.equal(activeKeyCount(undefined, NOW), 0);
});

test('relativeWhen formats past and future, and missing values', () => {
  assert.equal(relativeWhen(undefined, NOW), 'never');
  assert.equal(relativeWhen('not a date', NOW), 'never');
  assert.equal(relativeWhen(undefined, NOW, { never: 'no expiry' }), 'no expiry');
  assert.equal(relativeWhen(iso(-10), NOW), 'just now');
  assert.equal(relativeWhen(iso(-5 * 60), NOW), '5m ago');
  assert.equal(relativeWhen(iso(-3 * 3600), NOW), '3h ago');
  assert.equal(relativeWhen(iso(-2 * 86400), NOW), '2d ago');
  assert.equal(relativeWhen(iso(12 * 86400), NOW), 'in 12d');
  assert.equal(relativeWhen(iso(90), NOW), 'in 1m');
});

test('buildCreateBody trims the name and validates the form', () => {
  assert.deepEqual(buildCreateBody({ name: '  sensor-gw ', role: 'operator', days: 90 }), {
    body: { name: 'sensor-gw', role: 'operator', expires_in_days: 90 },
  });
  assert.deepEqual(buildCreateBody({ name: 'x', role: 'viewer', days: 0 }).body, { name: 'x', role: 'viewer', expires_in_days: 0 });
  assert.match(buildCreateBody({ name: '   ', role: 'viewer', days: 0 }).error, /name/i);
  assert.match(buildCreateBody({ name: 'a'.repeat(65), role: 'viewer', days: 0 }).error, /64/);
  assert.match(buildCreateBody({ name: 'x', role: 'super_admin', days: 0 }).error, /role/i);
  assert.match(buildCreateBody({ name: 'x', role: '', days: 0 }).error, /role/i);
  assert.equal(buildCreateBody({ name: 'x', role: 'viewer', days: 'oops' }).body.expires_in_days, 0);
});
