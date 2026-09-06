// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Apple Store design system — light-first, Action Blue accent (#0071e3).

import premiumLoginCss from './styles/premiumLoginCss';
import relayStoreCss from './styles/relayStoreCss';
import chapterCss from './styles/chapterCss';

if (typeof document !== 'undefined' && !document.getElementById('relay-store-styles')) {
  const style = document.createElement('style');
  style.id = 'relay-store-styles';
  style.textContent = premiumLoginCss + relayStoreCss + chapterCss + `
    @keyframes relay-fade-up { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes relay-shimmer { 0% { background-position: -200% 0; } 100% { background-position: 200% 0; } }
    .relay-fade-up { animation: relay-fade-up 0.5s cubic-bezier(0.22, 1, 0.36, 1) both; }
  `;
  document.head.appendChild(style);
  document.body?.classList.add('relay-store-body');
}

export const NAV_H = 52;
export const SUBNAV_H = 40;
export const NAV_TOTAL = NAV_H + SUBNAV_H;
export const SIDEBAR_W = 220;
export const SIDEBAR_W_COLLAPSED = 64;
export const CONTENT_MAX = 1280;
export const GUTTER = 32;

export const ACTION_BLUE = '#0071e3';

export const LIGHT = {
  bg: '#f5f5f7',
  panel: '#ffffff',
  panel2: '#f5f5f7',
  panel3: '#e8e8ed',
  line: '#d2d2d7',
  hairline: 'rgba(0,0,0,0.06)',
  surface1: '#f5f5f7',
  surface2: 'rgba(0,113,227,0.08)',
  text: '#1d1d1f',
  muted: '#6e6e73',
  muted2: '#86868b',
  accent: '#0071e3',
  accentFill: '#0071e3',
  accentDeep: '#0066cc',
  accentTint: 'rgba(0,113,227,0.08)',
  ctaBlue: '#0071e3',
  navBg: 'rgba(255,255,255,0.82)',
  navBgOpen: '#ffffff',
  navBorder: 'rgba(0,0,0,0.08)',
  navHover: 'rgba(0,0,0,0.04)',
  glassBg: '#ffffff',
  glassElevated: '#ffffff',
  glassStrong: '#ffffff',
  glassBorder: 'rgba(0,0,0,0.08)',
  glassShadow: '0 1px 2px rgba(0,0,0,0.04)',
  green: '#34c759',
  greenSoft: 'rgba(52,199,89,0.12)',
  amber: '#ff9500',
  amberSoft: 'rgba(255,149,0,0.12)',
  red: '#ff3b30',
  redSoft: 'rgba(255,59,48,0.12)',
  blue: '#0071e3',
  blueSoft: 'rgba(0,113,227,0.12)',
  cyan: '#5ac8fa',
  pink: '#ff2d55',
  teal: '#5ac8fa',
  purple: '#af52de',
  dark: '#1d1d1f',
  darkDeep: '#000000',
  heroText: '#1d1d1f',
  heroMuted: '#6e6e73',
  white: '#ffffff',
  black: '#000000',
  lavender: '#af52de',
  lavenderSoft: 'rgba(175,82,222,0.12)',
  sage: '#34c759',
  sageSoft: 'rgba(52,199,89,0.12)',
  mistBlue: '#5ac8fa',
  mistBlueSoft: 'rgba(90,200,250,0.12)',
  deepBlue: '#0071e3',
  deepBlueSoft: 'rgba(0,113,227,0.12)',
  escalated: '#af52de',
  escalatedSoft: 'rgba(175,82,222,0.12)',
  notifying: '#5ac8fa',
  notifyingSoft: 'rgba(90,200,250,0.12)',
};

export const DARK = {
  bg: '#1d1d1f',
  panel: '#2c2c2e',
  panel2: '#3a3a3c',
  panel3: '#48484a',
  line: '#48484a',
  hairline: 'rgba(255,255,255,0.08)',
  surface1: 'rgba(255,255,255,0.06)',
  surface2: 'rgba(0,113,227,0.15)',
  text: '#f5f5f7',
  muted: '#98989d',
  muted2: '#636366',
  accent: '#0a84ff',
  accentFill: '#0a84ff',
  accentDeep: '#409cff',
  accentTint: 'rgba(10,132,255,0.15)',
  ctaBlue: '#0a84ff',
  navBg: 'rgba(29,29,31,0.92)',
  navBgOpen: '#1d1d1f',
  navBorder: 'rgba(255,255,255,0.08)',
  navHover: 'rgba(255,255,255,0.06)',
  glassBg: '#2c2c2e',
  glassElevated: '#2c2c2e',
  glassStrong: '#1d1d1f',
  glassBorder: 'rgba(255,255,255,0.10)',
  glassShadow: 'none',
  green: '#30d158',
  greenSoft: 'rgba(48,209,88,0.15)',
  amber: '#ffd60a',
  amberSoft: 'rgba(255,214,10,0.15)',
  red: '#ff453a',
  redSoft: 'rgba(255,69,58,0.15)',
  blue: '#0a84ff',
  blueSoft: 'rgba(10,132,255,0.15)',
  cyan: '#64d2ff',
  pink: '#ff375f',
  teal: '#64d2ff',
  purple: '#bf5af2',
  dark: '#1d1d1f',
  darkDeep: '#000000',
  heroText: '#f5f5f7',
  heroMuted: '#98989d',
  white: '#ffffff',
  black: '#000000',
  lavender: '#bf5af2',
  lavenderSoft: 'rgba(191,90,242,0.15)',
  sage: '#30d158',
  sageSoft: 'rgba(48,209,88,0.15)',
  mistBlue: '#64d2ff',
  mistBlueSoft: 'rgba(100,210,255,0.15)',
  deepBlue: '#0a84ff',
  deepBlueSoft: 'rgba(10,132,255,0.15)',
  escalated: '#bf5af2',
  escalatedSoft: 'rgba(191,90,242,0.15)',
  notifying: '#64d2ff',
  notifyingSoft: 'rgba(100,210,255,0.15)',
};

