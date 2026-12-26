import { test } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';

const html = readFileSync(new URL('../index.html', import.meta.url), 'utf8');

test('every in-page link has a target', () => {
  for (const [, id] of html.matchAll(/href="#([^"]+)"/g)) {
    assert.ok(html.includes(`id="${id}"`), `missing #${id}`);
  }
});

test('every linked repository file exists', () => {
  const links = [...html.matchAll(/zyvor-revati\/blob\/main\/([^"#]+)/g)];
  assert.ok(links.length > 0);
  for (const [, path] of links) {
    assert.ok(existsSync(new URL(`../../${path}`, import.meta.url)), `missing ${path}`);
  }
});
