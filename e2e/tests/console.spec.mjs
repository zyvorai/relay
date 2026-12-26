// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import { test, expect } from '@playwright/test';
import http from 'node:http';
import { createHmac } from 'node:crypto';

const USER = process.env.REVATI_DEMO_USER || 'demo';
const PASS = process.env.REVATI_DEMO_PASSWORD || 'demo';

let eventType = '';

async function signIn(page) {
  await page.goto('/');
  await page.getByPlaceholder('demo').fill(USER);
  await page.getByRole('button', { name: /continue/i }).click();
  await page.getByPlaceholder('Enter your password').fill(PASS);
  await page.getByRole('button', { name: /^sign in/i }).click();
  await expect(page.getByLabel('Events', { exact: true }).first()).toBeVisible();
}

// Top navigation links carry the screen name as their aria-label.
async function goTo(page, label) {
  await page.getByLabel(label, { exact: true }).first().click();
}

test.beforeAll(async ({ request }) => {
  // Seed through the public API: one critical event, approved so the action runs.
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  expect(login.ok()).toBeTruthy();
  const { token } = await login.json();
  const auth = { Authorization: `Bearer ${token}` };

  const sim = await request.post('/v1/simulate/irrigation-critical', { headers: auth });
  expect(sim.ok()).toBeTruthy();
  const { event } = await sim.json();
  eventType = event.type;
  const ack = await request.post(`/v1/events/${event.id}/ack`, {
    headers: auth,
    data: { decision: 'approve', note: 'e2e' },
  });
  expect(ack.ok()).toBeTruthy();
  // Wait for the control loop to finish so the Actions screen has a row.
  await expect
    .poll(async () => (await (await request.get(`/v1/events/${event.id}`, { headers: auth })).json()).event.state, {
      timeout: 60_000,
    })
    .toBe('verified');
});

test('signs in and lands on the console', async ({ page }) => {
  await signIn(page);
  for (const label of ['Events', 'DLQ', 'Actions']) {
    await expect(page.getByLabel(label, { exact: true }).first()).toBeVisible();
  }
});

test('rejects a wrong password', async ({ page }) => {
  await page.goto('/');
  await page.getByPlaceholder('demo').fill(USER);
  await page.getByRole('button', { name: /continue/i }).click();
  await page.getByPlaceholder('Enter your password').fill('not-the-password');
  await page.getByRole('button', { name: /^sign in/i }).click();
  await expect(page.getByLabel('Events', { exact: true })).toHaveCount(0);
  await expect(page.getByPlaceholder('Enter your password')).toBeVisible();
});

test('events: search filters the list and a row opens its detail', async ({ page }) => {
  await signIn(page);
  await goTo(page, 'Events');
  const search = page.getByRole('textbox', { name: 'Search events' });
  await expect(search).toBeVisible();

  await search.fill(eventType);
  const row = page.getByRole('button', { name: new RegExp(eventType, 'i') }).first();
  await expect(row).toBeVisible();

  await search.fill('zz-no-such-event-zz');
  await expect(page.getByText('Nothing in this view')).toBeVisible();

  await search.fill(eventType);
  await page.getByRole('button', { name: new RegExp(eventType, 'i') }).first().click();
  await expect(page.getByText('Timeline', { exact: true })).toBeVisible();
  await expect(page.getByRole('button', { name: 'Copy JSON' })).toBeVisible();
  await page.getByRole('button', { name: 'Back' }).click();
  await expect(search).toBeVisible();
});

test('events: CSV export downloads a file', async ({ page }) => {
  await signIn(page);
  await goTo(page, 'Events');
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Export CSV' }).click();
  expect((await download).suggestedFilename()).toMatch(/\.csv$/);
});

test('actions: the executed action is listed and links to its event', async ({ page }) => {
  await signIn(page);
  await goTo(page, 'Actions');
  // Page titles are plain text, not headings; assert on the content instead.
  await expect(page.getByRole('button', { name: 'Open event' }).first()).toBeVisible();
  await expect(page.getByText('No actions yet')).toHaveCount(0);
});

