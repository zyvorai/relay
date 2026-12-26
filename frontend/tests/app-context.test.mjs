// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
//
// Exercises AppContext.js's tenant/category CRUD-and-purge callbacks and
// the login/logout session lifecycle. Requires the JSX loader registered
// via `--import ./tests/jsx-loader.mjs` (see package.json's test script) —
// AppContext.js itself contains JSX (`<AppContext.Provider>`).

import test from 'node:test';
import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { AppProvider, useApp } from '../src/state/AppContext.js';

// Required by React 18+ for act() to work outside a recognized test
// framework (react-test-renderer doesn't set this on its own).
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

// Routes fetch calls by "METHOD path" prefix to a canned responder. Falls
// back to a generic empty-ish 200 so the background refresh/pingReady/
// openStream calls AppContext fires on every render never throw
// unhandled — tests assert on the specific call(s) they care about via
// `calls`, not on every background request.
function withRoutedFetch(routes, run) {
  const calls = [];
  const original = global.fetch;
  global.fetch = async (url, options = {}) => {
    const method = options.method || 'GET';
    const u = new URL(url);
    const path = u.pathname + u.search;
    calls.push({ method, path, body: options.body });
    for (const [match, responder] of routes) {
      if (path.startsWith(match)) {
        const { status = 200, body = {} } = await responder({ method, path, body: options.body }, calls.length);
        return { ok: status >= 200 && status < 300, status, text: async () => JSON.stringify(body) };
      }
    }
    // Generic fallback for dashboard/events/policies/categories/scenarios/
    // providers/readyz/stream — enough shape for AppContext not to throw.
    if (path === '/v1/stream') return { ok: false, status: 404, text: async () => '' };
    if (path.startsWith('/v1/') || path === '/readyz') {
      return { ok: true, status: 200, text: async () => JSON.stringify({ items: [], templates: [] }) };
    }
    return { ok: true, status: 200, text: async () => '{}' };
  };
  return run(calls).finally(() => {
    global.fetch = original;
  });
}

let latest;
function Harness() {
  latest = useApp();
  return null;
}

async function renderApp() {
  let renderer;
  await act(async () => {
    renderer = create(React.createElement(AppProvider, null, React.createElement(Harness)));
  });
  return renderer;
}

test('login() sets session from the server response, logout() revokes and clears it', () =>
  withRoutedFetch(
    [
      [
        '/v1/auth/login',
        () => ({ body: { token: 'tok-abc', user: { username: 'demo', role: 'admin', tenant: 'acme' } } }),
      ],
      ['/v1/auth/logout', () => ({ body: { ok: true } })],
    ],
    async (calls) => {
      const renderer = await renderApp();
      try {
        assert.equal(latest.session, null);

        await act(async () => {
          await latest.login('demo', 'demo', 'acme');
        });
        assert.equal(latest.session.username, 'demo');
        assert.equal(latest.session.tenant, 'acme');
        assert.equal(latest.session.token, 'tok-abc');

        const loginCall = calls.find((c) => c.path === '/v1/auth/login');
        assert.deepEqual(JSON.parse(loginCall.body), { username: 'demo', password: 'demo', tenant: 'acme' });

        await act(() => {
          latest.logout();
        });
        assert.equal(latest.session, null);
        const logoutCall = calls.find((c) => c.path === '/v1/auth/logout');
        assert.ok(logoutCall, 'logout() must call POST /v1/auth/logout');
      } finally {
        await act(async () => renderer.unmount());
      }
    },
  ));

test('login() surfaces the server error and leaves session null on failure', () =>
  withRoutedFetch([['/v1/auth/login', () => ({ status: 401, body: { error: 'invalid credentials' } })]], async () => {
    const renderer = await renderApp();
    try {
      let ok;
      await act(async () => {
        ok = await latest.login('demo', 'wrong');
      });
      assert.equal(ok, false);
      assert.equal(latest.session, null);
      assert.equal(latest.error, 'invalid credentials');
    } finally {
      await act(async () => renderer.unmount());
    }
  }));

test('putTenant() calls PUT /v1/tenants/{id} and surfaces the response', () =>
  withRoutedFetch(
    [['/v1/tenants/acme', () => ({ body: { id: 'acme', name: 'Acme' } })]],
    async (calls) => {
      const renderer = await renderApp();
      try {
        let result;
        await act(async () => {
          result = await latest.putTenant({ id: 'acme', name: 'Acme' });
        });
        assert.deepEqual(result, { id: 'acme', name: 'Acme' });
        const call = calls.find((c) => c.path === '/v1/tenants/acme' && c.method === 'PUT');
        assert.ok(call, 'putTenant must PUT /v1/tenants/acme');
        assert.equal(latest.loading, false);
      } finally {
        await act(async () => renderer.unmount());
      }
    },
  ));

test('purgeTenant() and deleteTenant() send the confirm body and clear loading afterward', () =>
  withRoutedFetch(
    [
      ['/v1/tenants/acme/purge', () => ({ body: { purged: true } })],
      ['/v1/tenants/beta', () => ({ body: { deleted: true } })],
    ],
    async (calls) => {
      const renderer = await renderApp();
      try {
        await act(async () => {
          await latest.purgeTenant('acme');
        });
        const purgeCall = calls.find((c) => c.path === '/v1/tenants/acme/purge');
        assert.deepEqual(JSON.parse(purgeCall.body), { confirm: 'acme' });
        assert.equal(latest.loading, false);

        await act(async () => {
          await latest.deleteTenant('beta');
        });
        const deleteCall = calls.find((c) => c.path === '/v1/tenants/beta' && c.method === 'DELETE');
        assert.deepEqual(JSON.parse(deleteCall.body), { confirm: 'beta' });
        assert.equal(latest.loading, false);
      } finally {
        await act(async () => renderer.unmount());
      }
    },
  ));

test('purgeCategory() sets error and rethrows on failure, resetting loading', () =>
  withRoutedFetch(
    [['/v1/categories/cat_farm/purge', () => ({ status: 500, body: { error: 'purge failed' } })]],
    async () => {
      const renderer = await renderApp();
      try {
        let caught;
        await act(async () => {
          try {
            await latest.purgeCategory('cat_farm');
          } catch (e) {
            caught = e;
          }
        });
        assert.equal(caught?.message, 'purge failed');
        assert.equal(latest.error, 'purge failed');
        assert.equal(latest.loading, false);
      } finally {
        await act(async () => renderer.unmount());
      }
    },
  ));

test('applyCategory() and purgeCategory() succeed and clear loading', () =>
  withRoutedFetch(
    [
      ['/v1/categories/cat_farm/apply', () => ({ body: { policy: 'ok', action_target: 'ok' } })],
      ['/v1/categories/cat_farm/purge', () => ({ body: { policy: 'ok', events_deleted: 3 } })],
    ],
    async (calls) => {
      const renderer = await renderApp();
      try {
        let applyResult;
        await act(async () => {
          applyResult = await latest.applyCategory('cat_farm');
        });
        assert.deepEqual(applyResult, { policy: 'ok', action_target: 'ok' });

        let purgeResult;
        await act(async () => {
          purgeResult = await latest.purgeCategory('cat_farm');
        });
        assert.deepEqual(purgeResult, { policy: 'ok', events_deleted: 3 });
        assert.equal(latest.loading, false);

        assert.ok(calls.some((c) => c.path === '/v1/categories/cat_farm/apply' && c.method === 'POST'));
        assert.ok(calls.some((c) => c.path === '/v1/categories/cat_farm/purge' && c.method === 'POST'));
      } finally {
        await act(async () => renderer.unmount());
      }
    },
  ));
