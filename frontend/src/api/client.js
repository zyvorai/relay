// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

function computeDefaultURL() {
  if (typeof process !== 'undefined' && process.env?.EXPO_PUBLIC_REVATI_API_URL) {
    return process.env.EXPO_PUBLIC_REVATI_API_URL;
  }
  // Embedded build served by the revati binary itself (scripts/build-webui.sh):
  // same-origin, so it works regardless of deploy host/port. Local Expo dev
  // server (localhost) keeps the old editable-field default instead.
  if (typeof window !== 'undefined' && window.location && window.location.hostname !== 'localhost') {
    return window.location.origin;
  }
  return 'http://localhost:8080';
}
const DEFAULT_URL = computeDefaultURL();

export class RevatiAPI {
  constructor(baseURL = DEFAULT_URL) {
    this.baseURL = baseURL.replace(/\/$/, '');
    this.token = '';
  }
  setBaseURL(url) {
    if (url) this.baseURL = String(url).replace(/\/$/, '');
  }
  setToken(t) {
    this.token = t || '';
  }
  async request(path, options = {}) {
    const headers = { 'Content-Type': 'application/json', ...(options.headers || {}) };
    if (this.token) headers.Authorization = `Bearer ${this.token}`;
    const res = await fetch(`${this.baseURL}${path}`, { ...options, headers });
    const text = await res.text();
    let data = null;
    try {
      data = text ? JSON.parse(text) : null;
    } catch {
      data = { raw: text };
    }
    if (!res.ok) {
      const err = new Error(data?.error || `HTTP ${res.status}`);
      err.status = res.status;
      throw err;
    }
    return data;
  }
  healthz() {
    return this.request('/healthz');
  }
  readyz() {
    return this.request('/readyz');
  }
  oidcConfig() {
    return this.request('/v1/auth/oidc/config');
  }
  oidcExchange(idToken) {
    return this.request('/v1/auth/oidc/exchange', {
      method: 'POST',
      body: JSON.stringify({ id_token: idToken }),
    });
  }
  oidcCallback(code, codeVerifier, redirectUri) {
    return this.request('/v1/auth/oidc/callback', {
      method: 'POST',
      body: JSON.stringify({
        code,
        code_verifier: codeVerifier,
        redirect_uri: redirectUri,
      }),
    });
  }
  login(username, password, tenant = '') {
    const body = { username, password };
    if (tenant) body.tenant = tenant;
    return this.request('/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify(body),
    });
  }
  logout() {
    return this.request('/v1/auth/logout', { method: 'POST', body: '{}' });
  }
  dashboard() {
    return this.request('/v1/dashboard');
  }
  events(limit = 100) {
    return this.request(`/v1/events?limit=${limit}`);
  }
  timeline(id) {
    return this.request(`/v1/events/${id}/timeline`);
  }
  actions(limit = 100) {
    return this.request(`/v1/actions?limit=${limit}`);
  }
  verifyAction(id, state = 'verified', evidence = {}) {
    return this.request(`/v1/actions/${id}/verify`, { method: 'POST', body: JSON.stringify({ state, evidence }) });
  }
  event(id) {
    return this.request(`/v1/events/${id}`);
  }
  createEvent(body) {
    return this.request('/v1/events', { method: 'POST', body: JSON.stringify(body) });
  }
  ack(id, decision = 'acknowledge', note = '') {
    return this.request(`/v1/events/${id}/ack`, {
      method: 'POST',
      body: JSON.stringify({ decision, note }),
    });
  }
  action(id) {
    return this.request(`/v1/events/${id}/actions`, { method: 'POST', body: '{}' });
  }
  policies() {
    return this.request('/v1/policies');
  }
  putPolicy(policy) {
    return this.request(`/v1/policies/${policy.id}`, { method: 'PUT', body: JSON.stringify(policy) });
  }
  deletePolicy(id) {
    return this.request(`/v1/policies/${id}`, { method: 'DELETE' });
  }
  categories() {
    return this.request('/v1/categories');
  }
  putCategory(category) {
    return this.request(`/v1/categories/${category.id}`, { method: 'PUT', body: JSON.stringify(category) });
  }
  deleteCategory(id) {
    return this.request(`/v1/categories/${id}`, { method: 'DELETE' });
  }
  applyCategory(id) {
    return this.request(`/v1/categories/${id}/apply`, { method: 'POST', body: '{}' });
  }
  purgeCategory(id) {
    return this.request(`/v1/categories/${id}/purge`, { method: 'POST', body: JSON.stringify({ confirm: id }) });
  }
  tenants() {
    return this.request('/v1/tenants');
  }
  putTenant(tenant) {
    return this.request(`/v1/tenants/${tenant.id}`, { method: 'PUT', body: JSON.stringify(tenant) });
  }
  deleteTenant(id) {
    return this.request(`/v1/tenants/${id}`, { method: 'DELETE', body: JSON.stringify({ confirm: id }) });
  }
  purgeTenant(id) {
    return this.request(`/v1/tenants/${id}/purge`, { method: 'POST', body: JSON.stringify({ confirm: id }) });
  }
  // What approving this event's action would do — nothing is created or executed.
  previewAction(id) {
    return this.request(`/v1/events/${id}/dry-run`, { method: 'POST', body: '{}' });
  }
  // Server-side export of every matching event (not just the loaded page).
  // Returns { text, filename, count }; the body is CSV or NDJSON, never parsed.
  async exportEvents({ format = 'csv', severity, type, state, from, to, limit } = {}) {
    const qs = new URLSearchParams({ format });
    const filters = { severity: severity === 'all' ? '' : severity, type, state, from, to, limit };
    for (const [k, v] of Object.entries(filters)) {
      if (v !== undefined && v !== null && v !== '') qs.set(k, String(v));
    }
    const headers = {};
    if (this.token) headers.Authorization = `Bearer ${this.token}`;
    const res = await fetch(`${this.baseURL}/v1/events/export?${qs}`, { headers });
    const text = await res.text();
    if (!res.ok) {
      let msg = `HTTP ${res.status}`;
      try {
        msg = JSON.parse(text).error || msg;
      } catch {
        // not JSON: keep the status text
      }
      const err = new Error(msg);
      err.status = res.status;
      throw err;
    }
    const disposition = res.headers?.get?.('Content-Disposition') || '';
    const name = /filename="([^"]+)"/.exec(disposition);
    return { text, filename: name ? name[1] : `revati-events.${format}`, count: Number(res.headers?.get?.('X-Export-Count')) || 0 };
  }
  apiKeys() {
    return this.request('/v1/api-keys');
  }
  createApiKey(body) {
    return this.request('/v1/api-keys', { method: 'POST', body: JSON.stringify(body) });
  }
  revokeApiKey(id) {
    return this.request(`/v1/api-keys/${id}`, { method: 'DELETE' });
  }
  silences() {
    return this.request('/v1/silences');
  }
  createSilence(body) {
    return this.request('/v1/silences', { method: 'POST', body: JSON.stringify(body) });
  }
  previewSilence(matchers) {
    return this.request('/v1/silences/preview', { method: 'POST', body: JSON.stringify({ matchers }) });
  }
  expireSilence(id) {
    return this.request(`/v1/silences/${encodeURIComponent(id)}/expire`, { method: 'POST', body: '{}' });
  }
  inhibitions() {
    return this.request('/v1/inhibitions');
  }
  putInhibition(id, body) {
    return this.request(`/v1/inhibitions/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(body) });
  }
  deleteInhibition(id) {
    return this.request(`/v1/inhibitions/${encodeURIComponent(id)}`, { method: 'DELETE' });
  }
  contacts() {
    return this.request('/v1/contacts');
  }
  putContact(id, body) {
    return this.request(`/v1/contacts/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(body) });
  }
  deleteContact(id) {
    return this.request(`/v1/contacts/${encodeURIComponent(id)}`, { method: 'DELETE' });
  }
  teams() {
    return this.request('/v1/teams');
  }
  putTeam(id, body) {
    return this.request(`/v1/teams/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(body) });
  }
  deleteTeam(id) {
    return this.request(`/v1/teams/${encodeURIComponent(id)}`, { method: 'DELETE' });
  }
  calendarLink(id) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/calendar`);
  }

  reviews(status = '') {
    return this.request(`/v1/reviews${status ? `?status=${encodeURIComponent(status)}` : ''}`);
  }

  reviewEvent(id, verdict, note) {
    return this.request(`/v1/events/${encodeURIComponent(id)}/review`, { method: 'POST', body: JSON.stringify({ verdict, note }) });
  }

  schedules() {
    return this.request('/v1/schedules');
  }
  putSchedule(id, body) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(body) });
  }
  deleteSchedule(id) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}`, { method: 'DELETE' });
  }
  scheduleOnCall(id) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/oncall`);
  }
  scheduleShifts(id) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/shifts`);
  }
  scheduleOverrides(id) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/overrides`);
  }
  addScheduleOverride(id, body) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/overrides`, { method: 'POST', body: JSON.stringify(body) });
  }
  deleteScheduleOverride(id, oid) {
    return this.request(`/v1/schedules/${encodeURIComponent(id)}/overrides/${encodeURIComponent(oid)}`, { method: 'DELETE' });
  }
  webhooks() {
    return this.request('/v1/webhooks');
  }
  createWebhook(body) {
    return this.request('/v1/webhooks', { method: 'POST', body: JSON.stringify(body) });
  }
  updateWebhook(id, body) {
    return this.request(`/v1/webhooks/${encodeURIComponent(id)}`, { method: 'PUT', body: JSON.stringify(body) });
  }
  deleteWebhook(id) {
    return this.request(`/v1/webhooks/${encodeURIComponent(id)}`, { method: 'DELETE' });
  }
  rotateWebhookSecret(id) {
    return this.request(`/v1/webhooks/${encodeURIComponent(id)}/rotate-secret`, { method: 'POST', body: '{}' });
  }
  testWebhook(id) {
    return this.request(`/v1/webhooks/${encodeURIComponent(id)}/test`, { method: 'POST', body: '{}' });
  }
  webhookDeliveries(id) {
    return this.request(`/v1/webhooks/${encodeURIComponent(id)}/deliveries`);
  }
  insights(days = 7) {
    return this.request(`/v1/insights?days=${days}`);
  }
  replayEvent(id, stage, reason) {
    return this.request(`/v1/events/${encodeURIComponent(id)}/replay`, { method: 'POST', body: JSON.stringify({ stage, reason }) });
  }
  scenarios() {
    return this.request('/v1/scenarios');
  }
  putScenario(scenario) {
    return this.request(`/v1/scenarios/${scenario.id}`, { method: 'PUT', body: JSON.stringify(scenario) });
  }
  deleteScenario(id) {
    return this.request(`/v1/scenarios/${id}`, { method: 'DELETE' });
  }
  providers() {
    return this.request('/v1/providers');
  }
  // Effective settings as env-file text (secrets are never requested here).
  async settingsEnv() {
    const d = await this.request('/v1/settings/env');
    return typeof d?.raw === 'string' ? d.raw : '';
  }
  settings() {
    return this.request('/v1/settings');
  }
  putSettings(body) {
    return this.request('/v1/settings', { method: 'PUT', body: JSON.stringify(body) });
  }
  simulate(scenario) {
    return this.request(`/v1/simulate/${scenario}`, { method: 'POST' });
  }
  dlq(limit = 50) {
    return this.request(`/v1/dlq?limit=${limit}`);
  }
  replayDLQ(id) {
    return this.request(`/v1/dlq/${id}/replay`, { method: 'POST' });
  }
  resolveDLQ(id) {
    return this.request(`/v1/dlq/${id}/resolve`, { method: 'POST' });
  }

  /** Authenticated SSE via fetch (EventSource cannot set Authorization). */
  openStream(onEvent, onStatus) {
    const ctrl = new AbortController();
    let stopped = false;
    const run = async () => {
      onStatus?.('connecting');
      try {
        const res = await fetch(`${this.baseURL}/v1/stream`, {
          headers: {
            Accept: 'text/event-stream',
            ...(this.token ? { Authorization: `Bearer ${this.token}` } : {}),
          },
          signal: ctrl.signal,
        });
        if (!res.ok || !res.body) throw new Error(`stream HTTP ${res.status}`);
        onStatus?.('live');
        const reader = res.body.getReader();
        const dec = new TextDecoder();
        let buf = '';
        while (!stopped) {
          const { value, done } = await reader.read();
          if (done) break;
          buf += dec.decode(value, { stream: true });
          const parts = buf.split('\n\n');
          buf = parts.pop() || '';
          for (const block of parts) {
            const lines = block.split('\n');
            let event = 'message';
            let data = '';
            for (const line of lines) {
              if (line.startsWith('event:')) event = line.slice(6).trim();
              if (line.startsWith('data:')) data += line.slice(5).trim();
            }
            if (data) {
              try {
                onEvent?.(event, JSON.parse(data));
              } catch {
                onEvent?.(event, data);
              }
            }
          }
        }
        if (!stopped) onStatus?.('reconnect');
      } catch (e) {
        if (!stopped && e.name !== 'AbortError') onStatus?.('poll');
      }
    };
    run();
    return () => {
      stopped = true;
      ctrl.abort();
    };
  }
}

export const api = new RevatiAPI();
