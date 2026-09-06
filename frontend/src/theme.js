// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Zyvor Relay console — Kryton-aligned design system (orange accent, cool surfaces).

import relayConsoleCss from './styles/relayConsoleCss';

if (typeof document !== 'undefined' && !document.getElementById('relay-console-styles')) {
  const style = document.createElement('style');
  style.id = 'relay-console-styles';
  style.textContent = relayConsoleCss;
  document.head.appendChild(style);
  document.body?.classList.add('relay-console-body');
  if (!document.querySelector('.relay-ambient')) {
    const ambient = document.createElement('div');
    ambient.className = 'relay-ambient';
    ambient.setAttribute('aria-hidden', 'true');
    document.body.prepend(ambient);
  }
}

export const NAV_H = 56;
export const SUBNAV_H = 0;
export const NAV_TOTAL = NAV_H;
export const SIDEBAR_W = 220;
export const SIDEBAR_W_COLLAPSED = 64;
export const CONTENT_MAX = 1400;
export const GUTTER = 24;

export const ZYVOR_ORANGE = '#cc420a';
export const ZYVOR_ORANGE_HOT = '#ff5a15';
/** @deprecated use ZYVOR_ORANGE — kept for any leftover imports */
export const ACTION_BLUE = ZYVOR_ORANGE;

export const LIGHT = {
  bg: '#f0f2f5',
  bg2: '#f7f8fa',
  panel: '#ffffff',
  panel2: '#f7f8fa',
  panel3: '#eef1f4',
  line: 'rgba(26,35,50,0.12)',
  lineStrong: 'rgba(26,35,50,0.18)',
  hairline: 'rgba(26,35,50,0.08)',
  surface1: '#f7f8fa',
  surface2: 'rgba(204,66,10,0.08)',
  text: '#1a2332',
  muted: '#5a6578',
  muted2: '#8490a3',
  soft: '#5a6578',
  faint: '#8490a3',
  accent: '#cc420a',
  accentFill: '#cc420a',
  accentDeep: '#e04f12',
  accent2: '#e04f12',
  accentTint: 'rgba(204,66,10,0.08)',
  accentGlow: 'rgba(204,66,10,0.2)',
  ctaBlue: '#cc420a',
  navBg: 'rgba(247,248,250,0.88)',
  navBgOpen: '#f7f8fa',
  navBorder: 'rgba(26,35,50,0.12)',
  navHover: 'rgba(26,35,50,0.04)',
  glassBg: '#ffffff',
  glassElevated: '#ffffff',
  glassStrong: '#ffffff',
  glassBorder: 'rgba(26,35,50,0.12)',
  glassShadow: '0 4px 14px rgba(26,35,50,0.06)',
  green: '#1f8f5f',
  greenSoft: 'rgba(31,143,95,0.12)',
  amber: '#c8881a',
  amberSoft: 'rgba(200,136,26,0.12)',
  red: '#c43c3c',
  redSoft: 'rgba(196,60,60,0.12)',
  blue: '#3b6fd9',
  blueSoft: 'rgba(59,111,217,0.12)',
  cyan: '#2a9bb5',
  pink: '#c43c6e',
  teal: '#2a9bb5',
  purple: '#7a5af2',
  dark: '#1a2332',
  darkDeep: '#0d1118',
  heroText: '#1a2332',
  heroMuted: '#5a6578',
  white: '#ffffff',
  black: '#000000',
  lavender: '#7a5af2',
  lavenderSoft: 'rgba(122,90,242,0.12)',
  sage: '#1f8f5f',
  sageSoft: 'rgba(31,143,95,0.12)',
  mistBlue: '#2a9bb5',
  mistBlueSoft: 'rgba(42,155,181,0.12)',
  deepBlue: '#3b6fd9',
  deepBlueSoft: 'rgba(59,111,217,0.12)',
  escalated: '#7a5af2',
  escalatedSoft: 'rgba(122,90,242,0.12)',
  notifying: '#2a9bb5',
  notifyingSoft: 'rgba(42,155,181,0.12)',
};

