// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useEffect, useMemo, useState } from 'react';
import { Feather } from '@expo/vector-icons';
import { useApp } from '../state/AppContext';
import { ZyvorLockup } from '../components/BrandMark';
import {
  PremiumLoginShell,
  LoginError,
  LoginField,
  LoginSubmit,
  LoginRemember,
} from '../components/PremiumLoginShell';

const REMEMBER_USER_KEY = 'revati-login-remember-username';
const REMEMBER_FLAG_KEY = 'revati-login-remember-me';

const PILLS = [
  { label: 'Zyvor', tone: 'orange' },
  { label: 'Events', tone: 'emerald' },
  { label: 'Verify', tone: 'violet' },
  { label: 'Idempotent', tone: 'sky' },
];

function formatLoginError(message) {
  const lower = String(message || '').toLowerCase();
  if (lower.includes('network') || lower.includes('fetch') || lower.includes('failed to fetch')) {
    return 'Cannot reach the Revati API. Check that the service is running.';
  }
  return message;
}

export function LoginScreen() {
  const { login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
  const [step, setStep] = useState('identify'); // 'identify' | 'password'
  const [username, setUsername] = useState('demo');
  const [password, setPassword] = useState('demo');
  const [showPassword, setShowPassword] = useState(false);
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
    document.title = 'Sign in · Revati';
    document.documentElement.style.colorScheme = 'light';
    const remembered = localStorage.getItem(REMEMBER_FLAG_KEY) === 'true';
    const saved = localStorage.getItem(REMEMBER_USER_KEY);
    if (remembered && saved) {
      setUsername(saved);
      setRememberMe(true);
      setStep('password');
    }
    document.querySelector('.login-store-scroll')?.scrollTo({ top: 0 });
    return () => {
      document.title = 'Revati';
    };
  }, []);

  const scrollToForm = () => {
    document.getElementById('login-sign-in')?.scrollIntoView({ behavior: 'smooth', block: 'start' });
  };

  const handleContinue = (e) => {
    e.preventDefault();
    if (!username.trim()) return;
    setStep('password');
  };

  const handleBack = () => {
    setStep('identify');
    setPassword('');
    setShowPassword(false);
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
    ? `Zyvor Revati · ${loginDest.host}${loginDest.port ? ` · :${loginDest.port}` : ''}`
    : 'Zyvor Revati · sign in to continue';

  const panelSubtitle =
    step === 'password' ? (
      <>Enter the password for <span className="login-apple-host">{username.trim()}</span></>
    ) : (
      'Sign in to Zyvor Revati'
    );

  const panelHint =
    step === 'identify' ? 'Use demo / demo for local deployments, or SSO when configured.' : null;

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
            <span className="login-brand-product">Revati</span>
          </span>
        </a>
      }
      productName="Zyvor Revati"
      productWordmark=""
      heroTitle="Reliability you can prove."
      heroSubheadline="Every event tracked from acceptance through verification — durable, idempotent, verified."
      accent="orange"
      pills={PILLS}
      heroCta={heroCta}
      chapterNote={chapterNote}
      panelSubtitle={panelSubtitle}
      panelHint={panelHint}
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

      {step === 'identify' ? (
        <form key="identify" className="login-apple-step" onSubmit={handleContinue} aria-label="Account">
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

          <LoginField label="Username" id="username">
            <div className="login-input-shell">
              <span className="login-field-icon" aria-hidden="true">
                <Feather name="user" size={14} color="#86868b" />
              </span>
              <input
                id="username"
                name="username"
                type="text"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                className="login-input login-input-icon"
                placeholder="demo"
                autoComplete="username"
                autoFocus
                required
              />
            </div>
          </LoginField>

          <LoginSubmit loading={false} disabled={!username.trim()}>
            <span>Continue</span>
            <Feather name="arrow-right" size={14} color="#fff" />
          </LoginSubmit>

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
        </form>
      ) : (
        <form key="password" className="login-apple-step" onSubmit={handleSubmit} aria-label="Password">
          <button type="button" onClick={handleBack} className="login-apple-identity" aria-label="Change account">
            <Feather name="chevron-left" size={14} color="#1d1d1f" />
            <span className="login-apple-identity-name">{username.trim()}</span>
          </button>
          <input type="text" name="username" value={username} autoComplete="username" readOnly hidden />

          <LoginField label="Password" id="password">
            <div className="login-input-shell">
              <span className="login-field-icon" aria-hidden="true">
                <Feather name="lock" size={14} color="#86868b" />
              </span>
              <input
                id="password"
                name="password"
                type={showPassword ? 'text' : 'password'}
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="login-input login-input-icon login-input-icon-right"
                placeholder="Enter your password"
                autoComplete="current-password"
                autoFocus
                required
                disabled={loading}
              />
              <button
                type="button"
                onClick={() => setShowPassword((v) => !v)}
                className="login-eye-toggle"
                aria-label={showPassword ? 'Hide password' : 'Show password'}
              >
                <Feather name={showPassword ? 'eye-off' : 'eye'} size={14} color="#86868b" />
              </button>
            </div>
          </LoginField>

          <LoginRemember checked={rememberMe} onChange={setRememberMe} label="Remember username on this device" />
          <LoginSubmit loading={loading} disabled={!password}>
            {loading ? (
              'Signing in…'
            ) : (
              <>
                <span>Sign In</span>
                <Feather name="arrow-right" size={14} color="#fff" />
              </>
            )}
          </LoginSubmit>
        </form>
      )}
    </PremiumLoginShell>
  );
}
