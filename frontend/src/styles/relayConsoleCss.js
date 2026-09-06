// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

/** Fabric / zyvor.dev console CSS — SF Pro stack, link-blue accent, brand orange #ff5a15. */

export default `
@import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;600;700&display=swap');

:root {
  --zf-ink: #f5f5f7;
  --zf-muted: #98989d;
  --zf-canvas: #000000;
  --zf-surface: #1c1c1e;
  --zf-hairline: #38383a;
  --zf-link: #2997ff;
  --accent: #2997ff;
  --accent2: #6cb6ff;
  --accent-glow: rgba(41, 151, 255, 0.28);
  --cyan: #64d2ff;
  --amber: #ff9f0a;
  --magenta: #bf5af2;
  --red: #ff453a;
  --orange: #ff5a15;
  --font-display: -apple-system, BlinkMacSystemFont, "SF Pro Display", "Helvetica Neue", sans-serif;
  --font-text: -apple-system, BlinkMacSystemFont, "SF Pro Text", "Helvetica Neue", sans-serif;
  --font-mono: "SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace;
  color-scheme: dark;
}

[data-theme="light"] {
  --zf-ink: #1d1d1f;
  --zf-muted: #6e6e73;
  --zf-canvas: #f5f5f7;
  --zf-surface: #ffffff;
  --zf-hairline: #d2d2d7;
  --zf-link: #0066cc;
  --accent: #0066cc;
  --accent2: #0077ed;
  --accent-glow: rgba(0, 102, 204, 0.2);
  color-scheme: light;
}

html, body, #root {
  margin: 0;
  min-height: 100%;
  font-family: var(--font-text);
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
  letter-spacing: -0.01em;
}

.relay-console-body {
  background: #000;
  color: #f5f5f7;
}
[data-theme="light"] .relay-console-body {
  background: #f5f5f7;
  color: #1c1c1e;
}

.relay-ambient {
  position: fixed;
  pointer-events: none;
  z-index: 0;
  width: 480px;
  height: 480px;
  right: -160px;
  top: -200px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(41, 151, 255, 0.1), transparent 68%);
  filter: blur(2px);
  opacity: 0.45;
}
[data-theme="light"] .relay-ambient {
  background: radial-gradient(circle, rgba(0, 102, 204, 0.08), transparent 68%);
  opacity: 0.35;
}

@keyframes relay-fade-up {
  from { opacity: 0; transform: translateY(6px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes relay-shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}
@keyframes relay-cursor-blink {
  0%, 49% { opacity: 1; }
  50%, 100% { opacity: 0; }
}

.relay-fade-up { animation: relay-fade-up 0.22s ease both; }
.relay-cursor {
  display: inline-block;
  width: 0.55em;
  height: 1.05em;
  margin-left: 2px;
  vertical-align: text-bottom;
  background: var(--accent);
  animation: relay-cursor-blink 1s step-end infinite;
}

button, input, select, textarea {
  font-family: inherit;
}

*:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--accent) 70%, transparent);
  outline-offset: 2px;
}

/* —— Login: apple.com/airpods-style chapters —— */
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
  isolation: isolate; position: relative; overflow: hidden;
  height: 100dvh; max-height: 100dvh; width: 100%; display: flex; flex-direction: column;
  color: #1d1d1f; background: #ffffff;
  font-family: var(--font-display);
  -webkit-font-smoothing: antialiased;
}
.login-store-scroll { flex: 1; min-height: 0; overflow-x: hidden; overflow-y: auto; scroll-snap-type: y proximity; }
.login-chapter {
  box-sizing: border-box; width: 100%; min-height: 100dvh; scroll-snap-align: start;
  display: flex; flex-direction: column; justify-content: center; align-items: center;
  padding: clamp(2rem, 6vh, 4rem) clamp(1.25rem, 5vw, 3rem);
  animation: login-fade-in-up 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
.login-chapter-hero { background: #ffffff; text-align: center; }
.login-chapter-inner { width: 100%; max-width: 44rem; margin-inline: auto; display: flex; flex-direction: column; align-items: center; text-align: center; }
.login-brand-row { display: flex; align-items: center; justify-content: center; gap: 0.65rem; }
.login-brand-mark {
  display: inline-flex; align-items: center; justify-content: center;
  width: 2.25rem; height: 2.25rem; flex-shrink: 0; line-height: 0;
  background: transparent; box-shadow: none; border-radius: 0;
  color: transparent; font-size: 0; text-decoration: none;
}
.login-brand-mark::before {
  content: '';
  display: block;
  width: 2.25rem; height: 2.25rem;
  background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 18 18'%3E%3Cpath d='M2 2h14L6.6 16H16' fill='none' stroke='%23ff5a15' stroke-width='2.6' stroke-linejoin='round' stroke-linecap='round'/%3E%3C/svg%3E") center / contain no-repeat;
}
.login-brand-zyvor {
  margin: 0; font-size: clamp(1.35rem, 3vw, 1.75rem); font-weight: 600;
  letter-spacing: -0.02em; color: #1d1d1f; line-height: 1;
}
.login-wordmark {
  margin: 0; font-size: clamp(1.05rem, 2.2vw, 1.25rem); font-weight: 500;
  letter-spacing: -0.02em; color: #6e6e73;
}
.login-hero-title { margin: 0.55rem 0 0; font-size: clamp(2.75rem, 8vw, 5rem); font-weight: 700; letter-spacing: -0.035em; line-height: 1.05; color: #1d1d1f; }
.login-tagline { margin: 1rem auto 0; max-width: 34rem; color: #6e6e73; font-size: clamp(1.05rem, 2.1vw, 1.3125rem); line-height: 1.47; }
.login-cta { display: flex; flex-wrap: wrap; justify-content: center; gap: 0.85rem; margin-top: 2rem; }
.login-cta-primary, .login-cta-secondary, button.login-cta-primary, button.login-cta-secondary {
  display: inline-flex; align-items: center; justify-content: center; min-height: 2.75rem;
  padding: 0.7rem 1.35rem; border-radius: 980px; font-size: 1.0625rem; cursor: pointer; font-family: inherit;
}
.login-cta-primary, button.login-cta-primary { border: none; background: var(--accent, #0071e3); color: #fff; }
.login-cta-secondary, button.login-cta-secondary { border: 1px solid var(--accent, #0071e3); background: #fff; color: var(--accent, #0071e3); }
.login-chapter-note { margin: 2.25rem 0 0; font-size: 0.75rem; color: #98989d; }

.login-localnav {
  position: sticky; top: 0; z-index: 5; display: flex; flex-wrap: wrap; justify-content: center;
  gap: 0.35rem 1.25rem; padding: 0.75rem 1rem; background: rgba(255, 255, 255, 0.82);
  backdrop-filter: saturate(180%) blur(16px); -webkit-backdrop-filter: saturate(180%) blur(16px);
  border-bottom: 1px solid rgba(29, 29, 31, 0.08); font-size: 0.75rem; font-weight: 500; letter-spacing: -0.01em;
}
.login-localnav a { color: var(--accent, #0071e3); text-decoration: none; cursor: pointer; }
.login-localnav a:hover { text-decoration: underline; }
.login-localnav-host {
  color: #6e6e73; font-family: var(--font-mono); font-size: 0.6875rem;
  max-width: 100%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
}

/* "This machine" — apple.com "where you are" dark chapter */
.login-chapter-destination { background: radial-gradient(120% 100% at 50% 0%, #1a1a1d 0%, #000000 65%); color: #fff; text-align: center; }
.login-chapter-destination .login-chapter-inner { max-width: 48rem; }
.login-chapter-kicker { margin: 0; font-size: 0.8125rem; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase; color: rgba(255,255,255,0.45); }
.login-chapter-destination .login-hero-title, .login-chapter-destination .login-dest-title {
  margin: 0.65rem 0 0; font-size: clamp(2.5rem, 7vw, 4.5rem); font-weight: 700; letter-spacing: -0.035em;
  line-height: 1.05; color: #fff; word-break: break-word;
}
.login-chapter-destination .login-tagline { color: rgba(255,255,255,0.72); }
.login-dest-facts { display: grid; grid-template-columns: repeat(auto-fit, minmax(10rem, 1fr)); gap: 1.25rem 1.5rem; width: 100%; margin: 2.25rem auto 0; padding: 0; list-style: none; text-align: left; }
.login-dest-fact { border-top: 1px solid rgba(255,255,255,0.14); padding-top: 0.85rem; }
.login-dest-fact-label { display: block; margin: 0 0 0.35rem; font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.06em; text-transform: uppercase; color: rgba(255,255,255,0.45); }
.login-dest-fact-value { display: block; font-family: var(--font-mono); font-size: clamp(0.9375rem, 2vw, 1.125rem); font-weight: 500; letter-spacing: -0.02em; color: #fff; word-break: break-all; font-variant-numeric: tabular-nums; }
.login-dest-fact-value.is-display { font-family: var(--font-display); font-size: clamp(1.125rem, 2.4vw, 1.375rem); font-weight: 600; }
.login-chapter-destination .login-cta-secondary { border-color: rgba(255,255,255,0.55); background: transparent; color: #fff; }
.login-chapter-destination .login-cta-secondary:hover { background: rgba(255,255,255,0.1); border-color: #fff; }

/* Sign-in chapter */
.login-chapter-sign-in { background: #f5f5f7; justify-content: center; }
.login-sign-in-inner { max-width: 26rem; }
.login-form-heading { margin: 0 0 1rem; font-size: 1.375rem; font-weight: 600; color: #1d1d1f; }
.login-card { width: 100%; background: #fff; border: 1px solid rgba(29,29,31,0.08); border-radius: 20px; padding: 1.75rem 1.5rem; box-shadow: 0 1px 2px rgba(0,0,0,0.04); text-align: left; }
.login-shake { animation: login-shake 0.45s ease-out; }
.login-error { display: flex; gap: 0.625rem; background: rgba(255,69,58,0.1); border: 1px solid rgba(255,69,58,0.3); border-radius: 12px; padding: 0.75rem; margin-bottom: 1.5rem; }
.login-error-title { font-size: 0.875rem; font-weight: 600; color: #d70015; margin: 0; }
.login-error-msg { font-size: 0.875rem; color: #d70015; margin: 0.125rem 0 0; }
.login-field-wrap { position: relative; margin-bottom: 1rem; }
.login-field-label { display: block; font-size: 0.75rem; font-weight: 500; color: #6e6e73; margin-bottom: 0.375rem; }
.login-input { width: 100%; padding: 0.75rem 1rem; border-radius: 12px; font-size: 0.9375rem; border: 1px solid #d2d2d7; box-sizing: border-box; font-family: inherit; color: #1d1d1f; }
.login-input:focus { outline: none; border-color: var(--accent, #0071e3); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent, #0071e3) 18%, transparent); }
.login-btn-primary { display: flex; align-items: center; justify-content: center; gap: 0.375rem; width: 100%; margin-top: 1.25rem; padding: 0.8125rem 1rem; font-weight: 600; color: #fff; border-radius: 980px; border: none; background: var(--accent, #0071e3); cursor: pointer; font-family: inherit; }
.login-btn-primary:disabled { opacity: 0.45; cursor: not-allowed; }
.login-hint { color: #6e6e73; font-size: 0.75rem; text-align: center; margin-top: 1.5rem; }
.login-remember { margin-top: 1.25rem; display: flex; align-items: center; gap: 0.625rem; cursor: pointer; font-size: 0.8125rem; color: #6e6e73; }
.login-advanced-toggle { margin-top: 1rem; background: none; border: none; color: var(--accent, #0071e3); font-size: 0.8125rem; cursor: pointer; font-family: inherit; }
.login-advanced { margin-top: 0.75rem; padding-top: 0.75rem; border-top: 1px solid #d2d2d7; }
.login-secondary-btn {
  width: 100%; margin-top: 0.5rem; padding: 0.8125rem 1rem; border-radius: 980px;
  border: 1px solid #d2d2d7; background: #fff; color: #1d1d1f; font-weight: 600; cursor: pointer; font-family: inherit;
}
.login-secondary-btn:disabled { opacity: 0.45; cursor: not-allowed; }
.login-foot { margin-top: 1.5rem; text-align: center; font-size: 0.75rem; color: #98989d; }
.login-foot a { color: var(--accent, #0071e3); text-decoration: none; }

@media (prefers-reduced-motion: reduce) {
  .login-chapter, .login-shake { animation: none !important; }
  .login-store-scroll { scroll-snap-type: none; }
}
`;
