// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import test from 'node:test';
import assert from 'node:assert/strict';
import { RelayAPI } from '../src/api/client.js';

// fakeFetch replaces global.fetch for the duration of one test, recording
// every call and returning a canned response. Restored in `finally` so
// tests never leak state into each other.
function withFetch(responder, run) {
  const calls = [];
  const original = global.fetch;
  global.fetch = async (url, options) => {
    calls.push({ url, options });
    const { status = 200, body = {} } = await responder(url, options, calls.length);
    return {
      ok: status >= 200 && status < 300,
      status,
      text: async () => (typeof body === 'string' ? body : JSON.stringify(body)),
    };
  };
  return run(calls).finally(() => {
    global.fetch = original;
  });
}

test('request() sends Authorization only once a token is set', () =>
  withFetch(
    () => ({ status: 200, body: { ok: true } }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.healthz();
      assert.equal(calls[0].options.headers.Authorization, undefined);

      api.setToken('tok-123');
      await api.healthz();
      assert.equal(calls[1].options.headers.Authorization, 'Bearer tok-123');
    },
  ));

test('request() parses a JSON body and returns it', () =>
  withFetch(
    () => ({ status: 200, body: { items: [1, 2, 3] } }),
    async () => {
      const api = new RelayAPI('http://test.local');
      const out = await api.healthz();
      assert.deepEqual(out, { items: [1, 2, 3] });
    },
  ));

test('request() throws with .status and the server error message on non-2xx', () =>
  withFetch(
    () => ({ status: 401, body: { error: 'invalid credentials' } }),
    async () => {
      const api = new RelayAPI('http://test.local');
      await assert.rejects(
        () => api.login('demo', 'wrong'),
        (err) => {
          assert.equal(err.message, 'invalid credentials');
          assert.equal(err.status, 401);
          return true;
        },
      );
    },
  ));

test('request() falls back to {raw: text} for a non-JSON body', () =>
  withFetch(
    () => ({ status: 200, body: 'not json' }),
    async () => {
      const api = new RelayAPI('http://test.local');
      const out = await api.healthz();
      assert.deepEqual(out, { raw: 'not json' });
    },
  ));

test('login() omits tenant from the body when not given, includes it when given', () =>
  withFetch(
    () => ({ status: 200, body: { token: 't' } }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.login('demo', 'demo');
      assert.deepEqual(JSON.parse(calls[0].options.body), { username: 'demo', password: 'demo' });

      await api.login('demo', 'demo', 'acme');
      assert.deepEqual(JSON.parse(calls[1].options.body), { username: 'demo', password: 'demo', tenant: 'acme' });
    },
  ));

test('logout() POSTs to /v1/auth/logout', () =>
  withFetch(
    () => ({ status: 200, body: { ok: true } }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.logout();
      assert.equal(calls[0].url, 'http://test.local/v1/auth/logout');
      assert.equal(calls[0].options.method, 'POST');
    },
  ));

test('purgeTenant() and deleteTenant() send {confirm: id} matching the path id', () =>
  withFetch(
    () => ({ status: 200, body: {} }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.purgeTenant('acme');
      assert.equal(calls[0].url, 'http://test.local/v1/tenants/acme/purge');
      assert.deepEqual(JSON.parse(calls[0].options.body), { confirm: 'acme' });

      await api.deleteTenant('beta');
      assert.equal(calls[1].url, 'http://test.local/v1/tenants/beta');
      assert.equal(calls[1].options.method, 'DELETE');
      assert.deepEqual(JSON.parse(calls[1].options.body), { confirm: 'beta' });
    },
  ));

test('putTenant() PUTs to /v1/tenants/{id} with the tenant body', () =>
  withFetch(
    () => ({ status: 200, body: {} }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.putTenant({ id: 'acme', name: 'Acme', template_id: 'sensors' });
      assert.equal(calls[0].url, 'http://test.local/v1/tenants/acme');
      assert.equal(calls[0].options.method, 'PUT');
      assert.deepEqual(JSON.parse(calls[0].options.body), { id: 'acme', name: 'Acme', template_id: 'sensors' });
    },
  ));

test('applyCategory() and purgeCategory() hit the right category sub-routes', () =>
  withFetch(
    () => ({ status: 200, body: {} }),
    async (calls) => {
      const api = new RelayAPI('http://test.local');
      await api.applyCategory('cat_farm');
      assert.equal(calls[0].url, 'http://test.local/v1/categories/cat_farm/apply');
      assert.equal(calls[0].options.method, 'POST');

      await api.purgeCategory('cat_farm');
      assert.equal(calls[1].url, 'http://test.local/v1/categories/cat_farm/purge');
      assert.deepEqual(JSON.parse(calls[1].options.body), { confirm: 'cat_farm' });
    },
  ));

test('setBaseURL() strips a trailing slash and ignores an empty value', () => {
  const api = new RelayAPI('http://test.local');
  api.setBaseURL('http://other.local/');
  assert.equal(api.baseURL, 'http://other.local');
  api.setBaseURL('');
  assert.equal(api.baseURL, 'http://other.local');
});
