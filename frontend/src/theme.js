// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// react-native-web style objects can reference a CSS animation by name but
// can't declare its @keyframes — inject the two this app uses (staggerIn,
// the skeleton shimmer) into the document once, on web only. No-op on
// native and in any environment without a DOM.
if (typeof document !== 'undefined' && !document.getElementById('zyvor-keyframes')) {
  const style = document.createElement('style');
  style.id = 'zyvor-keyframes';
  style.textContent = `
    @keyframes zyvor-fade-up { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes zyvor-shimmer { 0% { background-position: -200% 0; } 100% { background-position: 200% 0; } }
  `;
  document.head.appendChild(style);
}

// Neutral-first palette with Apple.com blue for primary actions and iPhone 17
// finish tints for secondary buttons and decorative tags.
// Primary: `accent` == `blue` == `ctaBlue` (#0071E3 light / #2997FF dark).
// Secondary buttons: mistBlue / lavender / sage soft backgrounds.
// Semantic green / amber / red unchanged — see docs/UX.md.

// Same key shape in both palettes — components read C.<key> without caring
// which mode is active; only the values differ.
export const LIGHT = {
  bg: '#FFFFFF', panel: '#FFFFFF', panel2: '#F5F5F7', panel3: '#E8E8ED',
  line: '#D2D2D7', text: '#1D1D1F', muted: '#6E6E73', muted2: '#86868B',
  accent: '#0071E3', accentFill: '#0071E3', accentDeep: '#0058B0', accentTint: '#E8F1FD',
  ctaBlue: '#0071E3',
  green: '#0F7B4F', greenSoft: '#EAF6EF',
  amber: '#8A5A00', amberSoft: '#FFF6E6',
  red: '#B3261E', redSoft: '#FDECEA',
  blue: '#0071E3', blueSoft: '#EAF2FE', cyan: '#0891B2',
  dark: '#2D2D2F', darkDeep: '#1D1D1F',
  heroText: '#F5F5F7', heroMuted: '#A1A1A6',
  white: '#FFFFFF', black: '#000000',
  lavender: '#9B87C7', lavenderSoft: '#F0EAF8',
  sage: '#6B7F4A', sageSoft: '#EEF3E4',
  mistBlue: '#5B8FB9', mistBlueSoft: '#E4EEF5',
  deepBlue: '#1B3A5C', deepBlueSoft: '#E6EDF5',
};

export const DARK = {
  bg: '#000000', panel: '#1D1D1F', panel2: '#000000', panel3: '#2D2D2F',
  line: 'rgba(255,255,255,.14)', text: '#F5F5F7', muted: '#A1A1A6', muted2: '#86868B',
  accent: '#2997FF', accentFill: '#2997FF', accentDeep: '#0071E3', accentTint: 'rgba(41,151,255,.16)',
  ctaBlue: '#2997FF',
  green: '#6EE7B7', greenSoft: 'rgba(34,197,94,.14)',
  amber: '#FBBF24', amberSoft: 'rgba(245,158,11,.14)',
  red: '#FCA5A5', redSoft: 'rgba(239,68,68,.14)',
  blue: '#2997FF', blueSoft: 'rgba(41,151,255,.16)', cyan: '#67E8F9',
  dark: '#2D2D2F', darkDeep: '#000000',
  heroText: '#F5F5F7', heroMuted: '#A1A1A6',
  white: '#FFFFFF', black: '#000000',
  lavender: '#C4AEE0', lavenderSoft: 'rgba(196,174,224,.16)',
  sage: '#B7CB94', sageSoft: 'rgba(183,203,148,.16)',
  mistBlue: '#8FB6E3', mistBlueSoft: 'rgba(143,182,227,.16)',
  deepBlue: '#6B9FD4', deepBlueSoft: 'rgba(107,159,212,.16)',
};

export const R = { sm: 6, md: 12, lg: 20, xl: 24, xxl: 28, pill: 100, card: 10 };

// 4pt spacing scale — matches zyvor.dev's --hs-s1..s10 exactly.
export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

