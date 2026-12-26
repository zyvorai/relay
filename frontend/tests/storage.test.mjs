import test from 'node:test';
import assert from 'node:assert/strict';
import {
  loadStoredSession,
  saveStoredSession,
  clearStoredSession,
  jwtExpiryMs,
} from '../src/utils/sessionStorage.js';
import { loadStoredTheme, saveStoredTheme } from '../src/utils/themeStorage.js';

function withStorage(impl, fn) {
  const prev = globalThis.localStorage;
  globalThis.localStorage = impl;
  try {
    return fn();
  } finally {
    if (prev === undefined) delete globalThis.localStorage;
    else globalThis.localStorage = prev;
  }
}
const memory = () => {
  const m = new Map();
  return {
    getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => m.set(k, String(v)),
    removeItem: (k) => m.delete(k),
    _m: m,
  };
};
const throwing = () => ({
  getItem() { throw new Error('denied'); },
  setItem() { throw new Error('denied'); },
  removeItem() { throw new Error('denied'); },
});
const b64url = (o) => Buffer.from(JSON.stringify(o)).toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
const jwt = (payload) => `${b64url({ alg: 'HS256' })}.${b64url(payload)}.sig`;

test('session round-trips through storage and clears', () => {
  withStorage(memory(), () => {
    assert.equal(loadStoredSession(), null);
    saveStoredSession({ token: 't', apiURL: 'http://x' });
    assert.deepEqual(loadStoredSession(), { token: 't', apiURL: 'http://x' });
    clearStoredSession();
    assert.equal(loadStoredSession(), null);
  });
});

test('session helpers are silent no-ops without localStorage', () => {
  const prev = globalThis.localStorage;
  delete globalThis.localStorage;
  try {
    assert.equal(loadStoredSession(), null);
    assert.doesNotThrow(() => saveStoredSession({ a: 1 }));
    assert.doesNotThrow(() => clearStoredSession());
    assert.equal(loadStoredTheme(), null);
    assert.doesNotThrow(() => saveStoredTheme('dark'));
  } finally {
    if (prev !== undefined) globalThis.localStorage = prev;
  }
});

test('storage failures and corrupt data never throw', () => {
  withStorage(throwing(), () => {
    assert.equal(loadStoredSession(), null);
    assert.doesNotThrow(() => saveStoredSession({}));
    assert.doesNotThrow(() => clearStoredSession());
    assert.equal(loadStoredTheme(), null);
    assert.doesNotThrow(() => saveStoredTheme('light'));
  });
  const s = memory();
  s.setItem('revati_session_v1', '{not json');
  withStorage(s, () => assert.equal(loadStoredSession(), null));
});

test('theme only accepts light or dark', () => {
  const s = memory();
  withStorage(s, () => {
    assert.equal(loadStoredTheme(), null);
    saveStoredTheme('dark');
    assert.equal(loadStoredTheme(), 'dark');
    saveStoredTheme('light');
    assert.equal(loadStoredTheme(), 'light');
    s.setItem('revati_theme_v2', 'sepia');
    assert.equal(loadStoredTheme(), null);
  });
});

test('jwtExpiryMs reads exp (seconds) as milliseconds', () => {
  assert.equal(jwtExpiryMs(jwt({ exp: 1893456000 })), 1893456000000);
});

test('jwtExpiryMs returns null for missing, non-numeric or malformed tokens', () => {
  assert.equal(jwtExpiryMs(jwt({ sub: 'demo' })), null);
  assert.equal(jwtExpiryMs(jwt({ exp: '123' })), null);
  assert.equal(jwtExpiryMs('garbage'), null);
  assert.equal(jwtExpiryMs(''), null);
  assert.equal(jwtExpiryMs(undefined), null);
  assert.equal(jwtExpiryMs('a.!!!.c'), null);
});
