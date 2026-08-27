// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Zeus / Emergent preview visual system — dark neon command deck.
// Reference: https://relay-control-9.preview.emergentagent.com/

if (typeof document !== 'undefined' && !document.getElementById('zyvor-keyframes')) {
  const fonts = document.createElement('link');
  fonts.id = 'zyvor-fonts';
  fonts.rel = 'stylesheet';
  fonts.href =
    'https://fonts.googleapis.com/css2?family=IBM+Plex+Sans:wght@300;400;500;600&family=JetBrains+Mono:wght@400;500;600;700&family=Outfit:wght@300;400;500;600;700&display=swap';
  document.head.appendChild(fonts);

  const style = document.createElement('style');
  style.id = 'zyvor-keyframes';
  style.textContent = `
    @keyframes zyvor-fade-up { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes zyvor-shimmer { 0% { background-position: -200% 0; } 100% { background-position: 200% 0; } }
    @keyframes relay-orbit-ring { from { stroke-dashoffset: 480; opacity: 0.3; } to { stroke-dashoffset: 0; opacity: 0.92; } }
    @keyframes relay-theatre-enter { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes pulseRing {
      0%, 100% { box-shadow: 0 0 0 0 rgba(0, 229, 255, 0.35); }
      50% { box-shadow: 0 0 0 8px rgba(0, 229, 255, 0); }
    }
    .relay-orbit-ring { animation: relay-orbit-ring 1.1s cubic-bezier(.4,0,.2,1) forwards; }
    .relay-theatre-enter { animation: relay-theatre-enter 0.55s cubic-bezier(0.22, 1, 0.36, 1) both; }
    .pulse-ring { animation: pulseRing 2.4s ease-in-out infinite; }

    .aurora-bg {
      position: fixed; inset: 0; z-index: 0; pointer-events: none;
      background:
        radial-gradient(60% 40% at 15% 10%, rgba(0, 229, 255, 0.12), transparent 60%),
        radial-gradient(50% 40% at 85% 20%, rgba(139, 92, 246, 0.14), transparent 60%),
        radial-gradient(55% 45% at 50% 100%, rgba(0, 240, 255, 0.08), transparent 60%),
        #03040B;
    }
    .grain-overlay {
      position: fixed; inset: 0; pointer-events: none; z-index: 60;
      opacity: 0.04; mix-blend-mode: overlay;
      background-image: url("data:image/svg+xml;utf8,<svg viewBox='0 0 200 200' xmlns='http://www.w3.org/2000/svg'><filter id='n'><feTurbulence type='fractalNoise' baseFrequency='0.85' numOctaves='2' stitchTiles='stitch'/><feColorMatrix values='0 0 0 0 1  0 0 0 0 1  0 0 0 0 1  0 0 0 0.5 0'/></filter><rect width='100%' height='100%' filter='url(%23n)'/></svg>");
    }
    .aurora-btn {
      background: linear-gradient(120deg, #00E5FF, #00F0FF 40%, #8B5CF6 90%) !important;
      color: #04060F !important;
      font-weight: 600;
      letter-spacing: 0.01em;
      box-shadow: 0 10px 30px -10px rgba(0, 229, 255, 0.45), inset 0 1px 0 rgba(255,255,255,0.35);
      transition: transform 220ms cubic-bezier(.2,.9,.3,1), box-shadow 220ms ease;
      border: none !important;
    }
    .aurora-btn:hover {
      transform: translateY(-1px);
      box-shadow: 0 18px 40px -12px rgba(0, 229, 255, 0.6), inset 0 1px 0 rgba(255,255,255,0.35);
    }
    .zeus-glass {
      background: rgba(10, 13, 21, 0.6);
      backdrop-filter: blur(20px) saturate(140%);
      -webkit-backdrop-filter: blur(20px) saturate(140%);
      border: 1px solid rgba(255,255,255,0.06);
      box-shadow: inset 0 1px 0 rgba(255,255,255,0.04), 0 20px 40px -20px rgba(0,0,0,0.6);
    }
    .aurora-ring::before {
      content: "";
      position: absolute;
      inset: -1px;
      border-radius: inherit;
      padding: 1px;
      background: linear-gradient(120deg, #00E5FF, #00F0FF 40%, #8B5CF6 80%);
      -webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0);
      -webkit-mask-composite: xor;
      mask-composite: exclude;
      pointer-events: none;
      opacity: 0.55;
    }
    .aurora-text {
      background: linear-gradient(90deg, #00E5FF, #8B5CF6);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
    }
    .login-fiber {
      background:
        radial-gradient(ellipse 80% 50% at 20% 80%, rgba(139, 92, 246, 0.18), transparent 55%),
        radial-gradient(ellipse 60% 40% at 70% 30%, rgba(0, 229, 255, 0.1), transparent 50%),
        #03040B;
    }
    ::-webkit-scrollbar { width: 10px; height: 10px; }
    ::-webkit-scrollbar-track { background: transparent; }
    ::-webkit-scrollbar-thumb { background: rgba(255,255,255,0.08); border-radius: 999px; }
    ::-webkit-scrollbar-thumb:hover { background: rgba(255,255,255,0.16); }
    ::selection { background: rgba(0, 229, 255, 0.35); color: #ffffff; }
  `;
  document.head.appendChild(style);
}

