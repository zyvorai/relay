// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useApp } from '../state/AppContext';
import {
  PremiumLoginShell,
  LoginError,
  LoginField,
  LoginSubmit,
  LoginRemember,
} from '../components/PremiumLoginShell';
import { ControlLoopRings, idleRings } from '../components/dashboard/ControlLoopRings';
import { DARK } from '../theme';

const REMEMBER_USER_KEY = 'relay-login-remember-username';
const REMEMBER_FLAG_KEY = 'relay-login-remember-me';

function formatLoginError(message) {
  const lower = message.toLowerCase();
  if (lower.includes('network') || lower.includes('fetch') || lower.includes('failed to fetch')) {
    return { text: 'Cannot reach the Relay API. Check that the service is running.', variant: 'network' };
  }
  if (lower.includes('invalid') || lower.includes('unauthorized') || lower.includes('credentials')) {
    return { text: message, variant: 'credentials' };
  }
  return { text: message, variant: 'generic' };
}

export function LoginScreen() {
  const { login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
  const [step, setStep] = useState('identify');
  const [username, setUsername] = useState('demo');
  const [password, setPassword] = useState('demo');
  const [tenant, setTenant] = useState('');
  const [url, setUrl] = useState(apiURL);
  const [idToken, setIdToken] = useState('');
  const [rememberMe, setRememberMe] = useState(false);
  const [advanced, setAdvanced] = useState(false);
  const scrolledToForm = useRef(false);

  const oidcOn = !!oidc?.enabled;
  const oidcBrowser = oidcOn && !!(oidc?.authorization_endpoint || oidc?.browser);

  useEffect(() => {
    document.title = 'Sign in · Relay';
    document.documentElement.style.colorScheme = 'light';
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

  const scrollToForm = () => {
    const el = document.getElementById('login-sign-in');
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

  const openDemo = () => {
    scrolledToForm.current = false;
    setStep('identify');
    scrollToForm();
  };

  useEffect(() => {
    if (scrolledToForm.current) return;
    scrolledToForm.current = true;
  }, []);

  const handleContinue = (e) => {
    e.preventDefault();
    if (!username.trim()) return;
    setStep('password');
  };

  const handleBack = () => {
    setStep('identify');
    setPassword('');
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

  const loginError = error ? formatLoginError(error) : null;

  const heroCta = (
    <>
      {oidcBrowser ? (
        <button
          type="button"
          className="login-cta-primary"
          disabled={loading}
          onClick={() => {
            applyBase(url);
            startOidcBrowser();
          }}
        >
          Continue with SSO
        </button>
      ) : null}
      <button type="button" className="login-cta-secondary" onClick={openDemo}>
        Demo sign in
      </button>
    </>
  );

  const panelSubtitle =
    step === 'password' ? (
      <>
        Enter the password for <span className="login-apple-host">{username.trim()}</span>
      </>
    ) : (
      'Sign in'
    );

  const loginDest = useMemo(() => {
    if (typeof window === 'undefined') return { host: '', origin: '', port: '', protocol: '' }
    const { hostname, origin, port, protocol } = window.location
    return {
      host: hostname || 'localhost',
      origin: origin || '',
      port: port || (protocol === 'https:' ? '443' : protocol === 'http:' ? '80' : ''),
      protocol: protocol.replace(':', '') || 'https',
    }
  }, [])

  useEffect(() => {
    document.querySelector('.login-store-scroll')?.scrollTo({ top: 0 })
  }, [])

  const scrollToChapter = (id) => {
    document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  const loginLocalNav = (
    <nav className="login-localnav" aria-label="Login chapters">
      <a href="#login-product" onClick={(e) => { e.preventDefault(); scrollToChapter('login-product') }}>Product</a>
      <a href="#login-machine" onClick={(e) => { e.preventDefault(); scrollToChapter('login-machine') }}>This machine</a>
      <a href="#login-sign-in" onClick={(e) => { e.preventDefault(); scrollToChapter('login-sign-in') }}>Sign in</a>
      {loginDest.host ? (
        <span className="login-localnav-host" title={loginDest.origin}>{loginDest.host}</span>
      ) : null}
    </nav>
  )

  const loginMiddleChapters = (
    <>
      <section id="login-product" className="login-chapter login-chapter-product" aria-label="Product">
        <div className="login-chapter-inner">
          <p className="login-chapter-kicker">Product</p>
          <h2 className="login-hero-title">Relay.</h2>
          <p className="login-tagline">Every event tracked — observability and relay control for this deployment.</p>
          <div className="login-cta">
            <button type="button" className="login-cta-primary" onClick={() => scrollToChapter('login-machine')}>
              See this machine
            </button>
          </div>
        </div>
      </section>
      <section id="login-machine" className="login-chapter login-chapter-destination" aria-label="This machine">
        <div className="login-chapter-inner">
          <p className="login-chapter-kicker">This machine</p>
          <h2 className="login-dest-title">{loginDest.host || 'localhost'}.</h2>
          <p className="login-tagline">
            You are signing in to <strong style={{ color: '#fff', fontWeight: 600 }}>Relay</strong> on
            this host — not a public cloud console.
          </p>
          <div className="chapter-visual">
            <ControlLoopRings C={DARK} rings={idleRings(DARK)} score={null} />
          </div>
          <ul className="login-dest-facts">
            <li className="login-dest-fact">
              <span className="login-dest-fact-label">Product</span>
              <span className="login-dest-fact-value is-display">Relay</span>
            </li>
            <li className="login-dest-fact">
              <span className="login-dest-fact-label">Host</span>
              <span className="login-dest-fact-value">{loginDest.host || '—'}</span>
            </li>
            <li className="login-dest-fact">
              <span className="login-dest-fact-label">Origin</span>
              <span className="login-dest-fact-value">{loginDest.origin || '—'}</span>
            </li>
            <li className="login-dest-fact">
              <span className="login-dest-fact-label">Protocol</span>
              <span className="login-dest-fact-value">
                {loginDest.protocol || '—'}
                {loginDest.port ? ` · ${loginDest.port}` : ''}
              </span>
            </li>
          </ul>
          <div className="login-cta">
            <button type="button" className="login-cta-primary" onClick={() => scrollToChapter('login-sign-in')}>
              Continue to sign in
            </button>
          </div>
        </div>
      </section>
    </>
  )

  return (
    <PremiumLoginShell
      themeSwitcher={loginLocalNav}
      middleChapters={loginMiddleChapters}
      heroSubheadline="Every event tracked from acceptance through verification — durable, idempotent, verified."
      heroCta={heroCta}
      panelSubtitle={panelSubtitle}
      panelHint={step === 'identify' ? 'Use demo / demo for local deployments, or SSO when configured.' : null}
    >
      {loginError ? <LoginError message={loginError.text} variant={loginError.variant} /> : null}

      {step === 'identify' ? (
        <form key="identify" onSubmit={handleContinue} className="login-apple-step" autoComplete="on">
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
          <LoginSubmit loading={false} disabled={!username.trim()}>
            Continue
          </LoginSubmit>
        </form>
      ) : (
        <form key="password" onSubmit={handleSubmit} className="login-apple-step" autoComplete="on">
          <button type="button" onClick={handleBack} className="login-apple-identity">
            ← {username.trim()}
          </button>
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
              autoFocus
              required
              disabled={loading}
            />
          </LoginField>
          <LoginRemember checked={rememberMe} onChange={setRememberMe} />
          <LoginSubmit loading={loading} disabled={!password}>
            {loading ? 'Signing in…' : 'Sign In'}
          </LoginSubmit>
        </form>
      )}

      <button type="button" className="login-advanced-toggle" onClick={() => setAdvanced(!advanced)}>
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
                className="login-cta-secondary"
                style={{ width: '100%', marginTop: '0.5rem' }}
                disabled={loading || !idToken.trim()}
                onClick={() => {
                  applyBase(url);
                  loginOidc(idToken.trim());
                }}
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