export const R = { sm: 8, md: 12, lg: 16, xl: 20, xxl: 24, pill: 980, card: 18 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

// Cancels a ScrollView's own horizontal padding so a section bleeds edge-to-edge,
// while keeping its inner content aligned to that same padding.
export function bleed(padding, innerPadding = padding) {
  return { outer: { marginHorizontal: -padding }, inner: { paddingHorizontal: innerPadding } };
}

// Shared column-count breakpoints for card grids, so ultra-wide monitors add
// columns instead of over-stretching cards. Tiers are [minWidth, cols] pairs,
// checked widest-first; falls through to 1 column below the last tier.
export const GRID_COLS_DEFAULT = [
  [1700, 3],
  [1000, 2],
];
export function gridCols(width, tiers = GRID_COLS_DEFAULT) {
  for (const [minWidth, cols] of tiers) {
    if (width > minWidth) return cols;
  }
  return 1;
}

export const SHADOW = {
  e1: { shadowColor: '#000', shadowOpacity: 0.06, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  e2: { shadowColor: '#000', shadowOpacity: 0.08, shadowRadius: 4, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
  e3: { shadowColor: '#000', shadowOpacity: 0.12, shadowRadius: 8, shadowOffset: { width: 0, height: 4 }, elevation: 3 },
  card: { shadowColor: '#000', shadowOpacity: 0.04, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.2, shadowRadius: 4, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '160ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '350ms', transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)' },
};

export const SPRING = 'cubic-bezier(0.34, 1.56, 0.64, 1)';

export function focusRing(C, color = C.accent) {
  return { boxShadow: `0 0 0 3px ${color}33, 0 0 0 1px ${color}88` };
}

export function glassNav(C, open = false) {
  return { backgroundColor: open ? C.navBgOpen : C.navBg };
}

export function glassSection(C) {
  return {
    backgroundColor: C.glassElevated,
    boxShadow: C.glassShadow,
  };
}

export function hairline(C) {
  return C.hairline;
}

export const FONT = {
  display: "-apple-system, BlinkMacSystemFont, 'SF Pro Display', 'Inter', system-ui, sans-serif",
  body: "-apple-system, BlinkMacSystemFont, 'SF Pro Text', 'Inter', system-ui, sans-serif",
  mono: "'JetBrains Mono', ui-monospace, monospace",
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
    animationName: 'relay-fade-up',
    animationDuration: '500ms',
    animationTimingFunction: 'ease-out',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 50 + 50}ms`,
  };
}

export function theatreEnter(index = 0) {
  return staggerIn(index);
}

export function skeletonShimmer(C) {
  const base = { backgroundColor: C.panel2, overflow: 'hidden' };
  if (prefersReducedMotion()) return base;
  return {
    ...base,
    backgroundImage: `linear-gradient(90deg, ${C.panel2} 25%, ${C.line} 50%, ${C.panel2} 75%)`,
    backgroundSize: '200% 100%',
    animationName: 'relay-shimmer',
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

export function auroraText(fallback = '#0071e3') {
  return { color: fallback };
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
    escalated: { fg: C.escalated, bg: C.escalatedSoft },
    notifying: { fg: C.notifying, bg: C.notifyingSoft },
  };
  return map[tone] || map.blue;
}

export function statusToneColors(C, tone) {
  const map = {
    healthy: { text: C.green, chip: C.greenSoft, border: 'rgba(52,199,89,0.28)' },
    attention: { text: C.amber, chip: C.amberSoft, border: 'rgba(255,149,0,0.28)' },
    critical: { text: C.red, chip: C.redSoft, border: 'rgba(255,59,48,0.30)' },
    notifying: { text: C.notifying, chip: C.notifyingSoft, border: 'rgba(90,200,250,0.28)' },
    escalated: { text: C.escalated, chip: C.escalatedSoft, border: 'rgba(175,82,222,0.30)' },
    verified: { text: C.accent, chip: C.blueSoft, border: 'rgba(0,113,227,0.30)' },
    info: { text: C.muted, chip: C.surface1, border: 'rgba(0,0,0,0.08)' },
  };
  return map[tone] || map.info;
}
