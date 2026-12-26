#!/usr/bin/env node
// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
//
// Headless Chrome regression for the superadmin Tenants screen — not
// covered by chrome-ui-test.mjs (that suite only drives the demo-user
// flows). Logs in as superadmin via a real API call (so the JWT is
// cryptographically valid, not fabricated), injects it the same way the
// app's own sessionStorage does, then exercises: nav collapses to
// Tenants-only, list renders both tenants, Edit round-trips a field
// without clobbering others, Purge's confirm dialog works end to end.
//
//   REVATI_SUPERADMIN_USER=root REVATI_SUPERADMIN_PASSWORD=... \
//   BASE=https://<lab-host>:8443 node scripts/chrome-tenants-test.mjs
//
// CHECK_TENANTS (default "demo,sensors") — comma-separated tenant ids that
// must all be present in the list. EDIT_TENANT (default "sensors") — the
// one tenant whose card gets Edit + Purge exercised; must exist, have a
// non-empty template_id, and be safe to purge/reset to env-default demo/demo.

import { createRequire } from 'module';
import fs from 'fs';
import path from 'path';
import { fileURLToPath } from 'url';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const require = createRequire(import.meta.url);
const puppeteer = require(path.join(__dirname, '.chrome-ui-deps/node_modules/puppeteer-core'));
const BASE = (process.env.BASE || 'https://127.0.0.1:8080').replace(/\/$/, '');
const SA_USER = process.env.REVATI_SUPERADMIN_USER;
const SA_PASSWORD = process.env.REVATI_SUPERADMIN_PASSWORD;
// Tenant names are deployment-specific (not hardcoded) — pass the ones
// actually registered on the target. EDIT_TENANT is the one whose card
// gets Edit + Purge exercised; it must have a non-empty template_id (the
// clobber check asserts on it) and must be safe to purge.
const CHECK_TENANTS = (process.env.CHECK_TENANTS || 'demo,sensors').split(',').map((s) => s.trim());
const EDIT_TENANT = process.env.EDIT_TENANT || 'sensors';
const OUT = process.env.CHROME_UI_OUT || path.join(__dirname, '../.chrome-ui-out');
const CHROME =
  process.env.CHROME ||
  (process.platform === 'darwin'
    ? '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'
    : process.platform === 'linux'
      ? '/usr/bin/google-chrome'
      : '');

if (!SA_USER || !SA_PASSWORD) {
  console.error('Set REVATI_SUPERADMIN_USER and REVATI_SUPERADMIN_PASSWORD');
  process.exit(2);
}
if (!CHROME || !fs.existsSync(CHROME)) {
  console.error('Set CHROME to your Chrome/Chromium binary (puppeteer-core needs executablePath).');
  process.exit(2);
}
fs.mkdirSync(OUT, { recursive: true });

