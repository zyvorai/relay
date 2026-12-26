// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Persists the logged-in session across page reloads. Web-only (guards on
// `localStorage` existing) — native has no localStorage, so these are
// silent no-ops there, same pattern as auth/oidcBrowser.js's sessionStorage
// use. A token is only restored if it's for the same API origin and not
// already expired (checked client-side via the JWT's own `exp` claim —
// this never substitutes for the server's signature verification).
const KEY = 'revati_session_v1';

export function loadStoredSession() {
  try {
    if (typeof localStorage === 'undefined') return null;
    const raw = localStorage.getItem(KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

export function saveStoredSession(data) {
  try {
    if (typeof localStorage === 'undefined') return;
    localStorage.setItem(KEY, JSON.stringify(data));
  } catch {
    // private mode / storage disabled — session just won't survive reload
  }
}

export function clearStoredSession() {
  try {
    if (typeof localStorage === 'undefined') return;
    localStorage.removeItem(KEY);
  } catch {
    // ignore
  }
}

export function jwtExpiryMs(token) {
  try {
    const payload = String(token).split('.')[1];
    const json = atob(payload.replace(/-/g, '+').replace(/_/g, '/'));
    const exp = JSON.parse(json)?.exp;
    return typeof exp === 'number' ? exp * 1000 : null;
  } catch {
    return null;
  }
}
