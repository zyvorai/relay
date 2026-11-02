import test from 'node:test';
import assert from 'node:assert/strict';
import { restartAnimation, prefersReducedMotion, PAGE_IN_CLASS } from '../src/utils/motion.js';

function fakeNode() {
  const set = new Set();
  return {
    offsetWidth: 1,
    classList: { add: (c) => set.add(c), remove: (c) => set.delete(c), has: (c) => set.has(c) },
    set,
  };
}
const win = (reduce) => ({ matchMedia: () => ({ matches: reduce }) });

test('restartAnimation adds the class', () => {
  const n = fakeNode();
  assert.equal(restartAnimation(n, PAGE_IN_CLASS, win(false)), true);
  assert.ok(n.set.has(PAGE_IN_CLASS));
});

test('restartAnimation is a no-op under reduced motion', () => {
  const n = fakeNode();
  assert.equal(restartAnimation(n, PAGE_IN_CLASS, win(true)), false);
  assert.equal(n.set.size, 0);
});

test('restartAnimation tolerates missing nodes and windows', () => {
  assert.equal(restartAnimation(null), false);
  assert.equal(prefersReducedMotion(undefined), false);
});
