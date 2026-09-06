// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Generic, screen-agnostic version of the login page's apple.com/airpods-style
// "chapter" scroll-snap mechanic (see premiumLoginCss.js), reused by
// StoreChapterShell for Dashboard/Onboarding/Event Detail web variants.
// Deliberately namespaced under `.chapter*` (not `.login-*`) so it never
// collides with or risks the login page's own styles.

export default `
@keyframes chapter-fade-in-up {
  from { opacity: 0; transform: translateY(10px); }
  to { opacity: 1; transform: translateY(0); }
}
.chapter-page {
  isolation: isolate; position: relative; overflow: hidden;
  height: 100dvh; max-height: 100dvh; width: 100%; display: flex; flex-direction: column;
  color: hsl(240 6% 10%); background: hsl(0 0% 100%);
  font-family: var(--font-display, -apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Helvetica Neue', sans-serif);
  -webkit-font-smoothing: antialiased;
}
.chapter-scroll { flex: 1; min-height: 0; overflow-x: hidden; overflow-y: auto; scroll-snap-type: y proximity; }
.chapter {
  box-sizing: border-box; width: 100%; min-height: 100dvh; scroll-snap-align: start;
  display: flex; flex-direction: column; justify-content: center; align-items: center;
  padding: clamp(2rem, 6vh, 4rem) clamp(1.25rem, 5vw, 3rem);
  background: hsl(240 5% 96%); text-align: center;
  animation: chapter-fade-in-up 0.55s cubic-bezier(0.16, 1, 0.3, 1) both;
}
.chapter--hero { background: hsl(0 0% 100%); }
.chapter--ink { background: radial-gradient(120% 100% at 50% 0%, #1a1a1d 0%, #000000 65%); color: hsl(0 0% 100%); }
.chapter-inner { width: 100%; max-width: 46rem; margin-inline: auto; display: flex; flex-direction: column; align-items: center; }
.chapter-kicker {
  margin: 0; font-size: 0.8125rem; font-weight: 600; letter-spacing: 0.08em; text-transform: uppercase;
  color: hsl(240 3% 46%);
}
.chapter--ink .chapter-kicker { color: hsl(0 0% 100% / 0.45); }
.chapter-title {
  margin: 0.65rem 0 0; font-size: clamp(2.5rem, 7vw, 4.5rem); font-weight: 600; letter-spacing: -0.035em;
  line-height: 1.05; color: hsl(240 6% 10%); word-break: break-word;
}
.chapter--ink .chapter-title { color: hsl(0 0% 100%); font-weight: 700; }
.chapter-tagline {
  margin: 1rem auto 0; max-width: 34rem; color: hsl(240 3% 46%); font-size: clamp(1.05rem, 2.1vw, 1.3125rem);
  line-height: 1.47;
}
.chapter--ink .chapter-tagline { color: hsl(0 0% 100% / 0.72); }
.chapter-visual { width: 100%; max-width: 36rem; margin: 2.25rem auto 0; }
.chapter-cta { display: flex; flex-wrap: wrap; justify-content: center; gap: 0.85rem; margin-top: 2rem; }
.chapter-cta-primary, button.chapter-cta-primary {
  display: inline-flex; align-items: center; justify-content: center; min-height: 2.75rem;
  padding: 0.7rem 1.35rem; border-radius: 980px; font-size: 1.0625rem; cursor: pointer; font-family: inherit;
  border: none; background: hsl(211 100% 45%); color: #fff;
}
.chapter--ink .chapter-cta-primary, .chapter--ink button.chapter-cta-primary {
  background: #fff; color: hsl(240 6% 10%);
}
.chapter-spec-grid {
  display: grid; grid-template-columns: repeat(auto-fit, minmax(11rem, 1fr));
  gap: 1.25rem 1.5rem; width: 100%; margin: 2.25rem auto 0; padding: 0; list-style: none; text-align: left;
}
.chapter-spec {
  border-top: 1px solid hsl(240 6% 10% / 0.12); padding-top: 0.85rem;
}
.chapter--ink .chapter-spec { border-top-color: hsl(0 0% 100% / 0.14); }
.chapter-spec-label {
  display: block; margin: 0 0 0.35rem; font-size: 0.6875rem; font-weight: 600; letter-spacing: 0.06em;
  text-transform: uppercase; color: hsl(240 3% 46%);
}
.chapter--ink .chapter-spec-label { color: hsl(0 0% 100% / 0.45); }
.chapter-spec-value {
  display: block; font-size: clamp(1rem, 2.2vw, 1.1875rem); font-weight: 600; letter-spacing: -0.02em;
  color: hsl(240 6% 10%);
}
.chapter--ink .chapter-spec-value { color: hsl(0 0% 100%); }
.chapter-console {
  min-height: 100dvh; scroll-snap-align: start; background: hsl(240 5% 96%); animation: none;
  display: block; text-align: left;
  padding: clamp(1.125rem, 3vw, 2rem) clamp(1.125rem, 3vw, 2rem) 6rem;
}
.chapter-localnav {
  position: sticky; top: 0; z-index: 5; display: flex; flex-wrap: wrap; justify-content: center;
  gap: 0.35rem 1.25rem; padding: 0.75rem 1rem; background: hsl(0 0% 100% / 0.82);
  backdrop-filter: saturate(180%) blur(16px); -webkit-backdrop-filter: saturate(180%) blur(16px);
  border-bottom: 1px solid hsl(240 6% 10% / 0.08); font-size: 0.75rem; font-weight: 500; letter-spacing: -0.01em;
}
.chapter-localnav a { color: hsl(211 100% 40%); text-decoration: none; cursor: pointer; }
.chapter-localnav a:hover { text-decoration: underline; }
@media (prefers-reduced-motion: reduce) {
  .chapter { animation: none !important; }
  .chapter-scroll { scroll-snap-type: none; }
}
`;
