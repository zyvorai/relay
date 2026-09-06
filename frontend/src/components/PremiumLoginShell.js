// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// apple.com/airpods-style chapter login shell: a hero chapter (wordmark,
// headline, tagline, CTA), optional middle "story" chapters, then a
// sign-in chapter hosting the credentials form. Web-only — imported only
// by LoginScreen.web.js, so it never reaches the native bundle.

import React from 'react';

export function PremiumLoginShell({
  productWordmark = 'Relay',
  heroTitle = 'Reliability you can prove.',
  heroSubheadline,
  heroCta,
  chapterNote = 'Event reliability control plane · sign in to continue',
  panelSubtitle = 'Sign in',
  panelHint,
  showSignInChapter = true,
  middleChapters,
  themeSwitcher,
  children,
}) {
  return (
    <>
      {themeSwitcher}
      <div className="login-page">
        <main className="login-store-scroll" aria-label="Sign in">
          <section className="login-chapter login-chapter-hero" aria-label="Relay">
            <div className="login-chapter-inner">
              <div className="login-brand-row">
                <a
                  className="login-brand-mark"
                  href="https://zyvor.dev"
                  target="_blank"
                  rel="noopener noreferrer"
                  aria-label="zyvor.dev"
                  title="zyvor.dev"
                >
                  Z
                </a>
                <span className="login-brand-zyvor">zyvor</span>
                <p className="login-wordmark">{productWordmark}</p>
              </div>
              <h1 className="login-hero-title">{heroTitle}</h1>
              {heroSubheadline ? <p className="login-tagline">{heroSubheadline}</p> : null}
              {heroCta ? <div className="login-cta">{heroCta}</div> : null}
              {chapterNote ? <p className="login-chapter-note">{chapterNote}</p> : null}
            </div>
          </section>

          {middleChapters}

          {showSignInChapter && children ? (
            <section id="login-sign-in" className="login-chapter login-chapter-sign-in" aria-label="Credentials">
              <div className="login-chapter-inner login-sign-in-inner">
                <p className="login-form-heading">{panelSubtitle}</p>
                <div className="login-card">{children}</div>
                {panelHint ? <p className="login-hint">{panelHint}</p> : null}
              </div>
            </section>
          ) : null}
        </main>
      </div>
    </>
  );
}

export function LoginError({ message }) {
  return (
    <div className="login-error login-shake" role="alert">
      <div>
        <p className="login-error-title">Unable to sign in</p>
        <p className="login-error-msg">{message}</p>
      </div>
    </div>
  );
}

export function LoginField({ label, id, children }) {
  return (
    <div className="login-field-wrap">
      <label htmlFor={id} className="login-field-label">
        {label}
      </label>
      {children}
    </div>
  );
}

export function LoginSubmit({ loading, disabled, children }) {
  return (
    <button type="submit" disabled={disabled || loading} className="login-btn-primary">
      {children}
    </button>
  );
}

export function LoginRemember({ checked, onChange, label = 'Remember username on this device' }) {
  return (
    <label className="login-remember">
      <input type="checkbox" checked={checked} onChange={(e) => onChange(e.target.checked)} />
      <span>{label}</span>
    </label>
  );
}