export const NAV_H = 64;
export const SUBNAV_H = 44;
export const NAV_TOTAL = NAV_H + SUBNAV_H;
export const SIDEBAR_W = 260;
export const SIDEBAR_W_COLLAPSED = 64;
export const CONTENT_MAX = 1280;
export const GUTTER = 32;

export const AURORA = 'linear-gradient(120deg, #00E5FF, #00F0FF 40%, #8B5CF6 90%)';

export const DARK = {
  bg: '#03040B',
  panel: '#0A0D15',
  panel2: '#0E1220',
  panel3: '#141A28',
  line: 'rgba(255,255,255,0.10)',
  hairline: 'rgba(255,255,255,0.06)',
  surface1: 'rgba(255,255,255,0.03)',
  surface2: 'rgba(255,255,255,0.06)',
  text: '#F5F5F7',
  muted: 'rgba(255,255,255,0.55)',
  muted2: 'rgba(255,255,255,0.35)',
  accent: '#00E5FF',
  accentFill: '#00E5FF',
  accentDeep: '#00F0FF',
  accentTint: 'rgba(0,229,255,0.14)',
  ctaBlue: '#00E5FF',
  navBg: 'rgba(3,4,11,0.70)',
  navBgOpen: 'rgba(3,4,11,0.92)',
  navBorder: 'rgba(255,255,255,0.05)',
  navHover: 'rgba(255,255,255,0.06)',
  glassBg: 'rgba(10,13,21,0.72)',
  glassElevated: 'rgba(14,18,30,0.88)',
  glassStrong: 'rgba(10,13,21,0.95)',
  glassBorder: 'rgba(255,255,255,0.08)',
  glassShadow: '0 20px 40px -20px rgba(0,0,0,0.6)',
  green: '#00E676',
  greenSoft: 'rgba(0,230,118,0.12)',
  amber: '#FFB300',
  amberSoft: 'rgba(255,179,0,0.12)',
  red: '#FF3D57',
  redSoft: 'rgba(255,61,87,0.14)',
  blue: '#00E5FF',
  blueSoft: 'rgba(0,229,255,0.12)',
  cyan: '#00F0FF',
  pink: '#FF375F',
  teal: '#40C4FF',
  purple: '#8B5CF6',
  dark: '#0A0D15',
  darkDeep: '#03040B',
  heroText: '#F5F5F7',
  heroMuted: 'rgba(255,255,255,0.55)',
  white: '#FFFFFF',
  black: '#000000',
  lavender: '#8B5CF6',
  lavenderSoft: 'rgba(139,92,246,0.16)',
  sage: '#00E676',
  sageSoft: 'rgba(0,230,118,0.12)',
  mistBlue: '#40C4FF',
  mistBlueSoft: 'rgba(64,196,255,0.14)',
  deepBlue: '#00F0FF',
  deepBlueSoft: 'rgba(0,240,255,0.12)',
  escalated: '#D500F9',
  escalatedSoft: 'rgba(213,0,249,0.12)',
  notifying: '#40C4FF',
  notifyingSoft: 'rgba(64,196,255,0.12)',
};

