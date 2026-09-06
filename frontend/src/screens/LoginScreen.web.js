// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useMemo, useState } from 'react';
import { useApp } from '../state/AppContext';
import { ZyvorLockup } from '../components/BrandMark';
import {
  PremiumLoginShell,
  LoginError,
  LoginField,
  LoginSubmit,
  LoginRemember,
} from '../components/PremiumLoginShell';

const REMEMBER_USER_KEY = 'relay-login-remember-username';
const REMEMBER_FLAG_KEY = 'relay-login-remember-me';

const PILLS = [
  { label: 'Zyvor', tone: 'orange' },
  { label: 'Events', tone: 'emerald' },
  { label: 'Verify', tone: 'violet' },
  { label: 'Idempotent', tone: 'sky' },
];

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

  const loginDest = useMemo(() => {
    if (typeof window === 'undefined') return { host: '', origin: '', port: '', protocol: '' };
    const { hostname, origin, port, protocol } = window.location;
    return {
      host: hostname || 'localhost',
      origin: origin || '',
      port: port || (protocol === 'https:' ? '443' : protocol === 'http:' ? '80' : ''),
      protocol: protocol.replace(':', '') || 'https',
    };
  }, []);

  useEffect(() => {
    document.title = 'Sign in · Relay';
    document.documentElement.style.colorScheme = 'light';
    const remembered = localStorage.getItem(REMEMBER_FLAG_KEY) === 'true';
    const saved = localStorage.getItem(REMEMBER_USER_KEY);
    if (remembered && saved) {
      setUsername(saved);
      setRememberMe(true);
    }
    document.querySelector('.login-store-scroll')?.scrollTo({ top: 0 });
    return () => {
      document.title = 'Relay';
    };
  }, []);

  const scrollToForm = () => {
    document.getElementById('login-sign-in')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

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

  const loginError = error ? formatLoginError(error) : null;

  const heroCta = (
    <>
      <a
        href="#login-sign-in"
        className="login-cta-primary"
        onClick={(e) => {
          e.preventDefault();
          scrollToForm();
        }}
      >
        Sign in
      </a>
      <a
        href="https://zyvor.dev"
        className="login-cta-secondary"
        target="_blank"
        rel="noopener noreferrer"
      >
        Learn more
      </a>
    </>
  );

  const chapterNote = loginDest.host
    ? `Zyvor Relay · ${loginDest.host}${loginDest.port ? ` · :${loginDest.port}` : ''}`
    : 'Zyvor Relay · sign in to continue';

  return (
    <PremiumLoginShell
      logo={
        <a
          href="https://zyvor.dev"
          target="_blank"
          rel="noopener noreferrer"
          className="login-zyvor-mark"
          aria-label="zyvor.dev"
          title="zyvor.dev"
        >
          <span className="login-brand-lockup">
            <ZyvorLockup size={36} wordmarkColor="#1d1d1f" />
            <span className="login-brand-product">Relay</span>
          </span>
        </a>
      }
      productName="Zyvor Relay"
      productWordmark=""
      heroTitle="Reliability you can prove."
      heroSubheadline="Every event tracked from acceptance through verification — durable, idempotent, verified."
      accent="orange"
      pills={PILLS}
      heroCta={heroCta}
      chapterNote={chapterNote}
      panelSubtitle="Sign in to Zyvor Relay"
      panelHint="Use demo / demo for local deployments, or SSO when configured."
      footer={
        <p className="login-hint" style={{ marginTop: 0, marginBottom: '1.25rem', textAlign: 'center' }}>
          © 2026 Zyvor ·{' '}
          <a href="https://zyvor.dev" target="_blank" rel="noopener noreferrer" className="login-zyvor-link">
            zyvor.dev
          </a>
        </p>
      }
    >
      {loginError ? <LoginError message={loginError} /> : null}

      {oidcBrowser ? (
        <button
          type="button"
          className="login-secondary-btn"
          disabled={loading}
          onClick={handleOidcBrowser}
          style={{ marginTop: 0, marginBottom: '0.75rem' }}
        >
          {loading ? 'Opening…' : 'Continue with SSO'}
        </button>
      ) : null}

      <form onSubmit={handleSubmit}>
        <LoginField label="Username" id="username">
          <input
            id="username"
            name="username"
            type="text"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            className="login-input"
            placeholder="demo"
            autoComplete="username"
            autoFocus
            required
          />
        </LoginField>
        <LoginField label="Password" id="password">
          <input
            id="password"
            name="password"
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            className="login-input"
            placeholder="Enter your password"
            autoComplete="current-password"
            required
            disabled={loading}
          />
        </LoginField>
        <LoginRemember checked={rememberMe} onChange={setRememberMe} label="Remember username on this device" />
        <LoginSubmit loading={loading} disabled={!username.trim() || !password}>
          {loading ? 'Signing in…' : 'Sign In'}
        </LoginSubmit>
      </form>

      <button type="button" className="login-advanced-toggle" onClick={() => setAdvanced((v) => !v)}>
        {advanced ? 'Hide advanced' : 'Advanced options'}
      </button>
      {advanced ? (
        <div className="login-advanced">
          <LoginField label="API base URL" id="api-url">
            <input
              id="api-url"
              type="text"
              value={url}
              onChange={(e) => setUrl(e.target.value)}
              onBlur={() => applyBase(url)}
              className="login-input"
              placeholder="http://localhost:8080"
            />
          </LoginField>
          <LoginField label="Tenant (optional)" id="tenant">
            <input
              id="tenant"
              type="text"
              value={tenant}
              onChange={(e) => setTenant(e.target.value)}
              className="login-input"
              placeholder="acme"
            />
          </LoginField>
          {oidcOn && !oidcBrowser ? (
            <>
              <LoginField label="OIDC ID token" id="id-token">
                <textarea
                  id="id-token"
                  value={idToken}
                  onChange={(e) => setIdToken(e.target.value)}
                  className="login-input"
                  rows={3}
                  placeholder="eyJ…"
                  style={{ padding: '0.75rem 1rem', resize: 'vertical' }}
                />
              </LoginField>
              <button
                type="button"
                className="login-secondary-btn"
                disabled={loading || !idToken.trim()}
                onClick={handleOidcToken}
              >
                Exchange OIDC token
              </button>
            </>
          ) : null}
        </div>
      ) : null}
    </PremiumLoginShell>
  );
}
