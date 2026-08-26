// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Apple.com primary + iPhone 17 finish accents + Zeus command-deck dark depth.
// Shell IA from ../aurora; glass/motion from ../zeus-os/ui.

if (typeof document !== 'undefined' && !document.getElementById('zyvor-keyframes')) {
  const style = document.createElement('style');
  style.id = 'zyvor-keyframes';
  style.textContent = `
    @keyframes zyvor-fade-up { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes zyvor-shimmer { 0% { background-position: -200% 0; } 100% { background-position: 200% 0; } }
    @keyframes relay-orbit-ring { from { stroke-dashoffset: 480; opacity: 0.3; } to { stroke-dashoffset: 0; opacity: 0.92; } }
    @keyframes relay-theatre-enter { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
    .relay-orbit-ring { animation: relay-orbit-ring 1.1s cubic-bezier(.4,0,.2,1) forwards; }
    .relay-theatre-enter { animation: relay-theatre-enter 0.55s cubic-bezier(0.22, 1, 0.36, 1) both; }
  `;
  document.head.appendChild(style);
}

export const NAV_H = 44;
export const SUBNAV_H = 40;
export const NAV_TOTAL = NAV_H + SUBNAV_H;
export const CONTENT_MAX = 1180;
export const GUTTER = 22;

export const LIGHT = {
  bg: '#FFFFFF',
  panel: '#FFFFFF',
  panel2: '#F5F5F7',
  panel3: '#FBFBFD',
  line: '#D2D2D7',
  hairline: 'rgba(29,29,31,0.07)',
  surface1: 'rgba(29,29,31,0.02)',
  surface2: 'rgba(29,29,31,0.05)',
  text: '#1D1D1F',
  muted: '#6E6E73',
  muted2: '#86868B',
  accent: '#0071E3',
  accentFill: '#0071E3',
  accentDeep: '#0077ED',
  accentTint: '#E8F1FD',
  ctaBlue: '#0071E3',
  navBg: 'rgba(255,255,255,0.72)',
  navBgOpen: 'rgba(255,255,255,0.96)',
  navBorder: 'rgba(20,22,26,0.08)',
  navHover: 'rgba(20,22,26,0.05)',
  glassBg: '#FFFFFF',
  glassElevated: '#FFFFFF',
  glassStrong: '#FBFBFD',
  glassBorder: '#D2D2D7',
  glassShadow: '0 2px 8px rgba(0,0,0,0.04)',
  green: '#248A3D',
  greenSoft: '#EAF6EF',
  amber: '#BF4800',
  amberSoft: '#FFF6E6',
  red: '#D70015',
  redSoft: 'rgba(215,0,21,0.1)',
  blue: '#0071E3',
  blueSoft: '#E8F1FD',
  cyan: '#0891B2',
  pink: '#E11D48',
  teal: '#0D9488',
  purple: '#7C3AED',
  dark: '#2D2D2F',
  darkDeep: '#1D1D1F',
  heroText: '#F5F5F7',
  heroMuted: '#A1A1A6',
  white: '#FFFFFF',
  black: '#000000',
  lavender: '#9B87C7',
  lavenderSoft: '#F0EAF8',
  sage: '#6B7F4A',
  sageSoft: '#EEF3E4',
  mistBlue: '#5B8FB9',
  mistBlueSoft: '#E4EEF5',
  deepBlue: '#1B3A5C',
  deepBlueSoft: '#E6EDF5',
};

export const DARK = {
  bg: '#0B0F14',
  panel: '#141A22',
  panel2: '#1A2230',
  panel3: '#222C3A',
  line: 'rgba(255,255,255,0.12)',
  hairline: 'rgba(255,255,255,0.07)',
  surface1: 'rgba(245,245,247,0.02)',
  surface2: 'rgba(245,245,247,0.05)',
  text: '#F5F5F7',
  muted: '#A1A1A6',
  muted2: '#86868B',
  accent: '#0A84FF',
  accentFill: '#0A84FF',
  accentDeep: '#409CFF',
  accentTint: 'rgba(10,132,255,0.16)',
  ctaBlue: '#0A84FF',
  navBg: 'rgba(11,15,20,0.82)',
  navBgOpen: 'rgba(11,15,20,0.96)',
  navBorder: 'rgba(255,255,255,0.08)',
  navHover: 'rgba(255,255,255,0.08)',
  glassBg: 'rgba(20,26,34,0.88)',
  glassElevated: 'rgba(26,34,48,0.92)',
  glassStrong: 'rgba(20,26,34,0.95)',
  glassBorder: 'rgba(255,255,255,0.1)',
  glassShadow: '0 16px 40px -24px rgba(0,0,0,0.65)',
  green: '#30D158',
  greenSoft: 'rgba(48,209,88,0.14)',
  amber: '#FF9F0A',
  amberSoft: 'rgba(255,159,10,0.14)',
  red: '#FF453A',
  redSoft: 'rgba(255,69,58,0.14)',
  blue: '#0A84FF',
  blueSoft: 'rgba(10,132,255,0.16)',
  cyan: '#64D2FF',
  pink: '#FF375F',
  teal: '#64D2FF',
  purple: '#BF5AF2',
  dark: '#2D2D2F',
  darkDeep: '#000000',
  heroText: '#F5F5F7',
  heroMuted: '#A1A1A6',
  white: '#FFFFFF',
  black: '#000000',
  lavender: '#C4AEE0',
  lavenderSoft: 'rgba(196,174,224,0.16)',
  sage: '#B7CB94',
  sageSoft: 'rgba(183,203,148,0.16)',
  mistBlue: '#8FB6E3',
  mistBlueSoft: 'rgba(143,182,227,0.16)',
  deepBlue: '#6B9FD4',
  deepBlueSoft: 'rgba(107,159,212,0.16)',
};

