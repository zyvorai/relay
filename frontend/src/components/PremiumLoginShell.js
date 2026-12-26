// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Fabric-style Apple Store chapter login: white hero → parchment credentials.
// Web-only — imported only by LoginScreen.web.js.

import React from 'react';

export function PremiumLoginShell({
  logo,
  productName = 'Zyvor Revati',
  productWordmark,
  productSubtitle,
  heroTitle = 'Reliability you can prove.',
  heroSubheadline,
  heroCta,
  accent = 'orange',
  chapterNote = 'Zyvor Revati · sign in to continue',
  pills,
  panelTitle,
  panelSubtitle = 'Sign in',
  panelHint,
  footer,
  formClassName = '',
  className = '',
  showSignInChapter = true,
  children,
}) {
  const tagline =
    heroSubheadline ??
    productSubtitle ??
    'Every event tracked from acceptance through verification.';
  const formHeading =
    panelSubtitle ?? (panelTitle && panelTitle !== 'Sign in' ? panelTitle : 'Sign in');
  const wordmark =
    productWordmark !== undefined
      ? String(productWordmark).trim()
      : String(productName || 'Zyvor Revati').trim();
  const pageClass = [
    'login-page',
    'login-store-page',
    accent === 'orange' ? 'login-accent-orange' : '',
    className,
  ]
    .filter(Boolean)
    .join(' ');

  return (
    <div className={pageClass} data-tone={accent}>
      <main className="login-store-scroll" aria-label="Sign in">
        <section className="login-chapter login-chapter-hero" data-tone={accent} aria-label={productName}>
          <div className="login-chapter-inner">
            {logo ? <div className="login-logo">{logo}</div> : null}
            {wordmark ? (
              <p className="login-wordmark" aria-label={productName}>
                {wordmark}
              </p>
            ) : null}
            <h1 className="login-hero-title">{heroTitle}</h1>
            {tagline ? <p className="login-tagline">{tagline}</p> : null}
            {pills?.length ? (
              <div className="login-pill-row">
                {pills.map((pill) => (
                  <span key={pill.label} data-tone={pill.tone ?? accent} className="login-pill">
                    <span className="login-pill-dot" aria-hidden="true" />
                    {pill.icon}
                    {pill.label}
                  </span>
                ))}
              </div>
            ) : null}
            {heroCta ? <div className="login-cta">{heroCta}</div> : null}
            {chapterNote ? <p className="login-chapter-note">{chapterNote}</p> : null}
          </div>
        </section>

        {showSignInChapter && children ? (
          <section id="login-sign-in" className="login-chapter login-chapter-sign-in" aria-label="Credentials">
            <div className="login-chapter-inner login-sign-in-inner">
              <p className="login-form-heading">{formHeading}</p>
              <div className={`login-card ${formClassName}`.trim()}>{children}</div>
              {panelHint ? <p className="login-hint">{panelHint}</p> : null}
            </div>
          </section>
        ) : null}
      </main>
      {footer}
    </div>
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