test('settings: the effective environment is shown and never includes secrets', async ({ page }) => {
  await signIn(page);
  await goTo(page, 'Settings');
  await page.getByRole('button', { name: 'Effective environment', exact: true }).click();
  await page.getByRole('button', { name: 'Show environment' }).click();
  const env = page.getByLabel('Effective environment variables');
  await expect(env).toContainText('REVATI_STORAGE=memory');
  await expect(env).not.toContainText('REVATI_JWT_SECRET');
  await expect(env).not.toContainText('SMTP_PASSWORD');
  await page.getByRole('button', { name: 'Hide environment' }).click();
  await expect(env).toHaveCount(0);
});

test('settings: create an API key, use it, then revoke it', async ({ page, request }) => {
  await signIn(page);
  await goTo(page, 'Settings');
  await page.getByRole('button', { name: 'API keys', exact: true }).click();
  await page.getByLabel('KEY NAME', { exact: true }).fill('e2e-gateway');
  await page.getByRole('radio', { name: 'Viewer' }).click();
  await page.getByRole('button', { name: 'Create API key' }).click();

  const shown = page.getByLabel('New API key', { exact: true });
  await expect(shown).toContainText('zrk_');
  const key = (await shown.textContent()).match(/zrk_[0-9a-f]{8}_[A-Za-z0-9_-]+/)[0];
  const auth = { Authorization: `Bearer ${key}` };

  // The key works for what a viewer may do, not for what it may not, and cannot manage keys.
  expect((await request.get('/v1/events', { headers: auth })).status()).toBe(200);
  expect((await request.post('/v1/events', { headers: auth, data: { type: 'x', idempotency_key: 'e2e-key-1' } })).status()).toBe(403);
  expect((await request.get('/v1/api-keys', { headers: auth })).status()).toBe(403);

  // The list shows the key but never its secret.
  const row = page.getByLabel('API key e2e-gateway, active', { exact: true });
  await expect(row).toBeVisible();
  // zrk_ + 8 hex id + _ = 13 characters; the secret (which may contain '_') is the rest.
  await expect(row).not.toContainText(key.slice(13));

  await row.getByRole('button', { name: 'Revoke' }).click();
  await page.getByRole('button', { name: 'CONFIRM' }).click();
  await expect(page.getByText('API key revoked')).toBeVisible();
  expect((await request.get('/v1/events', { headers: auth })).status()).toBe(401);
});

test('policies: a payload schema rejects bad events and accepts good ones', async ({ page, request }) => {
  await signIn(page);
  await goTo(page, 'Policies');
  await page.getByRole('button', { name: '+ New policy' }).click();
  await page.getByLabel('NAME', { exact: true }).fill('E2E schema policy');
  await page.getByLabel('EVENT TYPES (comma-separated)', { exact: true }).fill('e2e.schema.test');
  await page.getByRole('button', { name: 'Advanced', exact: true }).click();
  const schema = page.getByLabel(/PAYLOAD SCHEMA/);

  // Broken JSON is caught in the form and nothing is saved.
  await schema.fill('{oops');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await expect(page.getByRole('alert').filter({ hasText: 'Not valid JSON' })).toBeVisible();

  await schema.fill('{"type":"object","required":["zone"],"properties":{"zone":{"type":"string"}}}');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await page.getByRole('button', { name: 'E2E schema policy', exact: true }).click();
  await expect(page.getByText('payload schema', { exact: true })).toBeVisible();

  // The revati now enforces it.
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const post = (key, data) => request.post('/v1/events', { headers: auth, data: { type: 'e2e.schema.test', severity: 'high', idempotency_key: key, data } });
  const bad = await post('schema-bad', { zone: 7 });
  expect(bad.status()).toBe(422);
  expect(JSON.stringify(await bad.json())).toContain('data.zone');
  expect((await post('schema-missing', {})).status()).toBe(422);
  expect((await post('schema-good', { zone: 'A4' })).status()).toBe(202);
});