export const DARK = {
  bg: '#12161e',
  bg2: '#181d27',
  panel: '#1e2532',
  panel2: '#232b3a',
  panel3: '#2c3548',
  line: 'rgba(232,236,242,0.1)',
  lineStrong: 'rgba(232,236,242,0.16)',
  hairline: 'rgba(232,236,242,0.08)',
  surface1: 'rgba(255,255,255,0.04)',
  surface2: 'rgba(249,115,22,0.15)',
  text: '#e8ecf2',
  muted: '#a8b2c3',
  muted2: '#7d8a9e',
  soft: '#a8b2c3',
  faint: '#7d8a9e',
  accent: '#f97316',
  accentFill: '#f97316',
  accentDeep: '#ff7a2e',
  accent2: '#ff7a2e',
  accentTint: 'rgba(249,115,22,0.15)',
  accentGlow: 'rgba(249,115,22,0.22)',
  ctaBlue: '#f97316',
  navBg: 'rgba(24,29,39,0.92)',
  navBgOpen: '#181d27',
  navBorder: 'rgba(232,236,242,0.1)',
  navHover: 'rgba(255,255,255,0.06)',
  glassBg: '#1e2532',
  glassElevated: '#1e2532',
  glassStrong: '#181d27',
  glassBorder: 'rgba(232,236,242,0.1)',
  glassShadow: '0 4px 14px rgba(0,0,0,0.25)',
  green: '#3db87a',
  greenSoft: 'rgba(61,184,122,0.15)',
  amber: '#e0a03a',
  amberSoft: 'rgba(224,160,58,0.15)',
  red: '#e05a5a',
  redSoft: 'rgba(224,90,90,0.15)',
  blue: '#5b8def',
  blueSoft: 'rgba(91,141,239,0.15)',
  cyan: '#4ec4d9',
  pink: '#e05a8a',
  teal: '#4ec4d9',
  purple: '#9b7af5',
  dark: '#12161e',
  darkDeep: '#0a0d12',
  heroText: '#e8ecf2',
  heroMuted: '#a8b2c3',
  white: '#ffffff',
  black: '#000000',
  lavender: '#9b7af5',
  lavenderSoft: 'rgba(155,122,245,0.15)',
  sage: '#3db87a',
  sageSoft: 'rgba(61,184,122,0.15)',
  mistBlue: '#4ec4d9',
  mistBlueSoft: 'rgba(78,196,217,0.15)',
  deepBlue: '#5b8def',
  deepBlueSoft: 'rgba(91,141,239,0.15)',
  escalated: '#9b7af5',
  escalatedSoft: 'rgba(155,122,245,0.15)',
  notifying: '#4ec4d9',
  notifyingSoft: 'rgba(78,196,217,0.15)',
};

export const R = { sm: 8, md: 10, lg: 12, xl: 16, xxl: 20, pill: 980, card: 12 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

export function bleed(padding, innerPadding = padding) {
  return { outer: { marginHorizontal: -padding }, inner: { paddingHorizontal: innerPadding } };
}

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
  e1: { shadowColor: '#1a2332', shadowOpacity: 0.06, shadowRadius: 8, shadowOffset: { width: 0, height: 2 }, elevation: 1 },
  e2: { shadowColor: '#1a2332', shadowOpacity: 0.08, shadowRadius: 14, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
  e3: { shadowColor: '#1a2332', shadowOpacity: 0.12, shadowRadius: 24, shadowOffset: { width: 0, height: 8 }, elevation: 3 },
  card: { shadowColor: '#1a2332', shadowOpacity: 0.06, shadowRadius: 14, shadowOffset: { width: 0, height: 4 }, elevation: 1 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.35, shadowRadius: 14, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow, color', transitionDuration: '150ms', transitionTimingFunction: 'ease' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow, width', transitionDuration: '180ms', transitionTimingFunction: 'ease' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '280ms', transitionTimingFunction: 'ease' },
};

export const SPRING = 'cubic-bezier(0.34, 1.56, 0.64, 1)';

export function focusRing(C, color = C.accent) {
  return { boxShadow: `0 0 0 3px ${color}22` };
}

export function glassNav(C, open = false) {
  return { backgroundColor: open ? C.navBgOpen : C.navBg };
}

export function glassSection(C) {
  return {
    backgroundColor: C.panel,
    boxShadow: C.glassShadow,
  };
}

export function hairline(C) {
  return C.hairline;
}

export const FONT = {
  display: '"Outfit", "Source Sans 3", system-ui, sans-serif',
  body: '"Source Sans 3", "Outfit", system-ui, sans-serif',
  mono: 'ui-monospace, "JetBrains Mono", Consolas, monospace',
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
    animationDuration: '280ms',
    animationTimingFunction: 'ease',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 30}ms`,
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

export function auroraText(fallback = ZYVOR_ORANGE) {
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
    healthy: { text: C.green, chip: C.greenSoft, border: 'rgba(31,143,95,0.28)' },
    attention: { text: C.amber, chip: C.amberSoft, border: 'rgba(200,136,26,0.28)' },
    critical: { text: C.red, chip: C.redSoft, border: 'rgba(196,60,60,0.30)' },
    notifying: { text: C.notifying, chip: C.notifyingSoft, border: 'rgba(42,155,181,0.28)' },
    escalated: { text: C.escalated, chip: C.escalatedSoft, border: 'rgba(122,90,242,0.30)' },
    verified: { text: C.accent, chip: C.accentTint, border: 'rgba(204,66,10,0.30)' },
    info: { text: C.muted, chip: C.surface1, border: C.line },
  };
  return map[tone] || map.info;
}

export function syncDocumentTheme(mode) {
  if (typeof document === 'undefined') return;
  document.documentElement.dataset.theme = mode === 'dark' ? 'dark' : 'light';
}
