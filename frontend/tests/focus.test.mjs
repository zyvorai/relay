// Unit tests for src/utils/focus.js (tab trapping helpers).
import test from 'node:test';
import assert from 'node:assert/strict';
import { nextFocusIndex, getFocusable, trapTab } from '../src/utils/focus.js';

test('nextFocusIndex wraps forward and backward', () => {
  assert.equal(nextFocusIndex(0, 3), 1);
  assert.equal(nextFocusIndex(2, 3), 0);
  assert.equal(nextFocusIndex(0, 3, true), 2);
  assert.equal(nextFocusIndex(1, 3, true), 0);
});

test('nextFocusIndex handles empty lists and escaped focus', () => {
  assert.equal(nextFocusIndex(0, 0), -1);
  assert.equal(nextFocusIndex(-1, 3), 0);
  assert.equal(nextFocusIndex(-1, 3, true), 2);
  assert.equal(nextFocusIndex(9, 3), 0);
});

const el = (name, attrs = {}) => ({
  name,
  focused: false,
  focus() { this.focused = true; },
  hasAttribute: (k) => k in attrs,
  getAttribute: (k) => attrs[k] ?? null,
});
const container = (items) => ({ querySelectorAll: () => items });
const ev = (key, shiftKey = false) => ({ key, shiftKey, prevented: false, preventDefault() { this.prevented = true; } });

test('getFocusable skips hidden and aria-hidden nodes', () => {
  const a = el('a'), b = el('b', { hidden: '' }), c = el('c', { 'aria-hidden': 'true' }), d = el('d');
  assert.deepEqual(getFocusable(container([a, b, c, d])).map((x) => x.name), ['a', 'd']);
  assert.deepEqual(getFocusable(null), []);
});

test('trapTab wraps from last to first and first to last', () => {
  const a = el('a'), b = el('b'), c = el('c');
  const box = container([a, b, c]);
  let e = ev('Tab');
  assert.equal(trapTab(e, box, { activeElement: c }), true);
  assert.ok(e.prevented && a.focused);
  e = ev('Tab', true);
  assert.equal(trapTab(e, box, { activeElement: a }), true);
  assert.ok(e.prevented && c.focused);
});

test('trapTab leaves the middle to the browser and ignores other keys', () => {
  const a = el('a'), b = el('b'), c = el('c');
  const box = container([a, b, c]);
  const e = ev('Tab');
  assert.equal(trapTab(e, box, { activeElement: b }), false);
  assert.equal(e.prevented, false);
  assert.equal(trapTab(ev('Enter'), box, { activeElement: c }), false);
});

test('trapTab pulls escaped focus back in and swallows Tab on empty dialogs', () => {
  const a = el('a'), b = el('b');
  const e = ev('Tab');
  assert.equal(trapTab(e, container([a, b]), { activeElement: null }), true);
  assert.ok(a.focused);
  const e2 = ev('Tab');
  assert.equal(trapTab(e2, container([]), { activeElement: null }), true);
  assert.ok(e2.prevented);
});