test('rollback: a failed verification rolls the action back and the console shows it', async ({ page, request }) => {
  test.setTimeout(120_000);
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };

  // The simulator's "verification failure" scenario executes the action but never verifies it.
  const sim = await request.post('/v1/simulate/verification-failure', { headers: auth });
  expect(sim.ok()).toBeTruthy();
  const eventId = (await sim.json()).event.id;
  expect((await request.post(`/v1/events/${eventId}/ack`, { headers: auth, data: { decision: 'approve', note: 'e2e rollback' } })).ok()).toBeTruthy();
  await expect
    .poll(async () => (await (await request.get(`/v1/events/${eventId}`, { headers: auth })).json()).event.state, { timeout: 90_000, intervals: [1000] })
    .toBe('compensated');

  await signIn(page);
  await goTo(page, 'Actions');
  const row = page.getByText(/^Rollback of act_/).first();
  await expect(row).toBeVisible();
  await expect(page.getByText('rolled back').first()).toBeVisible();

  await goTo(page, 'Events');
  await page.getByRole('textbox', { name: 'Search events' }).fill(eventId);
  await expect(page.getByText('ROLLED BACK').first()).toBeVisible();

  // The proof chain tells the whole story in one place.
  await page.getByRole('button', { name: /irrigation\.required/i }).first().click();
  const proof = page.getByLabel('Proof of effect', { exact: true });
  await expect(proof).toContainText('Rolled back: verification failed and the action was undone');
  await expect(proof).toContainText('irrigation.start');
  await expect(proof).toContainText('revati-auto-verify');
  await expect(proof).toContainText('irrigation.stop');
  await expect(proof).toContainText('rolled back');
});

test('policies: a rollback can be set in the form and shows on the card', async ({ page }) => {
  await signIn(page);
  await goTo(page, 'Policies');
  await page.getByRole('button', { name: '+ New policy' }).click();
  await page.getByLabel('NAME', { exact: true }).fill('E2E rollback policy');
  await page.getByLabel('EVENT TYPES (comma-separated)', { exact: true }).fill('e2e.rollback.test');
  await page.getByRole('button', { name: 'Advanced', exact: true }).click();
  // A target without a command is refused with an explanation, nothing is saved.
  await page.getByLabel(/ROLLBACK TARGET/).fill('farm-controller');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await expect(page.getByRole('alert').filter({ hasText: 'needs a command' })).toBeVisible();

  await page.getByLabel(/ROLLBACK COMMAND/).fill('irrigation.stop');
  await page.getByLabel(/ROLLBACK PAYLOAD/).fill('{"zone":"A4"}');

  // A bad verification deadline is explained and nothing is saved.
  const deadline = page.getByLabel(/VERIFICATION DEADLINE/);
  await deadline.fill('soon');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await expect(page.getByRole('alert').filter({ hasText: 'whole number of seconds' })).toBeVisible();

  await deadline.fill('90');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await page.getByRole('button', { name: 'E2E rollback policy', exact: true }).click();
  await expect(page.getByText('rollback: irrigation.stop')).toBeVisible();
  await expect(page.getByText('verify within 1m 30s')).toBeVisible();
});

test('review impact: shows what approving would do without doing it', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const type = 'e2e.impact.test';
  expect((await request.put('/v1/policies/e2e-impact', { headers: auth, data: {
    name: 'E2E impact', event_types: [type], severities: [], initial_channels: ['fcm'], ack_required: true, ack_timeout_seconds: 600,
    max_attempts: 3, enabled: true, require_approval: true, verify_action: false, compensation: { command: 'irrigation.stop' },
  } })).ok()).toBeTruthy();
  const created = await request.post('/v1/events', { headers: auth, data: { type, severity: 'high', idempotency_key: 'impact-1',
    data: { recommended_action: { target: 'farm-controller', command: 'irrigation.start', payload: { zone: 'A4' } } } } });
  const eventId = (await created.json()).event.id;
  const actionsBefore = (await (await request.get('/v1/actions', { headers: auth })).json()).items.length;

  await signIn(page);
  await goTo(page, 'Events');
  await page.getByRole('textbox', { name: 'Search events' }).fill(eventId);
  await page.getByRole('button', { name: new RegExp(type, 'i') }).first().click();
  await page.getByRole('button', { name: 'Review impact' }).click();

  const panel = page.getByLabel('Impact review', { exact: true });
  await expect(panel).toBeVisible();
  await expect(panel).toContainText('irrigation.start on farm-controller');
  await expect(panel).toContainText('"zone":"A4"');
  await expect(panel).toContainText('irrigation.stop on farm-controller runs automatically');
  await expect(panel).toContainText('One operator must approve');
  await expect(panel).toContainText('Nothing verifies this automatically'); // manual verification, no deadline
  await panel.getByRole('button', { name: 'Close' }).click();
  await expect(panel).toHaveCount(0);

  // Reviewing created nothing.
  expect((await (await request.get('/v1/actions', { headers: auth })).json()).items.length).toBe(actionsBefore);
});

