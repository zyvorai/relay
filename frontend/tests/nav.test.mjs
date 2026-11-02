import test from 'node:test';
import assert from 'node:assert/strict';
import {
  SUBNAV_ITEMS,
  ADMIN_SUBNAV_ITEMS,
  SUPERADMIN_SUBNAV_ITEMS,
  CONTROL_LOOP_STAGES,
  getSubnavItems,
  getCommandPaletteItems,
} from '../src/lib/nav.js';

test('operators see the base screens only', () => {
  assert.deepEqual(getSubnavItems(false, false), SUBNAV_ITEMS);
});

test('admins additionally see settings and onboarding', () => {
  const ids = getSubnavItems(true, false).map((i) => i.id);
  assert.deepEqual(ids, [...SUBNAV_ITEMS, ...ADMIN_SUBNAV_ITEMS].map((i) => i.id));
  assert.ok(ids.includes('settings') && ids.includes('onboarding'));
});

test('superadmin sees only the tenant registry, even if also flagged admin', () => {
  assert.deepEqual(getSubnavItems(true, true), SUPERADMIN_SUBNAV_ITEMS);
  assert.deepEqual(getSubnavItems(false, true).map((i) => i.id), ['tenants']);
});

test('screen ids are unique across every audience', () => {
  const all = [...SUBNAV_ITEMS, ...ADMIN_SUBNAV_ITEMS, ...SUPERADMIN_SUBNAV_ITEMS].map((i) => i.id);
  assert.equal(new Set(all).size, all.length);
});

test('control loop covers accept through verify in order', () => {
  assert.deepEqual(CONTROL_LOOP_STAGES.map((s) => s.id), ['accept', 'notify', 'ack', 'act', 'verify']);
});

test('palette items route through go() and goEvents()', () => {
  const calls = [];
  const items = getCommandPaletteItems({
    isAdmin: false,
    isSuperAdmin: false,
    go: (id) => calls.push(['go', id]),
    goEvents: (f) => calls.push(['events', f]),
  });
  items.find((i) => i.id === 'dlq').onSelect();
  items.find((i) => i.id === 'attention').onSelect();
  items.find((i) => i.id === 'failed').onSelect();
  assert.deepEqual(calls, [['go', 'dlq'], ['events', 'attention'], ['events', 'failed']]);
  assert.ok(items.every((i) => i.label && i.group));
});

test('superadmin palette has no tenant-scoped event shortcuts', () => {
  const items = getCommandPaletteItems({ isAdmin: true, isSuperAdmin: true, go() {}, goEvents() {} });
  assert.deepEqual(items.map((i) => i.id), ['tenants']);
});