export const R = { sm: 8, md: 12, lg: 18, xl: 24, xxl: 28, pill: 980, card: 18 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

export const SHADOW = {
  e1: { shadowColor: '#1D1D1F', shadowOpacity: 0.06, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  e2: { shadowColor: '#1D1D1F', shadowOpacity: 0.08, shadowRadius: 20, shadowOffset: { width: 0, height: 6 }, elevation: 4 },
  e3: { shadowColor: '#1D1D1F', shadowOpacity: 0.14, shadowRadius: 48, shadowOffset: { width: 0, height: 18 }, elevation: 10 },
  card: { shadowColor: '#000', shadowOpacity: 0.08, shadowRadius: 16, shadowOffset: { width: 0, height: 4 }, elevation: 8 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.45, shadowRadius: 24, shadowOffset: { width: 0, height: 8 }, elevation: 12 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '160ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '350ms', transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)' },
};

export function glassNav(C, open = false) {
  return {
    backgroundColor: open ? C.navBgOpen : C.navBg,
    backdropFilter: 'saturate(180%) blur(20px)',
    WebkitBackdropFilter: 'saturate(180%) blur(20px)',
  };
}

export function glassSection(C, dark = false) {
  return {
    backgroundColor: C.glassBg,
    backgroundImage: dark
      ? `linear-gradient(155deg, rgba(245,245,247,0.06) 0%, rgba(245,245,247,0.02) 100%)`
      : `linear-gradient(155deg, rgba(29,29,31,0.04) 0%, rgba(29,29,31,0.01) 100%)`,
    backdropFilter: 'blur(40px) saturate(1.2)',
    WebkitBackdropFilter: 'blur(40px) saturate(1.2)',
    boxShadow: dark ? '0 1px 0 rgba(255,255,255,0.05) inset, 0 16px 40px -24px rgba(0,0,0,0.55)' : '0 1px 0 rgba(255,255,255,0.6) inset, 0 8px 24px -16px rgba(0,0,0,0.08)',
  };
}

export function hairline(C, mode = 'light') {
  return mode === 'dark' ? C.hairline : C.line;
}

export const FONT = {
  display: '-apple-system, BlinkMacSystemFont, "SF Pro Display", "SF Pro Text", system-ui, sans-serif',
  body: '-apple-system, BlinkMacSystemFont, "SF Pro Text", system-ui, sans-serif',
  mono: 'SF Mono, IBM Plex Mono, ui-monospace, monospace',
};

export function prefersReducedMotion() {
  if (typeof window === 'undefined' || !window.matchMedia) return false;
  try {
    return window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  } catch {
    return false;
  }
}

export function staggerIn(index = 0) {
  if (prefersReducedMotion()) return {};
  return {
    animationName: 'zyvor-fade-up',
    animationDuration: '500ms',
    animationTimingFunction: 'ease-out',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 50 + 50}ms`,
  };
}

export function theatreEnter(index = 0) {
  if (prefersReducedMotion()) return {};
  return {
    animationName: 'relay-theatre-enter',
    animationDuration: '550ms',
    animationTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 50 + 80}ms`,
  };
}

export function skeletonShimmer(C) {
  const base = { backgroundColor: C.panel2, overflow: 'hidden' };
  if (prefersReducedMotion()) return base;
  return {
    ...base,
    backgroundImage: `linear-gradient(90deg, ${C.panel2} 25%, ${C.glassBorder} 50%, ${C.panel2} 75%)`,
    backgroundSize: '200% 100%',
    animationName: 'zyvor-shimmer',
    animationDuration: '1.6s',
    animationTimingFunction: 'linear',
    animationIterationCount: 'infinite',
  };
}

export function gradientText(from, to, fallback) {
  if (typeof document === 'undefined') return { color: fallback };
  return {
    backgroundImage: `linear-gradient(90deg, ${from}, ${to})`,
    backgroundClip: 'text',
    WebkitBackgroundClip: 'text',
    color: 'transparent',
  };
}

export function finishTone(C, tone) {
  const map = {
    mistBlue: { fg: C.mistBlue, bg: C.mistBlueSoft },
    lavender: { fg: C.lavender, bg: C.lavenderSoft },
    sage: { fg: C.sage, bg: C.sageSoft },
    deepBlue: { fg: C.deepBlue, bg: C.deepBlueSoft },
    blue: { fg: C.blue, bg: C.blueSoft },
    green: { fg: C.green, bg: C.greenSoft },
    amber: { fg: C.amber, bg: C.amberSoft },
    red: { fg: C.red, bg: C.redSoft },
  };
  return map[tone] || map.blue;
}