test('approval tiers: auto is refused for critical events and a dual approval needs two people', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const admin = { Authorization: `Bearer ${(await login.json()).token}` };

  // --- the form explains the rule before the server has to refuse ---
  await signIn(page);
  await goTo(page, 'Policies');
  await page.getByRole('button', { name: '+ New policy' }).click();
  await page.getByLabel('NAME', { exact: true }).fill('E2E auto policy');
  await page.getByLabel('EVENT TYPES (comma-separated)', { exact: true }).fill('e2e.auto.test');
  await page.getByRole('radio', { name: 'Auto' }).click(); // severities default to "critical, high"
  await page.getByRole('button', { name: 'Save policy' }).click();
  await expect(page.getByRole('alert').filter({ hasText: 'not allowed for critical' })).toBeVisible();
  await page.getByLabel('SEVERITIES (comma-separated)', { exact: true }).fill('info, medium');
  await page.getByRole('button', { name: 'Save policy' }).click();
  await page.getByRole('button', { name: 'E2E auto policy', exact: true }).click();
  await expect(page.getByText('approval: auto')).toBeVisible();

  // --- dual approval: two different people ---
  const type = 'e2e.dual.test';
  expect((await request.put('/v1/policies/e2e-dual', { headers: admin, data: {
    name: 'E2E dual', event_types: [type], severities: [], initial_channels: ['fcm'], ack_required: true, ack_timeout_seconds: 600,
    max_attempts: 3, enabled: true, approval: 'dual',
  } })).ok()).toBeTruthy();
  const created = await request.post('/v1/events', { headers: admin, data: { type, severity: 'critical', idempotency_key: 'dual-ui-1',
    data: { recommended_action: { target: 'farm-controller', command: 'irrigation.start' } } } });
  const eventId = (await created.json()).event.id;
  const actionCount = async () => (await (await request.get('/v1/actions', { headers: admin })).json()).items.length;
  const before = await actionCount();

  await goTo(page, 'Events');
  await page.getByRole('textbox', { name: 'Search events' }).fill(eventId);
  await page.getByRole('button', { name: new RegExp(type, 'i') }).first().click();
  await page.getByRole('button', { name: 'Approve (1 of 2)' }).click();

  await expect(page.getByLabel('Approval progress', { exact: true })).toContainText(`1 of 2 approved (${USER})`);
  await expect(page.getByRole('button', { name: /You approved/ })).toBeDisabled(); // you cannot be your own second approver
  expect(await actionCount()).toBe(before); // one approval does not run a dual action
  await expect(page.getByLabel('Proof of effect', { exact: true })).toContainText('1 more person must approve');

  // A second, different person (an operator API key) approves.
  const key = (await (await request.post('/v1/api-keys', { headers: admin, data: { name: 'e2e-second-approver', role: 'operator' } })).json()).key;
  const second = await request.post(`/v1/events/${eventId}/ack`, { headers: { Authorization: `Bearer ${key}` }, data: { decision: 'approve' } });
  expect(second.ok()).toBeTruthy();
  expect(await actionCount()).toBe(before + 1);
  const detail = await (await request.get(`/v1/events/${eventId}`, { headers: admin })).json();
  expect(detail.approvals.map((a) => a.actor).sort()).toEqual([USER, 'key:e2e-second-approver'].sort());
});