// Elevation — zyvor.dev's e1/e2/e3 recipe. Same numbers in both modes: on the
// near-black dark surfaces the shadow itself all but disappears (depth there
// comes from bg/panel/panel2 layering instead), matching the live site.
export const SHADOW = {
  e1: { shadowColor: '#1D1D1F', shadowOpacity: 0.06, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  e2: { shadowColor: '#1D1D1F', shadowOpacity: 0.08, shadowRadius: 20, shadowOffset: { width: 0, height: 6 }, elevation: 4 },
  e3: { shadowColor: '#1D1D1F', shadowOpacity: 0.14, shadowRadius: 48, shadowOffset: { width: 0, height: 18 }, elevation: 10 },
  card: { shadowColor: '#000', shadowOpacity: 0.3, shadowRadius: 50, shadowOffset: { width: 0, height: 16 }, elevation: 14 },
};

// Motion — timing only, mode-independent. react-native-web passes these
// through as real CSS transitions on web; unknown keys are silently ignored
// on native.
export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '120ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
};

// Frosted-glass nav recipe, matching apple.com's live #ac-globalnav
// (measured via getComputedStyle: saturate(1.8) blur(20px) over an ~80%
// translucent surface). react-native-web passes backdropFilter through as
// real CSS; browsers without support just show the translucent bg alone.
export function glassNav(C) {
  return { backgroundColor: C.bg + 'CC', backdropFilter: 'saturate(1.8) blur(20px)' };
}

// Self-hosted webfonts (frontend/assets/fonts/, loaded via expo-font in
// App.js) — Archivo for display/headings, Inter for body.
export const FONT = { display: 'Archivo', body: 'Inter' };

// True only on web with the OS/browser's reduce-motion setting on. Native
// has no equivalent signal and no CSS-keyframe animation to suppress, so it
// always reads false there.
export function prefersReducedMotion() {
  if (typeof window === 'undefined' || !window.matchMedia) return false;
  try {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  } catch {
    return false;
  }
}

// Staggered fade-up entrance for cards rendered in a list/grid — a plain CSS
// keyframe animation smuggled through react-native-web's style pass-through,
// same trick as glassNav's backdropFilter and MOTION's transitionProperty:
// real CSS on web, silently ignored (renders in its final state) on native.
// Respects prefers-reduced-motion by skipping the animation entirely.
export function staggerIn(index = 0) {
  if (prefersReducedMotion()) return {};
  return {
    animationName: 'zyvor-fade-up',
    animationDuration: '360ms',
    animationTimingFunction: 'cubic-bezier(.4,0,.2,1)',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 50}ms`,
  };
}

// Shimmer sweep for Skeleton placeholders — a moving highlight band over a
// flat base color. Web-only (see staggerIn); native renders the flat base
// color with no motion, which still reads fine as a placeholder.
export function skeletonShimmer(C) {
  const base = {
    backgroundColor: C.panel3,
    overflow: 'hidden',
  };
  if (prefersReducedMotion()) return base;
  return {
    ...base,
    backgroundImage: `linear-gradient(90deg, ${C.panel3} 25%, ${C.panel2} 50%, ${C.panel3} 75%)`,
    backgroundSize: '200% 100%',
    animationName: 'zyvor-shimmer',
    animationDuration: '1.6s',
    animationTimingFunction: 'linear',
    animationIterationCount: 'infinite',
  };
}

// Two-tone gradient-clipped headline text — web-only (background-clip: text
// has no native equivalent). `fallback` is the plain color used everywhere
// else (native, and any non-DOM environment) — required, not optional,
// since setting color:'transparent' without a working backgroundClip would
// make the text invisible rather than gracefully degrade.
export function gradientText(from, to, fallback) {
  if (typeof document === 'undefined') return { color: fallback };
  return {
    backgroundImage: `linear-gradient(90deg, ${from}, ${to})`,
    backgroundClip: 'text',
    WebkitBackgroundClip: 'text',
    color: 'transparent',
  };
}
