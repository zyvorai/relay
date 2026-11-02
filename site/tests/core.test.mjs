import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
const core = createRequire(import.meta.url)('../js/core.js');

const cmds = [['Overview'], ['Reliability'], ['Console demo'], ['Toggle theme']];

test('filterCommands is case-insensitive and trims', () => {
  assert.deepEqual(core.filterCommands(cmds, '  CON ').map((c) => c[0]), ['Console demo']);
  assert.equal(core.filterCommands(cmds, '').length, 4);
  assert.equal(core.filterCommands(cmds, 'zzz').length, 0);
  assert.equal(core.filterCommands(cmds, undefined).length, 4);
});

test('moveSelection wraps and never yields NaN on empty lists', () => {
  assert.equal(core.moveSelection(0, 3, 1), 1);
  assert.equal(core.moveSelection(2, 3, 1), 0);
  assert.equal(core.moveSelection(0, 3, -1), 2);
  assert.equal(core.moveSelection(0, 0, 1), 0);
  assert.equal(core.moveSelection(5, 0, -1), 0);
});

test('clampSelection keeps selection in range', () => {
  assert.equal(core.clampSelection(9, 3), 2);
  assert.equal(core.clampSelection(-4, 3), 0);
  assert.equal(core.clampSelection(1, 0), 0);
});

test('easeOutCubic is monotonic and bounded', () => {
  assert.equal(core.easeOutCubic(0), 0);
  assert.equal(core.easeOutCubic(1), 1);
  assert.equal(core.easeOutCubic(2), 1);
  assert.equal(core.easeOutCubic(-1), 0);
  assert.ok(core.easeOutCubic(0.5) > core.easeOutCubic(0.25));
});

test('eventOutcome honours the failure rate', () => {
  assert.equal(core.eventOutcome(0.05), 'dlq');
  assert.equal(core.eventOutcome(0.5), 'verified');
  assert.equal(core.eventOutcome(0.5, 0.9), 'dlq');
  assert.equal(core.eventOutcome(0.0, 0), 'verified');
});

test('formatCount formats with decimals', () => {
  assert.equal(core.formatCount(99.99, 1, 2), '99.99');
  assert.equal(core.formatCount(4, 0, 0), '0');
  assert.equal(core.formatCount(4, 1), '4');
});