test.describe('DLQ (stubbed queue)', () => {
  const jobs = [
    { id: 'job_e2e_1', kind: 'notify', event_id: 'evt_a', attempts: 5, max_attempts: 5, last_error: 'fcm: unavailable' },
    { id: 'job_e2e_2', kind: 'notify', event_id: 'evt_b', attempts: 5, max_attempts: 5, last_error: 'smtp: timeout' },
  ];

  // A job only reaches the real DLQ after the full retry backoff, which is far
  // too slow for a test — so the queue is stubbed and the calls are recorded.
  async function stubDlq(page, calls) {
    await page.route('**/v1/dlq?*', (r) => r.fulfill({ json: { items: jobs.filter((j) => !calls.done.has(j.id)) } }));
    await page.route(/\/v1\/dlq\/[^/]+\/(replay|resolve)$/, (r) => {
      const [, id, verb] = new URL(r.request().url()).pathname.match(/dlq\/([^/]+)\/(replay|resolve)$/);
      calls.list.push(`${verb}:${id}`);
      if (verb === 'resolve') calls.done.add(id);
      return r.fulfill({ json: {} });
    });
  }

  test('select all, then bulk replay hits every job', async ({ page }) => {
    const calls = { list: [], done: new Set() };
    await stubDlq(page, calls);
    await signIn(page);
    await goTo(page, 'DLQ');
    await expect(page.getByText('fcm: unavailable')).toBeVisible();
    await page.getByRole('checkbox', { name: 'Select all shown jobs' }).click();
    await expect(page.getByText('2 selected')).toBeVisible();
    await page.getByRole('button', { name: 'Replay selected' }).click();
    await expect(page.getByText('2 jobs queued for replay')).toBeVisible();
    expect(calls.list.sort()).toEqual(['replay:job_e2e_1', 'replay:job_e2e_2']);
  });

  test('bulk resolve asks for confirmation and can be cancelled', async ({ page }) => {
    const calls = { list: [], done: new Set() };
    await stubDlq(page, calls);
    await signIn(page);
    await goTo(page, 'DLQ');
    await page.getByRole('checkbox', { name: 'Select job job_e2e_1' }).click();
    await page.getByRole('button', { name: 'Resolve selected' }).click();
    await expect(page.getByRole('alertdialog')).toBeVisible();
    await page.getByRole('button', { name: 'CANCEL' }).click();
    await expect(page.getByRole('alertdialog')).toHaveCount(0);
    expect(calls.list).toEqual([]);

    await page.getByRole('button', { name: 'Resolve selected' }).click();
    await page.getByRole('button', { name: 'CONFIRM' }).click();
    await expect(page.getByText('1 job resolved')).toBeVisible();
    expect(calls.list).toEqual(['resolve:job_e2e_1']);
  });
});

test('settings: create a webhook, send a test, and see the signed delivery', async ({ page }) => {
  // A receiver on loopback (allowed: on-premises receivers live on private addresses).
  const got = [];
  const srv = http.createServer((req, res) => {
    const chunks = [];
    req.on('data', (c) => chunks.push(c));
    req.on('end', () => {
      got.push({ headers: req.headers, body: Buffer.concat(chunks) });
      res.writeHead(200).end('ok');
    });
  });
  await new Promise((r) => srv.listen(0, '127.0.0.1', r));
  const url = `http://127.0.0.1:${srv.address().port}/revati`;
  try {
    await signIn(page);
    await goTo(page, 'Settings');
    await page.getByRole('button', { name: 'Webhooks', exact: true }).click();
    await page.getByLabel('NAME', { exact: true }).fill('e2e-receiver');
    await page.getByLabel('URL', { exact: true }).fill('not a url');
    await page.getByRole('button', { name: 'Create webhook' }).click();
    await expect(page.getByRole('alert').filter({ hasText: 'full URL' })).toBeVisible();

    await page.getByLabel('URL', { exact: true }).fill(url);
    await page.getByRole('button', { name: 'Create webhook' }).click();
    const shown = page.getByLabel('New webhook secret', { exact: true });
    await expect(shown).toContainText('whsec_');
    const secret = (await shown.textContent()).match(/whsec_[A-Za-z0-9+/=]+/)[0];

    const row = page.getByLabel('Webhook e2e-receiver, on', { exact: true });
    await expect(row).toBeVisible();
    await expect(row).not.toContainText(secret); // the list never shows the secret
    await row.getByRole('button', { name: 'Send test' }).click();
    await expect.poll(() => got.length, { timeout: 30_000 }).toBeGreaterThan(0);

    // The message verifies with the secret that was shown once.
    const m = got[0];
    const mac = createHmac('sha256', Buffer.from(secret.slice(6), 'base64'))
      .update(`${m.headers['webhook-id']}.${m.headers['webhook-timestamp']}.`).update(m.body).digest('base64');
    expect(m.headers['webhook-signature']).toBe(`v1,${mac}`);
    expect(JSON.parse(m.body.toString()).type).toBe('webhook.test');

    await row.getByRole('button', { name: 'Deliveries' }).click();
    await expect(page.getByLabel('Deliveries', { exact: true })).toContainText('Delivered');

    await row.getByRole('button', { name: 'Delete' }).click();
    await page.getByRole('button', { name: 'CONFIRM' }).click();
    await expect(page.getByText('Webhook deleted')).toBeVisible();
  } finally {
    srv.close();
  }
});

