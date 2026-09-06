// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

/** Terminal console CSS: mono fonts, black canvas, ANSI accents. */

export default `
@import url('https://fonts.googleapis.com/css2?family=JetBrains+Mono:wght@400;500;600;700&display=swap');

:root {
  --accent: #32d74b;
  --accent2: #30db5b;
  --accent-glow: rgba(50, 215, 75, 0.28);
  --cyan: #64d2ff;
  --amber: #ffd60a;
  --magenta: #bf5af2;
  --red: #ff453a;
  --orange: #ff9f0a;
  --font-display: "SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace;
  --font-text: "SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace;
  --font-mono: "SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace;
  color-scheme: dark;
}

[data-theme="light"] {
  --accent: #248a3d;
  --accent2: #1b6b30;
  --accent-glow: rgba(40, 205, 65, 0.2);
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
  background: radial-gradient(circle, rgba(50, 215, 75, 0.12), transparent 68%);
  filter: blur(2px);
  opacity: 0.55;
}
[data-theme="light"] .relay-ambient {
  background: radial-gradient(circle, rgba(40, 205, 65, 0.1), transparent 68%);
  opacity: 0.4;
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

/* —— Login: Terminal.app window —— */
.relay-login-page {
  min-height: 100dvh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  position: relative;
  isolation: isolate;
  background: #000;
  color: #f5f5f7;
  font-family: var(--font-text);
}
.relay-login-page::before {
  content: "";
  position: absolute;
  inset: 0;
  pointer-events: none;
  background:
    radial-gradient(50% 40% at 20% 10%, rgba(50, 215, 75, 0.08), transparent 60%),
    radial-gradient(40% 35% at 85% 80%, rgba(100, 210, 255, 0.06), transparent 55%);
}
.relay-login-card {
  position: relative;
  z-index: 1;
  width: min(420px, 100%);
  background: #0c0c0c;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  padding: 0;
  box-shadow: 0 24px 80px rgba(0, 0, 0, 0.65), 0 0 0 1px rgba(50, 215, 75, 0.08);
  overflow: hidden;
}
.relay-login-titlebar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px 14px;
  background: #1a1a1a;
  border-bottom: 1px solid rgba(255, 255, 255, 0.08);
}
.relay-login-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
}
.relay-login-dot.r { background: #ff5f57; }
.relay-login-dot.y { background: #febc2e; }
.relay-login-dot.g { background: #28c840; }
.relay-login-titlebar span {
  flex: 1;
  text-align: center;
  font-size: 12px;
  color: #8e8e93;
  margin-right: 48px;
}
.relay-login-body {
  padding: 22px 20px 20px;
}
.relay-login-brand {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 6px;
  margin-bottom: 18px;
  text-align: left;
}
.relay-login-brand strong {
  font-family: var(--font-display);
  font-size: 15px;
  font-weight: 600;
  color: var(--accent);
  letter-spacing: -0.02em;
}
.relay-login-brand span {
  font-size: 12px;
  color: #8e8e93;
}
.relay-login-prompt {
  color: var(--cyan);
  font-size: 12px;
  margin-bottom: 14px;
}
.relay-login-prompt em {
  color: var(--amber);
  font-style: normal;
}
.relay-login-field {
  display: grid;
  gap: 6px;
  margin-bottom: 12px;
  font-size: 11px;
  font-weight: 500;
  color: #8e8e93;
}
.relay-login-field input {
  width: 100%;
  box-sizing: border-box;
  border: 1px solid rgba(255, 255, 255, 0.14);
  background: #000;
  color: #f5f5f7;
  border-radius: 8px;
  padding: 10px 12px;
  font-size: 13px;
  font-family: var(--font-mono);
  outline: none;
  caret-color: var(--accent);
}
.relay-login-field input:focus {
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 25%, transparent);
}
.relay-login-error {
  margin: 0 0 12px;
  padding: 10px 12px;
  border-radius: 8px;
  background: rgba(255, 69, 58, 0.12);
  border: 1px solid rgba(255, 69, 58, 0.35);
  color: var(--red);
  font-size: 12px;
}
.relay-login-primary {
  width: 100%;
  border: 0;
  border-radius: 8px;
  padding: 11px 16px;
  background: var(--accent);
  color: #000;
  font-size: 13px;
  font-weight: 700;
  cursor: pointer;
  font-family: var(--font-mono);
  box-shadow: 0 0 20px var(--accent-glow);
}
.relay-login-primary:hover { background: var(--accent2); }
.relay-login-primary:disabled { opacity: 0.45; cursor: not-allowed; box-shadow: none; }
.relay-login-secondary {
  width: 100%;
  margin-top: 8px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 8px;
  padding: 10px 16px;
  background: transparent;
  color: var(--cyan);
  font-size: 13px;
  cursor: pointer;
  font-family: var(--font-mono);
}
.relay-login-secondary:hover { background: rgba(100, 210, 255, 0.08); }
.relay-login-advanced {
  margin-top: 16px;
  padding-top: 14px;
  border-top: 1px solid rgba(255, 255, 255, 0.08);
}
.relay-login-toggle {
  background: none;
  border: 0;
  color: var(--magenta);
  font-size: 12px;
  cursor: pointer;
  padding: 0;
  margin-bottom: 10px;
  font-family: var(--font-mono);
}
.relay-login-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 10px 0 14px;
  font-size: 12px;
  color: #8e8e93;
}
.relay-login-foot {
  margin-top: 16px;
  text-align: left;
  font-size: 11px;
  color: #6e6e73;
}
.relay-login-foot a { color: var(--orange); text-decoration: none; }
`;
