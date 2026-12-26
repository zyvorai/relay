// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

/** PKCE helpers for OIDC browser login (web Crypto; native falls back to paste-token). */

function randomString(len = 64) {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~';
  const arr = new Uint8Array(len);
  if (typeof crypto !== 'undefined' && crypto.getRandomValues) {
    crypto.getRandomValues(arr);
  } else {
    for (let i = 0; i < len; i++) arr[i] = Math.floor(Math.random() * 256);
  }
  let out = '';
  for (let i = 0; i < len; i++) out += chars[arr[i] % chars.length];
  return out;
}

function b64url(buf) {
  let s;
  if (typeof Buffer !== 'undefined') {
    s = Buffer.from(buf).toString('base64');
  } else {
    const bytes = buf instanceof ArrayBuffer ? new Uint8Array(buf) : buf;
    let bin = '';
    bytes.forEach((b) => {
      bin += String.fromCharCode(b);
    });
    s = btoa(bin);
  }
  return s.replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export async function createPkce() {
  const verifier = randomString(64);
  if (typeof crypto === 'undefined' || !crypto.subtle) {
    return { verifier, challenge: verifier, method: 'plain' };
  }
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
  return { verifier, challenge: b64url(digest), method: 'S256' };
}

export function buildAuthorizeUrl(oidc, { redirectUri, state, challenge, method }) {
  const base = oidc.authorization_endpoint;
  if (!base) throw new Error('authorization_endpoint missing — check IdP discovery');
  const u = new URL(base);
  u.searchParams.set('client_id', oidc.client_id);
  u.searchParams.set('response_type', 'code');
  u.searchParams.set('scope', oidc.scopes || 'openid profile email');
  u.searchParams.set('redirect_uri', redirectUri);
  u.searchParams.set('state', state);
  u.searchParams.set('code_challenge', challenge);
  u.searchParams.set('code_challenge_method', method === 'plain' ? 'plain' : 'S256');
  return u.toString();
}

export function defaultRedirectUri(configured) {
  if (configured) return configured;
  if (typeof window !== 'undefined' && window.location) {
    const path = window.location.pathname || '/';
    return `${window.location.origin}${path}`;
  }
  return 'http://localhost:8081/';
}

const PKCE_KEY = 'revati_oidc_pkce';

export function stashPkce(data) {
  try {
    if (typeof sessionStorage !== 'undefined') sessionStorage.setItem(PKCE_KEY, JSON.stringify(data));
  } catch {
    /* ignore */
  }
}

export function takePkce() {
  try {
    if (typeof sessionStorage === 'undefined') return null;
    const raw = sessionStorage.getItem(PKCE_KEY);
    sessionStorage.removeItem(PKCE_KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

/** Parse ?code= from location search or hash query. */
export function readAuthCodeFromLocation() {
  if (typeof window === 'undefined') return null;
  const tryParse = (qs) => {
    const raw = qs.startsWith('?') || qs.startsWith('#') ? qs.slice(1) : qs;
    const p = new URLSearchParams(raw.includes('?') ? raw.split('?').pop() : raw);
    const code = p.get('code');
    const state = p.get('state');
    const err = p.get('error');
    if (err) return { error: err, error_description: p.get('error_description') };
    if (code) return { code, state };
    return null;
  };
  return tryParse(window.location.search) || tryParse(window.location.hash);
}