test('dashboard: insights show response times, and "no data" is not zero', async ({ page }) => {
  await signIn(page);
  const panel = page.getByLabel('Insights, last 7 days', { exact: true });
  await expect(panel).toBeVisible();
  for (const label of ['Time to acknowledge', 'Time to verified', 'Acknowledged', 'Outcome proven']) {
    await expect(panel).toContainText(new RegExp(label, 'i')); // the panel upper-cases its labels
  }
  // The seeded event was approved and verified, so time-to-verified has a real figure.
  await expect(panel.getByLabel(/^Time to verified: /)).not.toContainText('no data');
});

test('event detail: replaying needs a reason and is recorded', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const type = 'e2e.replay.test';
  expect((await request.put('/v1/policies/e2e-replay', { headers: auth, data: {
    name: 'E2E replay', event_types: [type], severities: [], initial_channels: ['fcm'], ack_required: true, ack_timeout_seconds: 600,
    max_attempts: 3, enabled: true, require_approval: true,
  } })).ok()).toBeTruthy();
  const created = await request.post('/v1/events', { headers: auth, data: { type, severity: 'high', idempotency_key: 'replay-1', data: {} } });
  const eventId = (await created.json()).event.id;

  await signIn(page);
  await goTo(page, 'Events');
  await page.getByRole('textbox', { name: 'Search events' }).fill(eventId);
  await page.getByRole('button', { name: new RegExp(type, 'i') }).first().click();

  const replay = page.getByLabel('Replay', { exact: true });
  await replay.getByRole('button', { name: 'Send notification again' }).click();
  await expect(page.getByText('Say why you are replaying')).toBeVisible();
  // A live event cannot be restarted: the button is offered only for finished events.
  await expect(replay.getByRole('button', { name: 'Run again as new event' })).toHaveCount(0);

  await replay.getByLabel('REPLAY: WHY?', { exact: true }).fill('operator never got the page');
  await replay.getByRole('button', { name: 'Send notification again' }).click();
  await expect(page.getByText('Notification sent again')).toBeVisible();

  const tl = await (await request.get(`/v1/events/${eventId}/timeline`, { headers: auth })).json();
  const entries = Array.isArray(tl) ? tl : tl.items || tl.timeline || [];
  expect(entries.some((a) => a.kind === 'replay' && a.state === 'notify' && /never got the page/.test(a.message))).toBeTruthy();
});

