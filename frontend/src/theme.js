// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Zyvor Revati console — Fabric / zyvor.dev visual system (Apple AirPods palette).

import revatiConsoleCss from './styles/revatiConsoleCss';

if (typeof document !== 'undefined' && !document.getElementById('revati-console-styles')) {
  const style = document.createElement('style');
  style.id = 'revati-console-styles';
  style.textContent = revatiConsoleCss;
  document.head.appendChild(style);
  document.body?.classList.add('revati-console-body');
  if (!document.querySelector('.revati-ambient')) {
    const ambient = document.createElement('div');
    ambient.className = 'revati-ambient';
    ambient.setAttribute('aria-hidden', 'true');
    document.body.prepend(ambient);
  }
}

export const NAV_H = 52;
export const SUBNAV_H = 0;
export const NAV_TOTAL = NAV_H;
export const CONTENT_MAX = 1400;
export const GUTTER = 24;

/** Brand orange — zyvor.dev / Fabric (#ff5a15 / --hs-accent-fill). */
export const ZYVOR_ORANGE = '#ff5a15';
export const ZYVOR_ORANGE_HOT = '#ff7340';
export const ACTION_BLUE = '#0066cc';

/** Light mode — Fabric --zf-* light. Default. */
export const LIGHT = {
  bg: '#f5f5f7',
  bg2: '#e8e8ed',
  panel: '#ffffff',
  panel2: '#f0f0f2',
  panel3: '#e5e5ea',
  line: 'rgba(0,0,0,0.12)',
  lineStrong: 'rgba(0,0,0,0.18)',
  hairline: '#d2d2d7',
  surface1: 'rgba(0,0,0,0.04)',
  surface2: 'rgba(0,102,204,0.08)',
  text: '#1d1d1f',
  muted: '#636366', // 5.5:1 on bg, AA for small text
  muted2: '#707074', // >=4.5:1 on white and bg (was #86868b, 3.3:1)
  soft: '#6e6e73',
  faint: '#707074',
  accent: '#0066cc',
  accentFill: '#0066cc',
  accentDeep: '#0077ed',
  accent2: '#0077ed',
  accentTint: 'rgba(0,102,204,0.12)',
  accentGlow: 'rgba(0,102,204,0.2)',
  ctaBlue: '#0066cc',
  navBg: 'rgba(251,251,253,0.72)',
  navBgOpen: '#f5f5f7',
  navBorder: 'rgba(0,0,0,0.08)',
  navHover: 'rgba(0,0,0,0.04)',
  glassBg: '#ffffff',
  glassElevated: '#ffffff',
  glassStrong: '#ffffff',
  glassBorder: 'rgba(0,0,0,0.1)',
  glassShadow: '0 4px 14px rgba(0,0,0,0.06)',
  green: '#34c759',
  greenSoft: 'rgba(52,199,89,0.14)',
  amber: '#ff9f0a',
  amberSoft: 'rgba(255,159,10,0.14)',
  red: '#ff3b30',
  redSoft: 'rgba(255,59,48,0.12)',
  blue: '#0066cc',
  blueSoft: 'rgba(0,102,204,0.12)',
  cyan: '#0071a4',
  pink: '#d30f45',
  teal: '#0071a4',
  purple: '#8944ab',
  dark: '#1d1d1f',
  darkDeep: '#000000',
  heroText: '#1d1d1f',
  heroMuted: '#6e6e73',
  white: '#ffffff',
  black: '#000000',
  lavender: '#8944ab',
  lavenderSoft: 'rgba(191,90,242,0.12)',
  sage: '#34c759',
  sageSoft: 'rgba(52,199,89,0.14)',
  mistBlue: '#0071a4',
  mistBlueSoft: 'rgba(100,210,255,0.12)',
  deepBlue: '#0066cc',
  deepBlueSoft: 'rgba(0,102,204,0.12)',
  escalated: '#8944ab',
  escalatedSoft: 'rgba(191,90,242,0.12)',
  notifying: '#0071a4',
  notifyingSoft: 'rgba(100,210,255,0.12)',
  brand: '#ff5a15',
};

