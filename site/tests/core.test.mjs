import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';

const core = createRequire(import.meta.url)('../js/core.js');

test('system setting applies when nothing is saved', () => {
  assert.equal(core.effectiveTheme(null, true), 'dark');
  assert.equal(core.effectiveTheme(null, false), 'light');
  assert.equal(core.effectiveTheme('nonsense', true), 'dark');
});

test('a saved choice wins over the system setting', () => {
  assert.equal(core.effectiveTheme('light', true), 'light');
  assert.equal(core.effectiveTheme('dark', false), 'dark');
});

test('the toggle flips the theme', () => {
  assert.equal(core.nextTheme('dark'), 'light');
  assert.equal(core.nextTheme('light'), 'dark');
});
