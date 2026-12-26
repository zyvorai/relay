// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

/** Fabric / zyvor.dev console CSS — SF Pro stack, link-blue accent, brand orange #ff5a15. */

export default `
@import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;600;700&display=swap');

:root {
  --zf-ink: #1d1d1f;
  --zf-muted: #6e6e73;
  --zf-canvas: #f5f5f7;
  --zf-surface: #ffffff;
  --zf-hairline: #d2d2d7;
  --zf-link: #0066cc;
  --accent: #0066cc;
  --accent2: #0077ed;
  --accent-glow: rgba(0, 102, 204, 0.2);
  --cyan: #64d2ff;
  --amber: #ff9f0a;
  --magenta: #bf5af2;
  --red: #ff453a;
  --orange: #ff5a15;
  --font-display: -apple-system, BlinkMacSystemFont, "SF Pro Display", "Helvetica Neue", sans-serif;
  --font-text: -apple-system, BlinkMacSystemFont, "SF Pro Text", "Helvetica Neue", sans-serif;
  --font-mono: "SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace;
  color-scheme: light;
}

[data-theme="dark"] {
  --zf-ink: #f5f5f7;
  --zf-muted: #98989d;
  --zf-canvas: #000000;
  --zf-surface: #1c1c1e;
  --zf-hairline: #38383a;
  --zf-link: #2997ff;
  --accent: #2997ff;
  --accent2: #6cb6ff;
  --accent-glow: rgba(41, 151, 255, 0.28);
  color-scheme: dark;
}

html, body, #root {
  margin: 0;
  min-height: 100%;
  font-family: var(--font-text);
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
  letter-spacing: -0.01em;
}

.revati-console-body {
  background: #f5f5f7;
  color: #1c1c1e;
}
[data-theme="dark"] .revati-console-body {
  background: #000;
  color: #f5f5f7;
}

.revati-ambient {
  position: fixed;
  pointer-events: none;
  z-index: 0;
  width: 480px;
  height: 480px;
  right: -160px;
  top: -200px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(0, 102, 204, 0.08), transparent 68%);
  filter: blur(2px);
  opacity: 0.35;
}
[data-theme="dark"] .revati-ambient {
  background: radial-gradient(circle, rgba(41, 151, 255, 0.1), transparent 68%);
  opacity: 0.45;
}

@keyframes revati-fade-up {
  from { opacity: 0; transform: translateY(6px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes revati-shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}
@keyframes revati-cursor-blink {
  0%, 49% { opacity: 1; }
  50%, 100% { opacity: 0; }
}

.revati-fade-up { animation: revati-fade-up 0.22s ease both; }
/* Apple-style spring page transition between console screens. */
@keyframes revati-page-in {
  0% { opacity: 0; transform: translateY(14px) scale(0.992); }
  60% { opacity: 1; transform: translateY(-2px) scale(1.001); }
  100% { opacity: 1; transform: translateY(0) scale(1); }
}
.revati-page-in { animation: revati-page-in 0.5s cubic-bezier(0.22, 1, 0.36, 1) both; }
html { scroll-behavior: smooth; }
.revati-cursor {
  display: inline-block;
  width: 0.55em;
  height: 1.05em;
  margin-left: 2px;
  vertical-align: text-bottom;
  background: var(--accent);
  animation: revati-cursor-blink 1s step-end infinite;
}

button, input, select, textarea {
  font-family: inherit;
}

*:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--accent) 70%, transparent);
  outline-offset: 2px;
}

/* —— Login: Fabric-style Apple Store chapters —— */
@keyframes login-fade-in-up {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes login-shake {
  0%, 100% { transform: translateX(0); }
  20%, 60% { transform: translateX(-4px); }
  40%, 80% { transform: translateX(4px); }
}

.login-page {
  --tone-sky: #0071e3;
  --tone-sky-tint: rgba(0, 113, 227, 0.1);
  --tone-sky-glow: rgba(0, 113, 227, 0.22);
  --tone-violet: #7c3aed;
  --tone-violet-tint: rgba(124, 58, 237, 0.1);
  --tone-violet-glow: rgba(124, 58, 237, 0.22);
  --tone-emerald: #248a3d;
  --tone-emerald-tint: rgba(36, 138, 61, 0.1);
  --tone-emerald-glow: rgba(36, 138, 61, 0.22);
  --tone-amber: #bf7a00;
  --tone-amber-tint: rgba(191, 122, 0, 0.12);
  --tone-amber-glow: rgba(191, 122, 0, 0.24);
  --tone-orange: #ff5a15;
  --tone-orange-tint: rgba(255, 90, 21, 0.1);
  --tone-orange-glow: rgba(255, 90, 21, 0.2);
  isolation: isolate;
  position: relative;
  overflow: hidden;
  height: 100dvh;
  max-height: 100dvh;
  width: 100%;
  display: flex;
  flex-direction: column;
  color: #1d1d1f;
  background: #ffffff;
  font-family: var(--font-display);
  -webkit-font-smoothing: antialiased;
}
.login-page[data-tone='sky'],
.login-page [data-tone='sky']     { --tone-color: var(--tone-sky);     --tone-wash: var(--tone-sky-tint);     --tone-glow: var(--tone-sky-glow); }
.login-page[data-tone='violet'],
.login-page [data-tone='violet']  { --tone-color: var(--tone-violet);  --tone-wash: var(--tone-violet-tint);  --tone-glow: var(--tone-violet-glow); }
.login-page[data-tone='emerald'],
.login-page [data-tone='emerald'] { --tone-color: var(--tone-emerald); --tone-wash: var(--tone-emerald-tint); --tone-glow: var(--tone-emerald-glow); }
.login-page[data-tone='amber'],
.login-page [data-tone='amber']   { --tone-color: var(--tone-amber);   --tone-wash: var(--tone-amber-tint);   --tone-glow: var(--tone-amber-glow); }
.login-page[data-tone='orange'],
.login-page [data-tone='orange']  { --tone-color: var(--tone-orange);  --tone-wash: var(--tone-orange-tint);  --tone-glow: var(--tone-orange-glow); }

.login-store-page { overflow: hidden; height: 100dvh; max-height: 100dvh; }
.login-store-scroll {
  flex: 1; min-height: 0; overflow-x: hidden; overflow-y: auto;
  scroll-snap-type: y proximity; -webkit-overflow-scrolling: touch;
}
.login-chapter {
  box-sizing: border-box; width: 100%; min-height: 100dvh; scroll-snap-align: start;
  display: flex; flex-direction: column; justify-content: center; align-items: center;
  padding: clamp(2rem, 6vh, 4rem) clamp(1.25rem, 5vw, 3rem);
  animation: login-fade-in-up 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
.login-chapter-hero {
  position: relative; isolation: isolate; overflow: hidden;
  background: #ffffff; text-align: center;
}
.login-chapter-hero::before {
  content: '';
  position: absolute; inset: -20%; z-index: -1;
  background: radial-gradient(55% 70% at 50% 8%, var(--tone-glow, var(--tone-orange-glow)), transparent 70%);
  opacity: 0.42; pointer-events: none;
}
.login-chapter-inner {
  width: 100%; max-width: 44rem; margin-inline: auto;
  display: flex; flex-direction: column; align-items: center; text-align: center;
}
.login-logo { display: inline-flex; align-items: center; justify-content: center; margin-bottom: 1.25rem; }
.login-zyvor-mark {
  display: inline-flex; align-items: center; justify-content: center;
  line-height: 0; text-decoration: none;
  transition: transform 0.15s ease, opacity 0.15s ease;
}
.login-zyvor-mark:hover { opacity: 0.88; transform: scale(1.04); }
.login-brand-lockup {
  display: inline-flex; align-items: center; gap: 0.5rem;
}
.login-brand-product {
  font-size: 1.15rem; font-weight: 500; color: #6e6e73;
  letter-spacing: -0.02em; line-height: 1;
}
.login-zyvor-link {
  color: var(--tone-orange, #ff5a15); font-weight: 600; text-decoration: none;
}
.login-zyvor-link:hover { color: #ff7340; text-decoration: underline; }
.login-wordmark {
  margin: 0; font-size: clamp(0.8125rem, 1.4vw, 0.9375rem); font-weight: 600;
  letter-spacing: 0.08em; text-transform: uppercase; line-height: 1.2;
  color: var(--tone-color, var(--tone-orange));
}
.login-hero-title {
  margin: 0.75rem 0 0; font-size: clamp(2.75rem, 8vw, 5rem); font-weight: 600;
  letter-spacing: -0.045em; line-height: 1.05; color: #1d1d1f;
}
.login-tagline {
  margin: 1rem auto 0; max-width: 34rem; color: #6e6e73;
  font-size: clamp(1.05rem, 2.1vw, 1.3125rem); line-height: 1.47; letter-spacing: -0.011em;
}
.login-pill-row {
  display: flex; flex-wrap: wrap; justify-content: center; gap: 0.5rem; margin-top: 1.5rem;
}
.login-pill {
  display: inline-flex; align-items: center; gap: 0.4rem;
  padding: 0.4rem 0.75rem 0.4rem 0.55rem; border-radius: 980px;
  font-size: 0.8125rem; font-weight: 500; color: #1d1d1f;
  background: var(--tone-wash, rgba(0, 113, 227, 0.08));
  border: 1px solid color-mix(in srgb, var(--tone-color, #0071e3) 28%, transparent);
}
.login-pill-dot {
  width: 8px; height: 8px; border-radius: 50%; flex-shrink: 0;
  background: var(--tone-color, #0071e3);
}
.login-cta {
  display: flex; flex-wrap: wrap; justify-content: center; align-items: center;
  gap: 0.85rem; margin-top: 2rem;
}
.login-cta-primary, .login-cta-secondary, a.login-cta-primary, a.login-cta-secondary {
  display: inline-flex; align-items: center; justify-content: center; min-height: 2.75rem;
  padding: 0.7rem 1.35rem; border-radius: 980px; font-size: 1.0625rem; cursor: pointer;
  font-family: inherit; text-decoration: none;
}
.login-cta-primary, a.login-cta-primary { border: none; background: #0071e3; color: #fff; }
.login-cta-secondary, a.login-cta-secondary { border: 1px solid #0071e3; background: #fff; color: #0071e3; }
.login-chapter-note { margin: 2.25rem 0 0; font-size: 0.75rem; color: #98989d; line-height: 1.4; }

.login-accent-orange .login-cta-primary,
.login-accent-orange a.login-cta-primary {
  background: var(--tone-orange, #ff5a15); color: #fff;
}
.login-accent-orange .login-cta-primary:hover,
.login-accent-orange a.login-cta-primary:hover { background: #e64f12; color: #fff; }
.login-accent-orange .login-cta-secondary,
.login-accent-orange a.login-cta-secondary {
  border-color: var(--tone-orange, #ff5a15); color: var(--tone-orange, #ff5a15);
}
.login-accent-orange .login-cta-secondary:hover,
.login-accent-orange a.login-cta-secondary:hover {
  background: var(--tone-orange-tint, rgba(255, 90, 21, 0.08));
  color: #e64f12; border-color: #e64f12;
}
.login-accent-orange .login-btn-primary,
.login-page.login-accent-orange .login-btn-primary {
  background: var(--tone-orange, #ff5a15); color: #fff;
}
.login-accent-orange .login-btn-primary:hover:not(:disabled) { background: #e64f12; }
.login-accent-orange .login-input:focus {
  border-color: var(--tone-orange, #ff5a15);
  box-shadow: 0 0 0 3px rgba(255, 90, 21, 0.4);
}
.login-accent-orange .login-advanced-toggle { color: var(--tone-orange, #ff5a15); }

.login-chapter-sign-in { background: #f5f5f7; justify-content: center; }
.login-sign-in-inner { max-width: 26rem; padding-inline: 1rem; box-sizing: border-box; }
.login-form-heading { margin: 0 0 1rem; font-size: 1.375rem; font-weight: 600; color: #1d1d1f; text-align: center; }
.login-card {
  width: 100%; background: #fff; border: 1px solid rgba(29,29,31,0.08);
  border-radius: 20px; padding: 1.75rem 1.5rem; box-shadow: 0 1px 2px rgba(0,0,0,0.04); text-align: left;
}
.login-shake { animation: login-shake 0.45s ease-out; }
.login-error {
  display: flex; gap: 0.625rem; background: rgba(255,69,58,0.1);
  border: 1px solid rgba(255,69,58,0.3); border-radius: 12px; padding: 0.75rem; margin-bottom: 1.5rem;
}
.login-error-title { font-size: 0.875rem; font-weight: 600; color: #d70015; margin: 0; }
.login-error-msg { font-size: 0.875rem; color: #d70015; margin: 0.125rem 0 0; }
.login-field-wrap { position: relative; margin-bottom: 1rem; }
.login-field-label { display: block; font-size: 0.75rem; font-weight: 500; color: #6e6e73; margin-bottom: 0.375rem; }
.login-input {
  width: 100%; padding: 0.75rem 1rem; border-radius: 12px; font-size: 0.9375rem;
  border: 1px solid #d2d2d7; box-sizing: border-box; font-family: inherit; color: #1d1d1f;
}
.login-input:focus {
  outline: none; border-color: var(--accent, #0071e3);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent, #0071e3) 40%, transparent);
}
.login-btn-primary {
  display: flex; align-items: center; justify-content: center; gap: 0.375rem;
  width: 100%; margin-top: 1.25rem; padding: 0.8125rem 1rem; font-weight: 600; color: #fff;
  border-radius: 980px; border: none; background: var(--accent, #0071e3); cursor: pointer; font-family: inherit;
}
.login-btn-primary:disabled { opacity: 0.45; cursor: not-allowed; }
.login-hint { color: #6e6e73; font-size: 0.75rem; text-align: center; margin-top: 1.5rem; }
.login-remember { margin-top: 1.25rem; display: flex; align-items: center; gap: 0.625rem; cursor: pointer; font-size: 0.8125rem; color: #6e6e73; }
.login-advanced-toggle {
  margin-top: 1rem; background: none; border: none; color: var(--accent, #0071e3);
  font-size: 0.8125rem; cursor: pointer; font-family: inherit;
}
.login-advanced { margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid #d2d2d7; }
.login-secondary-btn {
  width: 100%; margin-top: 0.5rem; padding: 0.8125rem 1rem; border-radius: 980px;
  border: 1px solid #d2d2d7; background: #fff; color: #1d1d1f; font-weight: 600; cursor: pointer; font-family: inherit;
}
.login-secondary-btn:disabled { opacity: 0.45; cursor: not-allowed; }

.login-input-shell { position: relative; }
.login-input-icon { padding-left: 2.5rem; }
.login-input-icon-right { padding-right: 2.5rem; }
.login-field-icon {
  position: absolute; left: 0.75rem; top: 50%; transform: translateY(-50%);
  color: #86868b; opacity: 0.75; pointer-events: none;
}
.login-eye-toggle {
  position: absolute; right: 0.6rem; top: 50%; transform: translateY(-50%);
  background: none; border: none; padding: 0.25rem; margin: 0; cursor: pointer;
  color: #86868b; display: flex; align-items: center; justify-content: center;
}
.login-eye-toggle:hover { color: #1d1d1f; }
.login-apple-step { animation: login-apple-step-in 0.32s cubic-bezier(0.22, 1, 0.36, 1) both; }
@keyframes login-apple-step-in {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
.login-apple-host { font-weight: 600; color: #1d1d1f; }
.login-apple-identity {
  display: inline-flex; align-items: center; gap: 0.35rem; max-width: 100%;
  margin: 0 0 1rem; padding: 0.45rem 0.75rem 0.45rem 0.4rem; border-radius: 999px;
  border: 1px solid #d2d2d7; background: #fff; color: #1d1d1f;
  font-size: 0.8125rem; font-weight: 550; line-height: 1.2; cursor: pointer; font-family: inherit;
}
.login-apple-identity:hover { background: #f5f5f7; }
.login-apple-identity-name { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }

@media (prefers-reduced-motion: reduce) {
  html { scroll-behavior: auto; }
  .revati-page-in, .revati-fade-up, .revati-cursor { animation: none !important; }
  .login-apple-step { animation: none !important; }
  .login-chapter, .login-shake { animation: none !important; }
  .login-store-scroll { scroll-snap-type: none; }
}
`;
