// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Edge-reliability visual system — flat dark console, lime-green accent.
// Reference: https://edge-reliability.preview.emergentagent.com/

if (typeof document !== 'undefined' && !document.getElementById('zyvor-keyframes')) {
  const fonts = document.createElement('link');
  fonts.id = 'zyvor-fonts';
  fonts.rel = 'stylesheet';
  fonts.href =
    'https://fonts.googleapis.com/css2?family=Inter:wght@300;400;500;600&family=JetBrains+Mono:wght@400;500;600;700&family=Bricolage+Grotesque:wght@500;600;700;800&display=swap';
  document.head.appendChild(fonts);

  const style = document.createElement('style');
  style.id = 'zyvor-keyframes';
  style.textContent = `
    @keyframes zyvor-fade-up { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes zyvor-shimmer { 0% { background-position: -200% 0; } 100% { background-position: 200% 0; } }
    @keyframes relay-orbit-ring { from { stroke-dashoffset: 480; opacity: 0.3; } to { stroke-dashoffset: 0; opacity: 0.92; } }
    @keyframes relay-theatre-enter { from { opacity: 0; transform: translateY(12px); } to { opacity: 1; transform: translateY(0); } }
    @keyframes pulseRing {
      0%, 100% { box-shadow: 0 0 0 0 rgba(190, 242, 100, 0.35); }
      50% { box-shadow: 0 0 0 8px rgba(190, 242, 100, 0); }
    }
    .relay-orbit-ring { animation: relay-orbit-ring 1.1s cubic-bezier(.4,0,.2,1) forwards; }
    .relay-theatre-enter { animation: relay-theatre-enter 0.55s cubic-bezier(0.22, 1, 0.36, 1) both; }
    .pulse-ring { animation: pulseRing 2.4s ease-in-out infinite; }

    .aurora-btn {
      background: linear-gradient(120deg, #D9F99D 0%, #BEF264 45%, #A3E635 100%) !important;
      color: #04060F !important;
      font-weight: 600;
      letter-spacing: 0.01em;
      box-shadow: 0 1px 2px rgba(0,0,0,0.25);
      transition: transform 220ms cubic-bezier(.2,.9,.3,1), box-shadow 220ms ease;
      border: none !important;
    }
    .aurora-btn:hover {
      transform: translateY(-1px);
      box-shadow: 0 4px 10px rgba(0,0,0,0.3);
    }
    .aurora-ring::before {
      content: "";
      position: absolute;
      inset: -1px;
      border-radius: inherit;
      padding: 1px;
      background: linear-gradient(120deg, #BEF264, #2DD4BF 60%, #A78BFA 100%);
      -webkit-mask: linear-gradient(#000 0 0) content-box, linear-gradient(#000 0 0);
      -webkit-mask-composite: xor;
      mask-composite: exclude;
      pointer-events: none;
      opacity: 0.55;
    }
    .aurora-text {
      background: linear-gradient(100deg, #BEF264 0%, #2DD4BF 55%, #A78BFA 100%);
      -webkit-background-clip: text;
      background-clip: text;
      color: transparent;
    }
    .login-fiber {
      background: #0A0A0D;
    }
    ::-webkit-scrollbar { width: 10px; height: 10px; }
    ::-webkit-scrollbar-track { background: transparent; }
    ::-webkit-scrollbar-thumb { background: rgba(255,255,255,0.08); border-radius: 999px; }
    ::-webkit-scrollbar-thumb:hover { background: rgba(255,255,255,0.16); }
    ::selection { background: rgba(190, 242, 100, 0.35); color: #ffffff; }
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

export const AURORA = 'linear-gradient(120deg, #D9F99D 0%, #BEF264 45%, #A3E635 100%)';

export const DARK = {
  bg: '#0A0A0D',
  panel: '#16161B',
  panel2: '#1C1C22',
  panel3: '#232329',
  line: '#292930',
  hairline: 'rgba(255,255,255,0.05)',
  surface1: 'rgba(255,255,255,0.03)',
  surface2: 'rgba(255,255,255,0.06)',
  text: '#F5F5F2',
  muted: '#8F8F99',
  muted2: 'rgba(255,255,255,0.35)',
  accent: '#BEF264',
  accentFill: '#BEF264',
  accentDeep: '#A3E635',
  accentTint: 'rgba(190,242,100,0.14)',
  ctaBlue: '#BEF264',
  navBg: '#0A0A0D',
  navBgOpen: '#0C0C10',
  navBorder: 'rgba(255,255,255,0.05)',
  navHover: 'rgba(255,255,255,0.06)',
  glassBg: '#16161B',
  glassElevated: '#1C1C22',
  glassStrong: '#0A0A0D',
  glassBorder: '#292930',
  glassShadow: 'none',
  green: '#34D399',
  greenSoft: 'rgba(52,211,153,0.12)',
  amber: '#FACC15',
  amberSoft: 'rgba(250,204,21,0.12)',
  red: '#F43F5E',
  redSoft: 'rgba(244,63,94,0.14)',
  blue: '#2DD4BF',
  blueSoft: 'rgba(45,212,191,0.12)',
  cyan: '#2DD4BF',
  pink: '#F43F5E',
  teal: '#2DD4BF',
  purple: '#A78BFA',
  dark: '#16161B',
  darkDeep: '#0A0A0D',
  heroText: '#F5F5F2',
  heroMuted: '#8F8F99',
  white: '#FFFFFF',
  black: '#000000',
  lavender: '#A78BFA',
  lavenderSoft: 'rgba(167,139,250,0.16)',
  sage: '#34D399',
  sageSoft: 'rgba(52,211,153,0.12)',
  mistBlue: '#2DD4BF',
  mistBlueSoft: 'rgba(45,212,191,0.14)',
  deepBlue: '#2DD4BF',
  deepBlueSoft: 'rgba(45,212,191,0.12)',
  escalated: '#A78BFA',
  escalatedSoft: 'rgba(167,139,250,0.12)',
  notifying: '#2DD4BF',
  notifyingSoft: 'rgba(45,212,191,0.12)',
};

// Soft light alternate (theme toggle) — still neon-accented.
export const LIGHT = {
  bg: '#F4F6FA',
  panel: '#FFFFFF',
  panel2: '#EEF1F6',
  panel3: '#E4E8F0',
  line: 'rgba(10,13,21,0.14)',
  hairline: 'rgba(10,13,21,0.08)',
  surface1: 'rgba(10,13,21,0.03)',
  surface2: 'rgba(10,13,21,0.06)',
  text: '#0A0D15',
  muted: '#5B5B66',
  muted2: 'rgba(10,13,21,0.40)',
  accent: '#65A30D',
  accentFill: '#65A30D',
  accentDeep: '#4D7C0F',
  accentTint: 'rgba(101,163,13,0.12)',
  ctaBlue: '#65A30D',
  navBg: 'rgba(255,255,255,0.82)',
  navBgOpen: 'rgba(255,255,255,0.96)',
  navBorder: 'rgba(10,13,21,0.08)',
  navHover: 'rgba(10,13,21,0.05)',
  glassBg: '#FFFFFF',
  glassElevated: '#FFFFFF',
  glassStrong: '#FBFBFD',
  glassBorder: 'rgba(10,13,21,0.10)',
  glassShadow: '0 1px 2px rgba(0,0,0,0.06)',
  green: '#059669',
  greenSoft: 'rgba(5,150,105,0.12)',
  amber: '#CA8A04',
  amberSoft: 'rgba(202,138,4,0.12)',
  red: '#E11D48',
  redSoft: 'rgba(225,29,72,0.12)',
  blue: '#0D9488',
  blueSoft: 'rgba(13,148,136,0.12)',
  cyan: '#0D9488',
  pink: '#E11D48',
  teal: '#0D9488',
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
  mistBlue: '#0D9488',
  mistBlueSoft: 'rgba(13,148,136,0.12)',
  deepBlue: '#0D9488',
  deepBlueSoft: 'rgba(13,148,136,0.12)',
  escalated: '#7C3AED',
  escalatedSoft: 'rgba(124,58,237,0.12)',
  notifying: '#0D9488',
  notifyingSoft: 'rgba(13,148,136,0.12)',
};

export const R = { sm: 8, md: 12, lg: 16, xl: 20, xxl: 24, pill: 980, card: 16 };

export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

export const SHADOW = {
  e1: { shadowColor: '#000', shadowOpacity: 0.12, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  e2: { shadowColor: '#000', shadowOpacity: 0.15, shadowRadius: 4, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
  e3: { shadowColor: '#000', shadowOpacity: 0.18, shadowRadius: 6, shadowOffset: { width: 0, height: 3 }, elevation: 3 },
  card: { shadowColor: '#000', shadowOpacity: 0.10, shadowRadius: 3, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  cardDark: { shadowColor: '#000', shadowOpacity: 0.14, shadowRadius: 4, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
  aurora: { shadowColor: '#BEF264', shadowOpacity: 0.20, shadowRadius: 6, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
};

export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '160ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  theatre: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '350ms', transitionTimingFunction: 'cubic-bezier(0.22, 1, 0.36, 1)' },
};

// Springier easing for interactive lift/press feedback (button hover/press,
// card lift) — distinct from MOTION's Material-ish curves above.
export const SPRING = 'cubic-bezier(0.34, 1.56, 0.64, 1)';

// Soft focus glow for inputs — a wash + a crisp inner ring, layered on top of
// (not replacing) the existing border-color tint. `MOTION.fast`/`base`
// already list box-shadow in transitionProperty, so this animates for free.
export function focusRing(C, color = C.accent) {
  return { boxShadow: `0 0 0 3px ${color}33, 0 0 0 1px ${color}88` };
}

export function glassNav(C, open = false) {
  return {
    backgroundColor: open ? C.navBgOpen : C.navBg,
  };
}

export function glassSection(C, dark = true) {
  return {
    backgroundColor: C.glassElevated,
    backgroundImage: dark
      ? `linear-gradient(155deg, rgba(255,255,255,0.03) 0%, rgba(255,255,255,0.01) 100%)`
      : `linear-gradient(155deg, rgba(10,13,21,0.02) 0%, rgba(10,13,21,0.005) 100%)`,
    boxShadow: 'none',
  };
}

export function hairline(C, mode = 'dark') {
  return mode === 'dark' ? C.hairline : C.line;
}

export const FONT = {
  display: "'Bricolage Grotesque', system-ui, sans-serif",
  body: "'Inter', system-ui, sans-serif",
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

export function auroraText(fallback = '#BEF264') {
  if (typeof document === 'undefined') return { color: fallback };
  return {
    backgroundImage: 'linear-gradient(100deg, #BEF264 0%, #2DD4BF 55%, #A78BFA 100%)',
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
    escalated: { fg: C.escalated, bg: C.escalatedSoft },
    notifying: { fg: C.notifying, bg: C.notifyingSoft },
  };
  return map[tone] || map.blue;
}

export function statusToneColors(C, tone) {
  const map = {
    healthy: { text: C.green, chip: C.greenSoft, border: 'rgba(52,211,153,0.28)' },
    attention: { text: C.amber, chip: C.amberSoft, border: 'rgba(250,204,21,0.28)' },
    critical: { text: C.red, chip: C.redSoft, border: 'rgba(244,63,94,0.30)' },
    notifying: { text: C.notifying, chip: C.notifyingSoft, border: 'rgba(45,212,191,0.28)' },
    escalated: { text: C.escalated, chip: C.escalatedSoft, border: 'rgba(167,139,250,0.30)' },
    verified: { text: C.accent, chip: C.blueSoft, border: 'rgba(190,242,100,0.30)' },
    info: { text: C.muted, chip: C.surface1, border: 'rgba(156,163,175,0.20)' },
  };
  return map[tone] || map.info;
}