test('on-call: build a rotation, see who is on call, arrange cover, and see it end', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const today = new Date().toISOString().slice(0, 10);
  await signIn(page);
  await goTo(page, 'On-call');

  // People: a malformed contact is refused with a useful message.
  await page.getByLabel('NAME', { exact: true }).first().fill('Ann Lee');
  await page.getByRole('button', { name: 'Add person' }).click();
  await expect(page.getByText('Add at least one way to reach them')).toBeVisible();
  await page.getByLabel(/WAYS TO REACH THEM/).fill('sms=+4915100123');
  await page.getByRole('button', { name: 'Add person' }).click();
  await expect(page.getByText('Person added')).toBeVisible();
  await page.getByLabel('NAME', { exact: true }).first().fill('Bo Park');
  await page.getByLabel(/WAYS TO REACH THEM/).fill('email=bo@example.com');
  await page.getByRole('button', { name: 'Add person' }).click();
  await expect(page.getByLabel('Person Bo Park', { exact: true })).toBeVisible();

  // Addresses are visible to an admin here, but the API masks them for anyone else.
  const key = await request.post('/v1/api-keys', { headers: auth, data: { name: 'e2e-viewer', role: 'viewer' } });
  const viewer = { Authorization: `Bearer ${(await key.json()).key}` };
  const masked = await (await request.get('/v1/contacts', { headers: viewer })).text();
  expect(masked).not.toContain('4915100123');
  expect(masked).toContain('••••');

  // A rotation starting today at 00:00 UTC: Ann (first) is on call.
  const rot = page.getByLabel('New rotation', { exact: true });
  await rot.getByLabel('SCHEDULE NAME').fill('E2E rota');
  await rot.getByRole('checkbox', { name: 'Ann Lee' }).click();
  await rot.getByRole('checkbox', { name: /Bo Park/ }).click();
  await rot.getByLabel('ROTATE EVERY').fill('1');
  await rot.getByLabel('FIRST PERSON STARTS (DATE)').fill(today);
  await rot.getByLabel('FIRST PERSON STARTS (LOCAL TIME)').fill('00:00');
  await rot.getByRole('button', { name: 'Create rotation' }).click();
  await expect(page.getByText('Rotation created')).toBeVisible();

  const card = page.getByLabel('Schedule E2E rota', { exact: true });
  await expect(card.getByLabel('On call now')).toHaveText('Ann Lee is on call');

  // Cover: Bo takes over for today; the card and the API agree. Then remove it.
  await card.getByRole('button', { name: 'Arrange cover' }).click();
  const form = card.getByLabel('Arrange cover', { exact: true });
  await form.getByRole('radio', { name: 'Bo Park' }).click();
  await form.getByLabel('FROM DATE').fill(today);
  await form.getByLabel('FROM TIME').fill('00:00');
  await form.getByLabel('TO DATE').fill(new Date(Date.now() + 2 * 86400000).toISOString().slice(0, 10));
  await form.getByLabel('TO TIME').fill('00:00');
  await form.getByRole('button', { name: 'Arrange cover' }).click();
  await expect(page.getByText('Cover arranged')).toBeVisible();
  await expect(card.getByLabel('On call now')).toHaveText('Bo Park is on call');
  const now = await (await request.get('/v1/schedules/e2e-rota/oncall', { headers: auth })).json();
  expect(now.on_call.source).toBe('override');
  await card.getByLabel('Overrides').getByRole('button', { name: 'Remove' }).click();
  await expect(card.getByLabel('On call now')).toHaveText('Ann Lee is on call');

  // Quiet hours are saved, and survive switching the person off and on.
  const ann = page.getByLabel('Person Ann Lee', { exact: true });
  await ann.getByRole('button', { name: 'Quiet hours' }).click();
  await ann.getByRole('button', { name: 'Save quiet hours' }).click();
  await expect(ann.getByText('Quiet 22:00 to 07:00, UTC')).toBeVisible();
  await ann.getByRole('button', { name: 'Turn off' }).click();
  await page.getByLabel('Person Ann Lee, off', { exact: true }).getByRole('button', { name: 'Turn on' }).click();
  await expect(ann.getByText('Quiet 22:00 to 07:00, UTC')).toBeVisible();

  // The calendar address can be fetched and really serves a calendar.
  await card.getByRole('button', { name: 'Add to calendar' }).click();
  const address = (await card.getByLabel('Calendar address').getByText(/\/v1\/calendar\//).textContent()).trim();
  const feed = await request.get(new URL(address).pathname);
  expect(await feed.text()).toContain('BEGIN:VCALENDAR');

  // A policy cannot point at something that does not exist; once it points at the schedule, the
  // schedule cannot be deleted from under it.
  const policy = { name: 'E2E on-call', event_types: ['e2e.oncall.test'], severities: [], initial_channels: ['fcm'], ack_required: true, ack_timeout_seconds: 600, max_attempts: 3, enabled: true };
  expect((await request.put('/v1/policies/e2e-oncall', { headers: auth, data: { ...policy, initial_targets: [{ kind: 'schedule', id: 'ghost' }] } })).status()).toBe(400);
  expect((await request.put('/v1/policies/e2e-oncall', { headers: auth, data: { ...policy, initial_targets: [{ kind: 'schedule', id: 'e2e-rota' }] } })).ok()).toBeTruthy();
  expect((await request.delete('/v1/schedules/e2e-rota', { headers: auth })).status()).toBe(409);
});

test('silences: preview what a silence covers, mute it, see the reason on the event, then end it', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const type = 'e2e.silence.test';
  expect((await request.put('/v1/policies/e2e-silence', { headers: auth, data: {
    name: 'E2E silence', event_types: [type], severities: [], initial_channels: ['fcm'], ack_required: true, ack_timeout_seconds: 600, max_attempts: 3, enabled: true,
  } })).ok()).toBeTruthy();
  // One event already exists that the silence would cover.
  expect((await request.post('/v1/events', { headers: auth, data: { type, severity: 'high', idempotency_key: 'sil-existing', tags: { site: 'e2e-quiet' }, data: {} } })).ok()).toBeTruthy();

  await signIn(page);
  await goTo(page, 'Silences');
  const form = page.getByLabel('New silence', { exact: true });
  await form.getByLabel(/WHAT TO MUTE/).fill('tag.site=e2e-quiet');
  await form.getByRole('button', { name: 'Mute' }).click();
  await expect(page.getByText('Say why')).toBeVisible();
  await form.getByLabel('WHY', { exact: true }).fill('e2e cable work');
  await form.getByRole('button', { name: 'See what it would cover' }).click();
  await expect(page.getByLabel('Silence preview')).toContainText('Would cover 1 event');
  await form.getByRole('button', { name: 'Mute' }).click();
  await expect(page.getByText('Silence created')).toBeVisible();

  const row = page.getByLabel(/^Silence tag\.site=e2e-quiet, active$/);
  await expect(row).toContainText('e2e cable work');

  // A new event for that site is accepted but nobody is paged, and the console says why.
  const created = await request.post('/v1/events', { headers: auth, data: { type, severity: 'high', idempotency_key: 'sil-new', tags: { site: 'e2e-quiet' }, data: {} } });
  const id = (await created.json()).event.id;
  await expect.poll(async () => (await (await request.get(`/v1/events/${id}`, { headers: auth })).json()).event.state, { timeout: 30_000 }).toBe('suppressed');
  await goTo(page, 'Events');
  await page.getByRole('textbox', { name: 'Search events' }).fill(id);
  await page.getByRole('button', { name: new RegExp(type, 'i') }).first().click();
  const why = page.getByLabel('Why nobody was paged', { exact: true });
  await expect(why).toContainText('Nobody was paged for this event');
  await expect(why).toContainText('e2e cable work');

  // End the silence; the next event pages.
  await goTo(page, 'Silences');
  await page.getByLabel(/^Silence tag\.site=e2e-quiet, active$/).getByRole('button', { name: 'End now' }).click();
  await expect(page.getByText('Silence ended')).toBeVisible();
  const after = await request.post('/v1/events', { headers: auth, data: { type, severity: 'high', idempotency_key: 'sil-after', tags: { site: 'e2e-quiet' }, data: {} } });
  const afterId = (await after.json()).event.id;
  await expect.poll(async () => (await (await request.get(`/v1/events/${afterId}`, { headers: auth })).json()).notifications.length, { timeout: 30_000 }).toBeGreaterThan(0);
});

