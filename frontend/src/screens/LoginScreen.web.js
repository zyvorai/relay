// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useState } from 'react';
import { useApp } from '../state/AppContext';

const REMEMBER_USER_KEY = 'relay-login-remember-username';
const REMEMBER_FLAG_KEY = 'relay-login-remember-me';

function formatLoginError(message) {
  const lower = String(message || '').toLowerCase();
  if (lower.includes('network') || lower.includes('fetch') || lower.includes('failed to fetch')) {
    return 'Cannot reach the Relay API. Check that the service is running.';
  }
  return message;
}

export function LoginScreen() {
  const { login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
  const [username, setUsername] = useState('demo');
  const [password, setPassword] = useState('demo');
  const [tenant, setTenant] = useState('');
  const [url, setUrl] = useState(apiURL);
  const [idToken, setIdToken] = useState('');
  const [rememberMe, setRememberMe] = useState(false);
  const [advanced, setAdvanced] = useState(false);

  const oidcOn = !!oidc?.enabled;
  const oidcBrowser = oidcOn && !!(oidc?.authorization_endpoint || oidc?.browser);

  useEffect(() => {
    document.title = 'Sign in · Relay';
    document.documentElement.style.colorScheme = 'light';
    document.documentElement.dataset.theme = 'light';
    const remembered = localStorage.getItem(REMEMBER_FLAG_KEY) === 'true';
    const saved = localStorage.getItem(REMEMBER_USER_KEY);
    if (remembered && saved) {
      setUsername(saved);
      setRememberMe(true);
    }
    return () => {
      document.title = 'Relay';
    };
  }, []);

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!username.trim() || !password) return;
    applyBase(url);
    const ok = await login(username.trim(), password, tenant.trim());
    if (ok) {
      if (rememberMe) {
        localStorage.setItem(REMEMBER_USER_KEY, username.trim());
        localStorage.setItem(REMEMBER_FLAG_KEY, 'true');
      } else {
        localStorage.removeItem(REMEMBER_USER_KEY);
        localStorage.removeItem(REMEMBER_FLAG_KEY);
      }
    }
  };

  const handleOidcBrowser = async (e) => {
    e.preventDefault();
    applyBase(url);
    await startOidcBrowser?.();
  };

  const handleOidcToken = async (e) => {
    e.preventDefault();
    if (!idToken.trim()) return;
    applyBase(url);
    await loginOidc?.(idToken.trim(), tenant.trim());
  };

  return (
    <div className="relay-login-page">
      <div className="relay-login-card">
        <div className="relay-login-brand">
          <div
            aria-hidden="true"
            style={{
              width: 40,
              height: 40,
              borderRadius: 12,
              display: 'grid',
              placeItems: 'center',
              background: 'linear-gradient(145deg, #ff5a15, #cc420a)',
              color: '#fff',
              fontWeight: 800,
              fontSize: 20,
              fontFamily: 'Outfit, system-ui, sans-serif',
              boxShadow: '0 6px 16px rgba(255, 90, 21, 0.28)',
            }}
          >
            Z
          </div>
          <strong>Relay</strong>
          <span>Reliability control plane by Zyvor</span>
        </div>

        {error ? <p className="relay-login-error">{formatLoginError(error)}</p> : null}

        {oidcBrowser ? (
          <button type="button" className="relay-login-primary" disabled={loading} onClick={handleOidcBrowser}>
            {loading ? 'Opening…' : 'Sign in with SSO'}
          </button>
        ) : null}

        <form onSubmit={handleSubmit} style={{ marginTop: oidcBrowser ? 14 : 0 }}>
          <label className="relay-login-field">
            Username
            <input value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" />
          </label>
          <label className="relay-login-field">
            Password
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              autoComplete="current-password"
            />
          </label>
          <label className="relay-login-row">
            <input type="checkbox" checked={rememberMe} onChange={(e) => setRememberMe(e.target.checked)} />
            Remember username
          </label>
          <button type="submit" className="relay-login-primary" disabled={loading || !username.trim() || !password}>
            {loading ? 'Signing in…' : 'Sign in'}
          </button>
        </form>

        <div className="relay-login-advanced">
          <button type="button" className="relay-login-toggle" onClick={() => setAdvanced((v) => !v)}>
            {advanced ? 'Hide advanced' : 'Advanced'}
          </button>
          {advanced ? (
            <>
              <label className="relay-login-field">
                API base URL
                <input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="http://localhost:8080" />
              </label>
              <label className="relay-login-field">
                Tenant (optional)
                <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant id" />
              </label>
              {oidcOn ? (
                <>
                  <label className="relay-login-field">
                    OIDC ID token
                    <input value={idToken} onChange={(e) => setIdToken(e.target.value)} placeholder="Paste token" />
                  </label>
                  <button type="button" className="relay-login-secondary" disabled={loading || !idToken.trim()} onClick={handleOidcToken}>
                    Exchange token
                  </button>
                </>
              ) : null}
            </>
          ) : null}
        </div>

        <p className="relay-login-foot">
          <a href="https://zyvor.dev" target="_blank" rel="noopener noreferrer">
            zyvor.dev
          </a>
        </p>
      </div>
    </div>
  );
}