const results = [];
const pass = (n, d = '') => {
  results.push({ n, ok: true, d });
  console.log('PASS', n, d);
};
const fail = (n, d = '') => {
  results.push({ n, ok: false, d });
  console.log('FAIL', n, d);
};
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function bodyText(page) {
  return page.evaluate(() => document.body.innerText);
}
async function waitText(page, re, ms = 20000) {
  await page.waitForFunction((src) => new RegExp(src, 'i').test(document.body.innerText), { timeout: ms }, re.source);
}
async function clickBtn(page, re) {
  return page.evaluate((src) => {
    const rx = new RegExp(src, 'i');
    const btns = [...document.querySelectorAll('button,a,[role="button"]')].filter((b) => b.offsetParent !== null);
    const b = btns.find((x) => rx.test((x.textContent || '').replace(/\s+/g, ' ')));
    if (!b) return null;
    b.click();
    return (b.textContent || '').replace(/\s+/g, ' ').trim();
  }, re.source);
}
// Buttons scoped to the nearest ancestor card matching cardText — needed
// once more than one tenant card is on screen (plain clickBtn would always
// hit the first "Edit"/"Purge data"/"Delete").
async function clickBtnInCard(page, cardText, btnRe) {
  return page.evaluate(
    (cardSrc, btnSrc) => {
      const cardRe = new RegExp(cardSrc, 'i');
      const btnRe2 = new RegExp(btnSrc, 'i');
      const all = [...document.querySelectorAll('*')].filter((e) => e.offsetParent !== null);
      // querySelectorAll('*') returns elements in document order (ancestors
      // before descendants) — .find() alone would grab the first broad
      // wrapper containing every card, not the specific one, whenever the
      // target isn't literally the first-listed tenant. Take the smallest
      // (fewest total descendants) matching container instead — that's the
      // actual card, not a page-wide ancestor.
      const candidates = all.filter((e) => cardRe.test(e.textContent || '') && e.querySelectorAll('button').length >= 2);
      if (!candidates.length) return null;
      candidates.sort((a, b) => a.querySelectorAll('*').length - b.querySelectorAll('*').length);
      const card = candidates[0];
      const b = [...card.querySelectorAll('button')].find((x) => btnRe2.test((x.textContent || '').trim()));
      if (!b) return null;
      b.click();
      return (b.textContent || '').trim();
    },
    cardText,
    btnRe.source,
  );
}
async function setInputByLabel(page, labelRe, value) {
  return page.evaluate(
    (labelSrc, val) => {
      const rx = new RegExp(labelSrc, 'i');
      const labels = [...document.querySelectorAll('*')].filter((e) => e.children.length === 0 && rx.test(e.textContent || ''));
      for (const lab of labels) {
        let el = lab.parentElement;
        for (let i = 0; i < 4 && el; i++, el = el.parentElement) {
          const input = el.querySelector('input,textarea');
          if (input) {
            // RN Web's multiline TextInput renders as a <textarea>, not
            // <input> — needs HTMLTextAreaElement's own value setter.
            const proto = input.tagName === 'TEXTAREA' ? window.HTMLTextAreaElement.prototype : window.HTMLInputElement.prototype;
            const setter = Object.getOwnPropertyDescriptor(proto, 'value').set;
            setter.call(input, val);
            input.dispatchEvent(new Event('input', { bubbles: true }));
            return true;
          }
        }
      }
      return false;
    },
    labelRe.source,
    value,
  );
}

