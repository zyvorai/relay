// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

export default `
:root {
  --apple-ink: #1d1d1f;
  --apple-muted: #6e6e73;
  --apple-paper: #f5f5f7;
  --apple-border: #d2d2d7;
  --apple-action: #0071e3;
  --font-display: -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Inter', 'Helvetica Neue', sans-serif;
}
html, body, #root { height: 100%; }
body.relay-store-body {
  margin: 0; font-family: var(--font-display);
  -webkit-font-smoothing: antialiased;
  background: var(--apple-paper); color: var(--apple-ink);
}
body.relay-store-body ::selection { background: rgba(0, 113, 227, 0.25); }
::-webkit-scrollbar { width: 8px; height: 8px; }
::-webkit-scrollbar-thumb { background: rgba(0,0,0,0.15); border-radius: 999px; }

.store-btn-primary {
  background: var(--apple-action) !important; color: #fff !important;
  border: none !important; border-radius: 980px !important; font-weight: 600 !important;
}
.store-btn-secondary {
  background: #fff !important; color: var(--apple-action) !important;
  border: 1px solid var(--apple-action) !important; border-radius: 980px !important;
}
.store-section-title {
  font-size: clamp(1.75rem, 4vw, 2.5rem); font-weight: 600;
  letter-spacing: -0.03em; color: var(--apple-ink); margin: 0;
}
.store-section-lede { font-size: 1.0625rem; color: var(--apple-muted); margin: 0.5rem 0 0; line-height: 1.47; }
.store-carousel { overflow-x: auto; scroll-snap-type: x proximity; margin: 0 -1rem; padding: 0 1rem; }
.store-carousel-track { display: flex; gap: 1rem; padding-bottom: 0.5rem; }
.store-card {
  flex: 0 0 280px; scroll-snap-align: start; background: #fff; border-radius: 18px;
  padding: 1.25rem; border: 1px solid rgba(0,0,0,0.06); box-shadow: 0 1px 2px rgba(0,0,0,0.04);
}
.store-card-eyebrow { font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.04em; color: var(--apple-action); text-transform: uppercase; margin: 0 0 0.35rem; }
.store-card-title { font-size: 1.125rem; font-weight: 600; letter-spacing: -0.02em; color: var(--apple-ink); margin: 0; }
.store-card-tagline { font-size: 0.875rem; color: var(--apple-muted); margin: 0.35rem 0 0; }
.store-card-meta { font-size: 0.8125rem; color: var(--apple-muted); margin-top: 0.75rem; }
.store-category-rail { display: flex; flex-wrap: wrap; gap: 0.5rem; margin: 1.25rem 0; }
.store-category-pill {
  display: inline-flex; align-items: center; gap: 0.35rem; padding: 0.45rem 0.875rem;
  border-radius: 980px; border: 1px solid var(--apple-border); background: #fff;
  font-size: 0.8125rem; font-weight: 500; color: var(--apple-ink); cursor: pointer; font-family: inherit;
}
.store-category-pill-active { background: rgba(0,113,227,0.08); border-color: var(--apple-action); color: var(--apple-action); }
.relay-palette-scrim { position: fixed; inset: 0; background: rgba(0,0,0,0.25); backdrop-filter: blur(4px); z-index: 50; align-items: flex-start; justify-content: center; padding-top: 15vh; }
`;