// Soft light alternate (theme toggle) — still neon-accented.
export const LIGHT = {
  bg: '#F4F6FA',
  panel: '#FFFFFF',
  panel2: '#EEF1F6',
  panel3: '#E4E8F0',
  line: 'rgba(10,13,21,0.12)',
  hairline: 'rgba(10,13,21,0.08)',
  surface1: 'rgba(10,13,21,0.03)',
  surface2: 'rgba(10,13,21,0.06)',
  text: '#0A0D15',
  muted: 'rgba(10,13,21,0.55)',
  muted2: 'rgba(10,13,21,0.40)',
  accent: '#0891B2',
  accentFill: '#0891B2',
  accentDeep: '#0E7490',
  accentTint: 'rgba(8,145,178,0.12)',
  ctaBlue: '#0891B2',
  navBg: 'rgba(255,255,255,0.82)',
  navBgOpen: 'rgba(255,255,255,0.96)',
  navBorder: 'rgba(10,13,21,0.08)',
  navHover: 'rgba(10,13,21,0.05)',
  glassBg: 'rgba(255,255,255,0.88)',
  glassElevated: '#FFFFFF',
  glassStrong: '#FBFBFD',
  glassBorder: 'rgba(10,13,21,0.10)',
  glassShadow: '0 8px 24px -16px rgba(0,0,0,0.12)',
  green: '#059669',
  greenSoft: 'rgba(5,150,105,0.12)',
  amber: '#D97706',
  amberSoft: 'rgba(217,119,6,0.12)',
  red: '#DC2626',
  redSoft: 'rgba(220,38,38,0.12)',
  blue: '#0891B2',
  blueSoft: 'rgba(8,145,178,0.12)',
  cyan: '#06B6D4',
  pink: '#E11D48',
  teal: '#0891B2',
  purple: '#7C3AED',
  dark: '#1E293B',
  darkDeep: '#0A0D15',
  heroText: '#F5F5F7',
  heroMuted: '#A1A1A6',
  white: '#FFFFFF',
  black: '#000000',
  lavender: '#7C3AED',
  lavenderSoft: 'rgba(124,58,237,0.12)',
  sage: '#059669',
  sageSoft: 'rgba(5,150,105,0.12)',
  mistBlue: '#0284C7',
  mistBlueSoft: 'rgba(2,132,199,0.12)',
  deepBlue: '#0369A1',
  deepBlueSoft: 'rgba(3,105,161,0.12)',
  escalated: '#C026D3',
  escalatedSoft: 'rgba(192,38,211,0.12)',
  notifying: '#0284C7',
  notifyingSoft: 'rgba(2,132,199,0.12)',
};

export const R = { sm: 8, md: 12, lg: 16, xl: 20, xxl: 24, pill: 980, card: 16 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

export const SHADOW = {
  e1: { shadowColor: '#000', shadowOpacity: 0.25, shadowRadius: 8, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
  e2: { shadowColor: '#000', shadowOpacity: 0.4, shadowRadius: 20, shadowOffset: { width: 0, height: 8 }, elevation: 6 },
  e3: { shadowColor: '#000', shadowOpacity: 0.55, shadowRadius: 40, shadowOffset: { width: 0, height: 16 }, elevation: 12 },
  card: { shadowColor: '#000', shadowOpacity: 0.35, shadowRadius: 24, shadowOffset: { width: 0, height: 8 }, elevation: 8 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.55, shadowRadius: 32, shadowOffset: { width: 0, height: 12 }, elevation: 14 },
  aurora: { shadowColor: '#00E5FF', shadowOpacity: 0.35, shadowRadius: 24, shadowOffset: { width: 0, height: 8 }, elevation: 10 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '160ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '350ms', transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)' },
};

export function glassNav(C, open = false) {
  return {
    backgroundColor: open ? C.navBgOpen : C.navBg,
    backdropFilter: 'saturate(180%) blur(24px)',
    WebkitBackdropFilter: 'saturate(180%) blur(24px)',
  };
}

export function glassSection(C, dark = true) {
  return {
    backgroundColor: C.glassBg,
    backgroundImage: dark
      ? `linear-gradient(155deg, rgba(255,255,255,0.05) 0%, rgba(255,255,255,0.01) 100%)`
      : `linear-gradient(155deg, rgba(10,13,21,0.04) 0%, rgba(10,13,21,0.01) 100%)`,
    backdropFilter: 'blur(20px) saturate(1.4)',
    WebkitBackdropFilter: 'blur(20px) saturate(1.4)',
    boxShadow: dark
      ? 'inset 0 1px 0 rgba(255,255,255,0.04), 0 20px 40px -20px rgba(0,0,0,0.6)'
      : '0 1px 0 rgba(255,255,255,0.6) inset, 0 8px 24px -16px rgba(0,0,0,0.08)',
  };
}

export function hairline(C, mode = 'dark') {
  return mode === 'dark' ? C.hairline : C.line;
}

export const FONT = {
  display: "'Outfit', system-ui, sans-serif",
  body: "'IBM Plex Sans', system-ui, sans-serif",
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

export function auroraText(fallback = '#00E5FF') {
  return gradientText('#00E5FF', '#8B5CF6', fallback);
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
    healthy: { text: C.green, chip: C.greenSoft, border: 'rgba(0,230,118,0.28)' },
    attention: { text: C.amber, chip: C.amberSoft, border: 'rgba(255,179,0,0.28)' },
    critical: { text: C.red, chip: C.redSoft, border: 'rgba(255,61,87,0.30)' },
    notifying: { text: C.notifying, chip: C.notifyingSoft, border: 'rgba(64,196,255,0.28)' },
    escalated: { text: C.escalated, chip: C.escalatedSoft, border: 'rgba(213,0,249,0.30)' },
    verified: { text: C.accent, chip: C.blueSoft, border: 'rgba(0,229,255,0.30)' },
    info: { text: C.muted, chip: C.surface1, border: 'rgba(156,163,175,0.20)' },
  };
  return map[tone] || map.info;
}
