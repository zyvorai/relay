// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

/** Lean console CSS: fonts, ambient, a11y. Tokens live in theme.js. */

export default `
@import url('https://fonts.googleapis.com/css2?family=Outfit:wght@500;600;700&family=Source+Sans+3:wght@400;500;600;700&display=swap');

:root {
  --accent: #cc420a;
  --accent2: #e04f12;
  --accent-glow: rgba(204, 66, 10, 0.2);
  --font-display: "Outfit", "Source Sans 3", system-ui, sans-serif;
  --font-text: "Source Sans 3", "Outfit", system-ui, sans-serif;
  --font-mono: ui-monospace, "JetBrains Mono", Consolas, monospace;
  color-scheme: light;
}

[data-theme="dark"] {
  --accent: #f97316;
  --accent2: #ff7a2e;
  --accent-glow: rgba(249, 115, 22, 0.22);
  color-scheme: dark;
}

html, body, #root {
  margin: 0;
  min-height: 100%;
  font-family: var(--font-text);
  -webkit-font-smoothing: antialiased;
  text-rendering: optimizeLegibility;
}

.relay-console-body {
  background: #f0f2f5;
}
[data-theme="dark"] .relay-console-body {
  background: #12161e;
}

.relay-ambient {
  position: fixed;
  pointer-events: none;
  z-index: 0;
  width: 520px;
  height: 520px;
  right: -180px;
  top: -220px;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(255, 90, 21, 0.14), transparent 68%);
  filter: blur(2px);
  opacity: 0.45;
}

@keyframes relay-fade-up {
  from { opacity: 0; transform: translateY(8px); }
  to { opacity: 1; transform: translateY(0); }
}
@keyframes relay-shimmer {
  0% { background-position: -200% 0; }
  100% { background-position: 200% 0; }
}
@keyframes relay-view-in {
  from { opacity: 0; transform: translateY(3px); }
  to { opacity: 1; transform: none; }
}

.relay-fade-up {
  animation: relay-fade-up 0.28s ease both;
}
.relay-view-in {
  animation: relay-view-in 0.28s ease both;
}

button, input, select, textarea {
  font-family: inherit;
}

*:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--accent) 55%, transparent);
  outline-offset: 2px;
}

.relay-login-page {
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  position: relative;
  isolation: isolate;
  background: #f0f2f5;
  color: #1a2332;
  font-family: var(--font-text);
}
.relay-login-page::before {
  content: "";
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: radial-gradient(60% 45% at 50% 8%, rgba(255, 90, 21, 0.1), transparent 70%);
}
.relay-login-card {
  position: relative;
  z-index: 1;
  width: min(400px, 100%);
  background: #fff;
  border: 1px solid rgba(26, 35, 50, 0.12);
  border-radius: 16px;
  padding: 28px 24px;
  box-shadow: 0 12px 36px rgba(26, 35, 50, 0.08);
}
.relay-login-brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  margin-bottom: 22px;
  text-align: center;
}
.relay-login-brand img {
  width: 40px;
  height: 40px;
  border-radius: 12px;
  box-shadow: 0 6px 16px rgba(255, 90, 21, 0.28);
}
.relay-login-brand strong {
  font-family: var(--font-display);
  font-size: 22px;
  font-weight: 600;
  letter-spacing: -0.02em;
}
.relay-login-brand span {
  font-size: 13px;
  color: #5a6578;
}
.relay-login-field {
  display: grid;
  gap: 6px;
  margin-bottom: 12px;
  font-size: 11px;
  font-weight: 600;
  color: #5a6578;
}
.relay-login-field input {
  width: 100%;
  box-sizing: border-box;
  border: 1px solid rgba(26, 35, 50, 0.18);
  background: #f7f8fa;
  color: #1a2332;
  border-radius: 10px;
  padding: 10px 12px;
  font-size: 14px;
  outline: none;
}
.relay-login-field input:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 14%, transparent);
}
.relay-login-error {
  margin: 0 0 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: rgba(196, 60, 60, 0.1);
  color: #c43c3c;
  font-size: 13px;
}
.relay-login-primary {
  width: 100%;
  border: 0;
  border-radius: 10px;
  padding: 11px 16px;
  background: var(--accent);
  color: #fff;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 6px 18px var(--accent-glow);
}
.relay-login-primary:hover { background: var(--accent2); }
.relay-login-primary:disabled { opacity: 0.5; cursor: not-allowed; }
.relay-login-secondary {
  width: 100%;
  margin-top: 8px;
  border: 1px solid rgba(26, 35, 50, 0.12);
  border-radius: 10px;
  padding: 10px 16px;
  background: #fff;
  color: #1a2332;
  font-size: 14px;
  cursor: pointer;
}
.relay-login-secondary:hover { background: #eef1f4; }
.relay-login-advanced {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid rgba(26, 35, 50, 0.1);
}
.relay-login-toggle {
  background: none;
  border: 0;
  color: var(--accent);
  font-size: 13px;
  cursor: pointer;
  padding: 0;
  margin-bottom: 10px;
}
.relay-login-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 10px 0 14px;
  font-size: 13px;
  color: #5a6578;
}
.relay-login-foot {
  margin-top: 18px;
  text-align: center;
  font-size: 11px;
  color: #8490a3;
}
.relay-login-foot a { color: var(--accent); text-decoration: none; }
`;
