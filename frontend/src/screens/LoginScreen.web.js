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
    document.title = 'relay — login';
    document.documentElement.style.colorScheme = 'dark';
    document.documentElement.dataset.theme = 'dark';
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
        <div className="relay-login-titlebar">
          <span className="relay-login-dot r" />
          <span className="relay-login-dot y" />
          <span className="relay-login-dot g" />
          <span>relay — bash — 80×24</span>
        </div>
        <div className="relay-login-body">
          <div className="relay-login-brand">
            <strong>
              zyvor@relay <span className="relay-cursor" aria-hidden="true" />
            </strong>
            <span>Reliability control plane · colorful terminal</span>
          </div>
          <p className="relay-login-prompt">
            <em>guest</em>@relay:~$ auth --interactive
          </p>

          {error ? <p className="relay-login-error">{formatLoginError(error)}</p> : null}

          {oidcBrowser ? (
            <button type="button" className="relay-login-primary" disabled={loading} onClick={handleOidcBrowser}>
              {loading ? 'opening…' : 'sign in with sso'}
            </button>
          ) : null}

          <form onSubmit={handleSubmit} style={{ marginTop: oidcBrowser ? 14 : 0 }}>
            <label className="relay-login-field">
              username
              <input value={username} onChange={(e) => setUsername(e.target.value)} autoComplete="username" spellCheck={false} />
            </label>
            <label className="relay-login-field">
              password
              <input
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
              />
            </label>
            <label className="relay-login-row">
              <input type="checkbox" checked={rememberMe} onChange={(e) => setRememberMe(e.target.checked)} />
              remember username
            </label>
            <button type="submit" className="relay-login-primary" disabled={loading || !username.trim() || !password}>
              {loading ? 'signing in…' : './sign-in'}
            </button>
          </form>

          <div className="relay-login-advanced">
            <button type="button" className="relay-login-toggle" onClick={() => setAdvanced((v) => !v)}>
              {advanced ? '# hide advanced' : '# advanced'}
            </button>
            {advanced ? (
              <>
                <label className="relay-login-field">
                  api base url
                  <input value={url} onChange={(e) => setUrl(e.target.value)} placeholder="http://localhost:8080" spellCheck={false} />
                </label>
                <label className="relay-login-field">
                  tenant (optional)
                  <input value={tenant} onChange={(e) => setTenant(e.target.value)} placeholder="tenant id" spellCheck={false} />
                </label>
                {oidcOn ? (
                  <>
                    <label className="relay-login-field">
                      oidc id token
                      <input value={idToken} onChange={(e) => setIdToken(e.target.value)} placeholder="paste token" spellCheck={false} />
                    </label>
                    <button
                      type="button"
                      className="relay-login-secondary"
                      disabled={loading || !idToken.trim()}
                      onClick={handleOidcToken}
                    >
                      exchange token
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
    </div>
  );
}