/** Dark mode — Fabric --zf-* dark. */
export const DARK = {
  bg: '#000000',
  bg2: '#1c1c1e',
  panel: '#1c1c1e',
  panel2: '#2c2c2e',
  panel3: '#3a3a3c',
  line: 'rgba(255,255,255,0.12)',
  lineStrong: 'rgba(255,255,255,0.18)',
  hairline: '#38383a',
  surface1: 'rgba(255,255,255,0.06)',
  surface2: 'rgba(41,151,255,0.15)',
  text: '#f5f5f7',
  muted: '#98989d',
  muted2: '#8e8e93', // 5.2:1 on panel (was #6e6e73, 3.4:1)
  soft: '#98989d',
  faint: '#8e8e93',
  accent: '#2997ff',
  accentFill: '#2997ff',
  accentDeep: '#6cb6ff',
  accent2: '#6cb6ff',
  accentTint: 'rgba(41,151,255,0.15)',
  accentGlow: 'rgba(41,151,255,0.28)',
  ctaBlue: '#2997ff',
  navBg: 'rgba(0,0,0,0.72)',
  navBgOpen: '#000000',
  navBorder: 'rgba(255,255,255,0.1)',
  navHover: 'rgba(255,255,255,0.06)',
  glassBg: '#1c1c1e',
  glassElevated: '#2c2c2e',
  glassStrong: '#000000',
  glassBorder: 'rgba(255,255,255,0.1)',
  glassShadow: '0 8px 28px rgba(0,0,0,0.55)',
  green: '#32d74b',
  greenSoft: 'rgba(50,215,75,0.15)',
  amber: '#ff9f0a',
  amberSoft: 'rgba(255,159,10,0.14)',
  red: '#ff453a',
  redSoft: 'rgba(255,69,58,0.16)',
  blue: '#2997ff',
  blueSoft: 'rgba(41,151,255,0.16)',
  cyan: '#64d2ff',
  pink: '#ff375f',
  teal: '#64d2ff',
  purple: '#bf5af2',
  dark: '#000000',
  darkDeep: '#000000',
  heroText: '#f5f5f7',
  heroMuted: '#98989d',
  white: '#ffffff',
  black: '#000000',
  lavender: '#bf5af2',
  lavenderSoft: 'rgba(191,90,242,0.16)',
  sage: '#32d74b',
  sageSoft: 'rgba(50,215,75,0.15)',
  mistBlue: '#64d2ff',
  mistBlueSoft: 'rgba(100,210,255,0.16)',
  deepBlue: '#2997ff',
  deepBlueSoft: 'rgba(41,151,255,0.16)',
  escalated: '#bf5af2',
  escalatedSoft: 'rgba(191,90,242,0.16)',
  notifying: '#64d2ff',
  notifyingSoft: 'rgba(100,210,255,0.16)',
  brand: '#ff5a15',
};

export const R = { sm: 6, md: 8, lg: 10, xl: 12, xxl: 16, pill: 980, card: 10 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

export const ICON_SIZE = { xs: 14, sm: 16, md: 20, lg: 24 };

export function bleed(padding, innerPadding = padding) {
  return { outer: { marginHorizontal: -padding }, inner: { paddingHorizontal: innerPadding } };
}

export const GRID_COLS_DEFAULT = [
  [1700, 3],
  [1000, 2],
];
/** The centred column every page sits in. */
export const CALM_COLUMN = { width: '100%', maxWidth: 1040, alignSelf: 'center' };

/** At most two across: the column is narrow and cards need room. */
export function gridCols(width, tiers = GRID_COLS_DEFAULT) {
  for (const [minWidth, cols] of tiers) {
    if (width > minWidth) return Math.min(cols, 2);
  }
  return 1;
}

export const SHADOW = {
  e1: { shadowColor: '#000', shadowOpacity: 0.4, shadowRadius: 8, shadowOffset: { width: 0, height: 2 }, elevation: 1 },
  e2: { shadowColor: '#000', shadowOpacity: 0.5, shadowRadius: 14, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
  e3: { shadowColor: '#000', shadowOpacity: 0.6, shadowRadius: 24, shadowOffset: { width: 0, height: 8 }, elevation: 3 },
  card: { shadowColor: '#000', shadowOpacity: 0.45, shadowRadius: 14, shadowOffset: { width: 0, height: 4 }, elevation: 1 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.55, shadowRadius: 16, shadowOffset: { width: 0, height: 4 }, elevation: 2 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow, color', transitionDuration: '120ms', transitionTimingFunction: 'ease' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow, width', transitionDuration: '160ms', transitionTimingFunction: 'ease' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '240ms', transitionTimingFunction: 'ease' },
};

export const SPRING = 'cubic-bezier(0.34, 1.56, 0.64, 1)';

export function focusRing(C, color = C.accent) {
  return { boxShadow: `0 0 0 2px ${C.bg}, 0 0 0 4px ${color}88` };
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
  display: '-apple-system, BlinkMacSystemFont, "SF Pro Display", "Helvetica Neue", sans-serif',
  body: '-apple-system, BlinkMacSystemFont, "SF Pro Text", "Helvetica Neue", sans-serif',
  mono: '"SF Mono", "JetBrains Mono", Menlo, Monaco, ui-monospace, monospace',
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
    animationName: 'revati-fade-up',
    animationDuration: '220ms',
    animationTimingFunction: 'ease',
    animationFillMode: 'backwards',
    animationDelay: `${Math.min(index, 12) * 24}ms`,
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
    animationName: 'revati-shimmer',
    animationDuration: '1.4s',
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
    healthy: { text: C.green, chip: C.greenSoft, border: 'rgba(48,209,88,0.35)' },
    attention: { text: C.amber, chip: C.amberSoft, border: 'rgba(255,214,10,0.35)' },
    critical: { text: C.red, chip: C.redSoft, border: 'rgba(255,69,58,0.35)' },
    notifying: { text: C.notifying, chip: C.notifyingSoft, border: 'rgba(100,210,255,0.35)' },
    escalated: { text: C.escalated, chip: C.escalatedSoft, border: 'rgba(191,90,242,0.35)' },
    verified: { text: C.accent, chip: C.accentTint, border: 'rgba(10,132,255,0.4)' },
    info: { text: C.muted, chip: C.surface1, border: C.line },
  };
  return map[tone] || map.info;
}

export function syncDocumentTheme(mode) {
  if (typeof document === 'undefined') return;
  document.documentElement.dataset.theme = mode === 'dark' ? 'dark' : 'light';
  document.documentElement.style.colorScheme = mode === 'dark' ? 'dark' : 'light';
}
