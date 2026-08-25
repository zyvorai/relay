// Ported 1:1 from https://zyvor.dev's live `--hs-*` design tokens (both
// data-theme="light" and data-theme="dark"), so the operator console shares
// the exact Zyvor brand system. See ../hypersdk-web/CLAUDE.md's "Design
// System" section and design-reference/v3-latest/zyvor.css for provenance.

// Same key shape in both palettes — components read C.<key> without caring
// which mode is active; only the values differ.
export const LIGHT = {
  bg: '#FFFFFF', panel: '#FFFFFF', panel2: '#F5F6F8', panel3: '#ECEEF1',
  line: '#E3E6EA', text: '#14161A', muted: '#5B6472', muted2: '#6E7684',
  accent: '#CC420A', accentFill: '#FF5A15', accentDeep: '#B23705', accentTint: '#FFF1E9',
  ctaBlue: '#0071E3',
  green: '#0F7B4F', greenSoft: '#EAF6EF',
  amber: '#8A5A00', amberSoft: '#FFF6E6',
  red: '#B3261E', redSoft: '#FDECEA',
  blue: '#0071E3', blueSoft: '#EAF2FE', cyan: '#0891B2',
  dark: '#21414F', darkDeep: '#101D2B',
  white: '#FFFFFF', black: '#000000',
};

export const DARK = {
  bg: '#050505', panel: '#0B0F14', panel2: '#0A0A0A', panel3: '#12161C',
  line: 'rgba(255,255,255,.08)', text: '#F1F5F9', muted: '#CBD5E1', muted2: '#9FB3C8',
  accent: '#F0583A', accentFill: '#F97316', accentDeep: '#D94B32', accentTint: 'rgba(240,88,58,.14)',
  ctaBlue: '#0071E3',
  green: '#6EE7B7', greenSoft: 'rgba(34,197,94,.14)',
  amber: '#FBBF24', amberSoft: 'rgba(245,158,11,.14)',
  red: '#FCA5A5', redSoft: 'rgba(239,68,68,.14)',
  blue: '#0071E3', blueSoft: 'rgba(0,113,227,.14)', cyan: '#67E8F9',
  dark: '#21414F', darkDeep: '#101D2B',
  white: '#FFFFFF', black: '#000000',
};

export const R = { sm: 6, md: 12, lg: 20, xl: 24, xxl: 28, pill: 100, card: 10 };

// 4pt spacing scale — matches zyvor.dev's --hs-s1..s10 exactly.
export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 22, 6: 32, 7: 44, 8: 64, 9: 88, 10: 120 };

// Elevation — zyvor.dev's e1/e2/e3 recipe. Same numbers in both modes: on the
// near-black dark surfaces the shadow itself all but disappears (depth there
// comes from bg/panel/panel2 layering instead), matching the live site.
export const SHADOW = {
  e1: { shadowColor: '#14161A', shadowOpacity: 0.06, shadowRadius: 2, shadowOffset: { width: 0, height: 1 }, elevation: 1 },
  e2: { shadowColor: '#14161A', shadowOpacity: 0.08, shadowRadius: 20, shadowOffset: { width: 0, height: 6 }, elevation: 4 },
  e3: { shadowColor: '#14161A', shadowOpacity: 0.14, shadowRadius: 48, shadowOffset: { width: 0, height: 18 }, elevation: 10 },
  card: { shadowColor: '#000', shadowOpacity: 0.3, shadowRadius: 50, shadowOffset: { width: 0, height: 16 }, elevation: 14 },
};

// Motion — timing only, mode-independent. react-native-web passes these
// through as real CSS transitions on web; unknown keys are silently ignored
// on native.
export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '120ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
};

// Self-hosted webfonts (frontend/assets/fonts/, loaded via expo-font in
// App.js) — Archivo for display/headings, Inter for body.
export const FONT = { display: 'Archivo', body: 'Inter' };