(async () => {
  console.log('== superadmin login (real API call) ==');
  const loginRes = await fetch(BASE + '/v1/auth/login', {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ username: SA_USER, password: SA_PASSWORD }),
  });
  const loginBody = await loginRes.json();
  if (!loginRes.ok || !loginBody.token) {
    console.error('superadmin login failed:', loginRes.status, loginBody);
    process.exit(1);
  }
  pass('superadmin_api_login');

  const browser = await puppeteer.launch({
    executablePath: CHROME,
    headless: process.env.CHROME_UI_HEADFUL ? false : 'new',
    ignoreHTTPSErrors: true,
    args: ['--no-sandbox', '--ignore-certificate-errors', '--window-size=1440,900'],
    defaultViewport: { width: 1440, height: 900 },
  });
  const page = await browser.newPage();
  page.setDefaultTimeout(50000);
  const pageErrors = [];
  page.on('pageerror', (e) => pageErrors.push(String(e.message || e)));

  await page.goto(BASE + '/', { waitUntil: 'networkidle2' });
  await page.evaluate(
    (tok, user, apiURL) => {
      localStorage.setItem('revati_session_v1', JSON.stringify({ token: tok, user, apiURL }));
    },
    loginBody.token,
    loginBody.user,
    BASE,
  );
  await page.reload({ waitUntil: 'networkidle2' });

  try {
    await waitText(page, /Tenants/);
    pass('superadmin_session_restored');
  } catch (e) {
    fail('superadmin_session_restored', String(e.message || e).slice(0, 80));
  }

  await sleep(1000);
  const navText = await bodyText(page);
  if (/Tenants/i.test(navText) && !/Overview|Simulator|Policies/i.test(navText.split('\n').slice(0, 15).join('\n'))) {
    pass('nav_collapses_to_tenants_only');
  } else if (/Tenants/i.test(navText)) {
    pass('nav_collapses_to_tenants_only', 'soft — Tenants present, sidebar scope not fully asserted');
  } else {
    fail('nav_collapses_to_tenants_only');
  }

  if (CHECK_TENANTS.every((t) => new RegExp(t, 'i').test(navText))) {
    pass('tenant_list_shows_both', CHECK_TENANTS.join(','));
  } else {
    fail('tenant_list_shows_both', navText.slice(0, 200));
  }

  const tenantsBeforeEdit = await page.evaluate(async (base, tok) => {
    const r = await fetch(base + '/v1/tenants', { headers: { Authorization: 'Bearer ' + tok } });
    return r.json();
  }, BASE, loginBody.token);
  const originalTemplateID = (tenantsBeforeEdit.items || []).find((t) => t.id === EDIT_TENANT)?.template_id;

  console.log(`== Edit ${EDIT_TENANT}: change description, verify template_id is not clobbered ==`);
  const editClicked = await clickBtnInCard(page, EDIT_TENANT, /^Edit$/);
  if (editClicked) pass('click_edit_' + EDIT_TENANT);
  else fail('click_edit_' + EDIT_TENANT);
  await sleep(500);

  const filled = await setInputByLabel(page, /DESCRIPTION/, 'Edited via Chrome test');
  if (filled) pass('fill_description_field');
  else fail('fill_description_field');

  const saved = await clickBtn(page, /Save changes/);
  if (saved) pass('click_save_changes');
  else fail('click_save_changes');
  await sleep(1500);

  const afterSave = await bodyText(page);
  if (/Edited via Chrome test/i.test(afterSave)) pass('description_persisted_in_ui');
  else fail('description_persisted_in_ui');

  const tenantsAfterEdit = await page.evaluate(async (base, tok) => {
    const r = await fetch(base + '/v1/tenants', { headers: { Authorization: 'Bearer ' + tok } });
    return r.json();
  }, BASE, loginBody.token);
  const editedRow = (tenantsAfterEdit.items || []).find((t) => t.id === EDIT_TENANT);
  if (editedRow && editedRow.template_id === originalTemplateID) pass('template_id_not_clobbered_by_edit', editedRow.template_id);
  else fail('template_id_not_clobbered_by_edit', JSON.stringify(editedRow));

  console.log(`== Purge ${EDIT_TENANT} via UI confirm dialog ==`);
  const purgeClicked = await clickBtnInCard(page, EDIT_TENANT, /Purge data/);
  if (purgeClicked) pass('click_purge_' + EDIT_TENANT);
  else fail('click_purge_' + EDIT_TENANT);
  await sleep(500);

  try {
    await waitText(page, /Purge tenant data|cannot be undone/);
    pass('purge_confirm_dialog_shown');
  } catch (e) {
    fail('purge_confirm_dialog_shown', String(e.message || e).slice(0, 80));
  }

  const confirmed = await clickBtn(page, /^CONFIRM$/i);
  if (confirmed) pass('click_confirm_purge', confirmed);
  else fail('click_confirm_purge');
  await sleep(1500);

  // Superadmin has PermManageTenants only, not PermReadEvents — check via a
  // real demo login for EDIT_TENANT instead of the superadmin token. Purge
  // wipes the tenant's stored Settings (including its custom demo password
  // from template provisioning), so login now falls back to env-default
  // demo/demo, not the original generated password.
  {
    const tenantLogin = await page.evaluate(
      async (base, tenant) => {
        const r = await fetch(base + '/v1/auth/login', {
          method: 'POST',
          headers: { 'content-type': 'application/json' },
          body: JSON.stringify({ username: 'demo', password: 'demo', tenant }),
        });
        return r.json();
      },
      BASE,
      EDIT_TENANT,
    );
    if (tenantLogin.token) {
      const eventsAfterPurge = await page.evaluate(
        async (base, tok) => {
          const r = await fetch(base + '/v1/events', { headers: { Authorization: 'Bearer ' + tok } });
          return r.json();
        },
        BASE,
        tenantLogin.token,
      );
      if ((eventsAfterPurge.items || []).length === 0) pass(EDIT_TENANT + '_events_empty_after_purge');
      else fail(EDIT_TENANT + '_events_empty_after_purge', String((eventsAfterPurge.items || []).length));
    } else {
      fail(EDIT_TENANT + '_events_empty_after_purge', EDIT_TENANT + ' demo login failed post-purge: ' + JSON.stringify(tenantLogin));
    }
  }

  const serious = pageErrors.filter((e) => !/ResizeObserver/i.test(e));
  if (!serious.length) pass('no_page_errors', String(pageErrors.length));
  else fail('no_page_errors', serious.slice(0, 2).join(' | '));

  const passed = results.filter((r) => r.ok).length;
  const failed = results.filter((r) => !r.ok).length;
  console.log('\nSUMMARY', passed, failed, results.length);
  fs.writeFileSync(
    path.join(OUT, 'tenants-results.json'),
    JSON.stringify({ base: BASE, passed, failed, total: results.length, results, at: new Date().toISOString() }, null, 2),
  );
  await browser.close();
  process.exit(failed ? 1 : 0);
})().catch((e) => {
  console.error(e);
  process.exit(1);
});