test('an automatic approval picked for review can be checked in the console', async ({ page, request }) => {
  const login = await request.post('/v1/auth/login', { data: { username: USER, password: PASS } });
  const auth = { Authorization: `Bearer ${(await login.json()).token}` };
  const put = await request.put('/v1/policies/e2e-review', {
    headers: auth,
    data: { name: 'E2E review', event_types: ['e2e.review.test'], severities: ['info'], initial_channels: ['fcm'], approval: 'auto', labels: { review_sample_percent: '100' }, max_attempts: 3, enabled: true },
  });
  expect(put.ok()).toBeTruthy();
  const sent = await request.post('/v1/events', {
    headers: auth,
    data: { idempotency_key: `e2e-review-${Date.now()}`, type: 'e2e.review.test', severity: 'info', source: 'e2e', data: { recommended_action: { command: 'fan.start', target: 'farm-controller' } } },
  });
  expect(sent.ok()).toBeTruthy();
  await expect.poll(async () => ((await (await request.get('/v1/reviews?status=pending', { headers: auth })).json()).items || []).length).toBeGreaterThan(0);

  await signIn(page);
  await goTo(page, 'Actions');
  await expect(page.getByText('Check 1 automatic approval.')).toBeVisible();
  await page.getByRole('button', { name: 'Looks right' }).click();
  await expect(page.getByText('Check 1 automatic approval.')).toBeHidden();
});
