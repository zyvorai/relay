// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
//
// Zyvor Revati client for Node 22+ and modern runtimes. No dependencies.
//
//   import { Revati } from './revati.mjs';
//   const revati = new Revati('https://revati.example', process.env.REVATI_TOKEN);
//   const { event, created } = await revati.accept({ type: 'irrigation.required', severity: 'high', data: { zone: 'A4' } });
//
// accept() retries transient failures with the SAME idempotency key, so a request whose answer
// was lost cannot create a second event.

import { createHmac, randomBytes, timingSafeEqual } from 'node:crypto';

export class RevatiError extends Error {
  constructor(status, message, body) {
    super(`revati: ${status} ${message}`);
    this.name = 'RevatiError';
    this.status = status;
    this.body = body || {};
  }
}

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
const backoff = (attempt) => {
  const d = Math.min(200 * 2 ** Math.min(attempt - 1, 5), 5000);
  return d / 2 + Math.random() * (d / 2);
};

export class Revati {
  /**
   * @param {string} baseUrl
   * @param {string} [token]
   * @param {{retries?: number, fetch?: typeof fetch, sleep?: (ms:number)=>Promise<void>, timeoutMs?: number}} [opts]
   */
  constructor(baseUrl, token = '', opts = {}) {
    this.baseUrl = baseUrl.replace(/\/+$/, '');
    this.token = token;
    this.retries = opts.retries ?? 3;
    this.timeoutMs = opts.timeoutMs ?? 30000;
    this._fetch = opts.fetch ?? globalThis.fetch;
    this._sleep = opts.sleep ?? sleep;
  }

  async _request(method, path, body, retry) {
    const attempts = 1 + (retry ? this.retries : 0);
    let last;
    for (let i = 0; i < attempts; i++) {
      if (i > 0) {
        const ra = last instanceof RevatiError ? last.retryAfterMs : 0;
        await this._sleep(ra > 0 ? Math.min(ra, 30000) : backoff(i));
      }
      try {
        const res = await this._fetch(this.baseUrl + path, {
          method,
          headers: {
            Accept: 'application/json',
            ...(body !== undefined ? { 'Content-Type': 'application/json' } : {}),
            ...(this.token ? { Authorization: `Bearer ${this.token}` } : {}),
          },
          body: body !== undefined ? JSON.stringify(body) : undefined,
          signal: AbortSignal.timeout(this.timeoutMs),
        });
        const text = await res.text();
        let json = {};
        try { json = text ? JSON.parse(text) : {}; } catch { /* non-JSON error page */ }
        if (res.ok) return json;
        const err = new RevatiError(res.status, json.error || res.statusText || 'error', json);
        const ra = Number(res.headers.get('retry-after'));
        err.retryAfterMs = Number.isFinite(ra) && ra > 0 ? ra * 1000 : 0;
        if (res.status !== 429 && res.status < 500) throw err; // not transient
        last = err;
      } catch (e) {
        if (e instanceof RevatiError && e.status !== 429 && e.status < 500) throw e;
        last = e;
      }
    }
    throw last;
  }

  /** Submit an event. Resolves to { event, created, duplicate }. */
  async accept(ev) {
    if (!ev || !ev.type) throw new TypeError('revati: event type is required');
    const body = { ...ev, idempotency_key: ev.idempotency_key || `sdk-${randomBytes(12).toString('hex')}` };
    const out = await this._request('POST', '/v1/events', body, true);
    return { event: out.event, created: !!out.created, duplicate: !!out.duplicate };
  }

  event(id) { return this._request('GET', `/v1/events/${encodeURIComponent(id)}`, undefined, true); }

  async events(limit = 100) { return (await this._request('GET', `/v1/events?limit=${limit}`, undefined, true)).items; }

  /** decision: 'acknowledge' (default), 'approve' or 'reject'. */
  ack(id, decision = 'acknowledge', note = '') {
    return this._request('POST', `/v1/events/${encodeURIComponent(id)}/ack`, { decision, note }, true);
  }

  /** stage: 'notify' | 'restart'. Not retried automatically: a lost answer would be ambiguous. */
  replay(id, stage, reason) {
    return this._request('POST', `/v1/events/${encodeURIComponent(id)}/replay`, { stage, reason }, false);
  }
}

/**
 * Verify a webhook Revati sent you (Standard Webhooks). Pass the RAW body, before parsing.
 * @param {string} secret  whsec_...
 * @param {Record<string,string>|Headers} headers
 * @param {string|Buffer} body
 * @param {number} [nowSec]
 * @param {number} [toleranceSec]
 */
export function verifyWebhook(secret, headers, body, nowSec = Math.floor(Date.now() / 1000), toleranceSec = 300) {
  const get = (k) => (typeof headers.get === 'function' ? headers.get(k) : headers[k] ?? headers[k.toLowerCase()]);
  const id = get('webhook-id'), ts = get('webhook-timestamp'), sigs = get('webhook-signature');
  if (!id || !ts || !sigs) throw new Error('missing webhook headers');
  if (!/^\d+$/.test(ts)) throw new Error('bad webhook-timestamp');
  if (Math.abs(nowSec - Number(ts)) > toleranceSec) throw new Error('webhook timestamp outside tolerance');
  const key = Buffer.from(secret.replace(/^whsec_/, ''), 'base64');
  if (key.length === 0) throw new Error('malformed webhook secret');
  const want = Buffer.from('v1,' + createHmac('sha256', key).update(`${id}.${ts}.`).update(body).digest('base64'));
  for (const s of String(sigs).split(/\s+/)) {
    const got = Buffer.from(s);
    if (got.length === want.length && timingSafeEqual(got, want)) return true;
  }
  throw new Error('no matching signature');
}
