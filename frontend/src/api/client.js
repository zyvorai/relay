const DEFAULT_URL = typeof process !== 'undefined' && process.env?.EXPO_PUBLIC_RELAY_API_URL
  ? process.env.EXPO_PUBLIC_RELAY_API_URL
  : 'http://localhost:8080';

export class RelayAPI {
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
    if (!res.ok) throw new Error(data?.error || `HTTP ${res.status}`);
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
  login(username, password) {
    return this.request('/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    });
  }
  dashboard() {
    return this.request('/v1/dashboard');
  }
  events() {
    return this.request('/v1/events?limit=100');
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
  providers() {
    return this.request('/v1/providers');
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

export const api = new RelayAPI();
