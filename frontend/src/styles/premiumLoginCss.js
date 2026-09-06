// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

export default `
@keyframes login-fade-in-up {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes login-shake {
  0%, 100% { transform: translateX(0); }
  20%, 60% { transform: translateX(-4px); }
  40%, 80% { transform: translateX(4px); }
}
@keyframes login-apple-step-in {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
.login-page {
  isolation: isolate; position: relative; overflow: hidden;
  min-height: 100dvh; width: 100%; display: flex; flex-direction: column;
  color: hsl(240 6% 10%); background: hsl(0 0% 100%);
  font-family: var(--font-display, -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Helvetica Neue', sans-serif);
  -webkit-font-smoothing: antialiased;
}
.login-page.relay-login { background-color: hsl(0 0% 100%); color: hsl(240 6% 10%); }
.login-store-page { overflow: hidden; height: 100dvh; max-height: 100dvh; }
.login-store-scroll { flex: 1; min-height: 0; overflow-x: hidden; overflow-y: auto; scroll-snap-type: y proximity; }
.login-chapter {
  box-sizing: border-box; width: 100%; min-height: 100dvh; scroll-snap-align: start;
  display: flex; flex-direction: column; justify-content: center; align-items: center;
  padding: clamp(2rem, 6vh, 4rem) clamp(1.25rem, 5vw, 3rem);
}
.login-chapter-hero {
  background: hsl(0 0% 100%) radial-gradient(60% 45% at 50% 12%, rgba(255, 90, 21, 0.07), transparent 70%);
  text-align: center;
  animation: login-fade-in-up 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
.login-brand-row { display: flex; align-items: center; justify-content: center; gap: 0.6rem; }
.login-brand-mark {
  display: inline-flex; align-items: center; justify-content: center;
  width: 2rem; height: 2rem; border-radius: 0.6rem; flex-shrink: 0;
  background: linear-gradient(145deg, #ff5a15, #cc420a);
  color: #fff; font-weight: 800; font-size: 1rem;
  font-family: var(--font-display, -apple-system, BlinkMacSystemFont, sans-serif);
  box-shadow: 0 6px 16px rgba(255, 90, 21, 0.28);
}
.login-chapter-sign-in { background: hsl(240 5% 96%); justify-content: center; }
.login-chapter-inner { width: 100%; max-width: 44rem; margin-inline: auto; display: flex; flex-direction: column; align-items: center; text-align: center; }
.login-sign-in-inner { max-width: 26rem; }
.login-wordmark { margin: 0; font-size: clamp(1.5rem, 3.5vw, 2rem); font-weight: 600; letter-spacing: -0.03em; color: hsl(240 6% 10%); }
.login-hero-title { margin: 0.55rem 0 0; font-size: clamp(2.75rem, 8vw, 5rem); font-weight: 600; letter-spacing: -0.035em; line-height: 1.05; color: hsl(240 6% 10%); }
.login-tagline { margin: 1rem auto 0; max-width: 34rem; color: hsl(240 3% 46%); font-size: clamp(1.05rem, 2.1vw, 1.3125rem); line-height: 1.47; }
.login-cta { display: flex; flex-wrap: wrap; justify-content: center; gap: 0.85rem; margin-top: 2rem; }
.login-cta-primary, .login-cta-secondary, button.login-cta-primary, button.login-cta-secondary {
  display: inline-flex; align-items: center; justify-content: center; min-height: 2.75rem;
  padding: 0.7rem 1.35rem; border-radius: 980px; font-size: 1.0625rem; cursor: pointer; font-family: inherit;
}
.login-cta-primary, button.login-cta-primary { border: none; background: hsl(211 100% 45%); color: #fff; }
.login-cta-secondary, button.login-cta-secondary { border: 1px solid hsl(211 100% 45%); background: #fff; color: hsl(211 100% 45%); }
.login-chapter-note { margin: 2.25rem 0 0; font-size: 0.75rem; color: hsl(240 4% 62%); }
.login-form-heading { margin: 0 0 1rem; font-size: 1.375rem; font-weight: 600; color: hsl(240 6% 10%); }
.login-card { width: 100%; background: #fff; border: 1px solid hsl(240 6% 10% / 0.08); border-radius: 20px; padding: 1.75rem 1.5rem; box-shadow: 0 1px 2px rgba(0,0,0,0.04); text-align: left; }
.login-shake { animation: login-shake 0.45s ease-out; }
.login-error { display: flex; gap: 0.625rem; background: hsl(0 84% 60% / 0.1); border: 1px solid hsl(0 84% 60% / 0.3); border-radius: 12px; padding: 0.75rem; margin-bottom: 1.5rem; }
.login-error-title { font-size: 0.875rem; font-weight: 600; color: hsl(0 72% 51%); margin: 0; }
.login-error-msg { font-size: 0.875rem; color: hsl(0 72% 45%); margin: 0.125rem 0 0; }
.login-field-label { display: block; font-size: 0.75rem; font-weight: 500; color: hsl(240 3% 46%); margin-bottom: 0.375rem; }
.login-field-wrap { position: relative; margin-bottom: 1rem; }
.login-input { width: 100%; padding: 0.75rem 1rem; border-radius: 12px; font-size: 0.9375rem; border: 1px solid hsl(240 5% 84%); box-sizing: border-box; font-family: inherit; color: hsl(240 6% 10%); }
.login-input.with-icon { padding-left: 2.5rem; }
.login-input:focus { outline: none; border-color: hsl(211 100% 45%); box-shadow: 0 0 0 3px hsl(211 100% 45% / 0.18); }
.login-btn-primary { display: flex; align-items: center; justify-content: center; gap: 0.375rem; width: 100%; margin-top: 1.25rem; padding: 0.8125rem 1rem; font-weight: 600; color: #fff; border-radius: 980px; border: none; background: hsl(211 100% 45%); cursor: pointer; font-family: inherit; }
.login-btn-primary:disabled { opacity: 0.45; cursor: not-allowed; }
.login-hint { color: hsl(240 3% 46%); font-size: 0.75rem; text-align: center; margin-top: 1.5rem; }
.login-apple-step { animation: login-apple-step-in 0.32s cubic-bezier(0.22, 1, 0.36, 1) both; }
.login-apple-host { font-weight: 600; }
.login-apple-identity { display: inline-flex; align-items: center; gap: 0.35rem; margin: 0 0 1rem; padding: 0.45rem 0.75rem; border-radius: 999px; border: 1px solid hsl(240 5% 84%); background: #fff; cursor: pointer; font-size: 0.8125rem; font-family: inherit; }
.login-remember { margin-top: 1.25rem; display: flex; align-items: center; gap: 0.625rem; cursor: pointer; }
.login-advanced-toggle { margin-top: 1rem; background: none; border: none; color: hsl(211 100% 45%); font-size: 0.8125rem; cursor: pointer; font-family: inherit; }
.login-advanced { margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid hsl(240 5% 84%); }
@media (prefers-reduced-motion: reduce) {
  .login-apple-step, .login-chapter-hero, .login-shake { animation: none !important; }
  .login-store-scroll { scroll-snap-type: none; }
}

/* ── Destination / product chapters (apple.com “where you are”) ── */

.login-chapter-destination {
  background: radial-gradient(120% 100% at 50% 0%, #1a1a1d 0%, #000000 65%); /* ink */
  color: hsl(0 0% 100%);
  text-align: center;
}

.login-chapter-destination .login-chapter-inner {
  max-width: 48rem;
}

.login-chapter-kicker {
  margin: 0;
  font-size: 0.8125rem;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: hsl(0 0% 100% / 0.45);
}

.login-chapter-destination .login-hero-title,
.login-chapter-destination .login-dest-title {
  margin: 0.65rem 0 0;
  font-family: var(--font-hero, var(--font-display, -apple-system, BlinkMacSystemFont, sans-serif));
  font-size: clamp(2.5rem, 7vw, 4.5rem);
  font-weight: 700;
  letter-spacing: -0.035em;
  line-height: 1.05;
  color: hsl(0 0% 100%);
  word-break: break-word;
}

.login-chapter-destination .login-tagline {
  color: hsl(0 0% 100% / 0.72);
}

.login-dest-facts {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr));
  gap: 1.25rem 1.5rem;
  width: 100%;
  margin: 2.25rem auto 0;
  padding: 0;
  list-style: none;
  text-align: left;
}

.login-dest-fact {
  border-top: 1px solid hsl(0 0% 100% / 0.14);
  padding-top: 0.85rem;
}

.login-dest-fact-label {
  display: block;
  margin: 0 0 0.35rem;
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: hsl(0 0% 100% / 0.45);
}

.login-dest-fact-value {
  display: block;
  font-family: var(--font-mono, ui-monospace, 'SF Mono', Menlo, monospace);
  font-size: clamp(0.9375rem, 2vw, 1.125rem);
  font-weight: 500;
  letter-spacing: -0.02em;
  color: hsl(0 0% 100%);
  word-break: break-all;
  font-variant-numeric: tabular-nums;
}

.login-dest-fact-value.is-display {
  font-family: var(--font-display, -apple-system, BlinkMacSystemFont, sans-serif);
  font-size: clamp(1.125rem, 2.4vw, 1.375rem);
  font-weight: 600;
}

.login-chapter-product {
  background: hsl(240 5% 96%);
  text-align: center;
}

.login-chapter-product .login-hero-title {
  font-size: clamp(2.5rem, 7vw, 4.25rem);
}

.login-localnav {
  position: sticky;
  top: 0;
  z-index: 5;
  display: flex;
  flex-wrap: wrap;
  justify-content: center;
  gap: 0.35rem 1.25rem;
  padding: 0.75rem 1rem;
  background: hsl(0 0% 100% / 0.82);
  backdrop-filter: saturate(180%) blur(16px);
  -webkit-backdrop-filter: saturate(180%) blur(16px);
  border-bottom: 1px solid hsl(240 6% 10% / 0.08);
  font-size: 0.75rem;
  font-weight: 500;
  letter-spacing: -0.01em;
}

.login-localnav a {
  color: hsl(211 100% 40%);
  text-decoration: none;
}

.login-localnav a:hover {
  text-decoration: underline;
}

.login-localnav-host {
  color: hsl(240 3% 46%);
  font-family: var(--font-mono, ui-monospace, Menlo, monospace);
  font-size: 0.6875rem;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.login-sign-in-context {
  margin: 0 0 1.25rem;
  text-align: center;
  font-size: 0.875rem;
  line-height: 1.45;
  color: hsl(240 3% 46%);
}

.login-sign-in-context strong {
  color: hsl(240 6% 10%);
  font-weight: 600;
}

.login-sign-in-context .login-apple-host {
  font-family: var(--font-mono, ui-monospace, Menlo, monospace);
  font-size: 0.8125rem;
}

.login-chapter-destination .login-cta-secondary,
.login-chapter-destination a.login-cta-secondary {
  border-color: hsl(0 0% 100% / 0.55);
  background: transparent;
  color: hsl(0 0% 100%);
}

.login-chapter-destination .login-cta-secondary:hover,
.login-chapter-destination a.login-cta-secondary:hover {
  background: hsl(0 0% 100% / 0.1);
  color: #fff;
  border-color: #fff;
}

.login-chapter-product .login-chapter-kicker {
  color: hsl(240 3% 46%);
}
`;
