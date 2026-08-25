export const C = {
  bg: '#070A0D', panel: '#0D1117', panel2: '#111820', panel3: '#151D26',
  line: '#212A34', text: '#F4F7F8', muted: '#8B98A5', muted2: '#5D6975',
  green: '#72F5A7', greenSoft: '#123424', amber: '#F6C85F', amberSoft: '#342A12',
  red: '#FF6B78', redSoft: '#3A171D', blue: '#69A7FF', blueSoft: '#142743', cyan: '#67E8F9',
  white: '#FFFFFF', black: '#000000'
};
export const R = { sm: 10, md: 16, lg: 22, xl: 28, pill: 999 };

// 4pt spacing scale — use S[n] instead of ad hoc pixel values so gaps/padding
// stay consistent across screens (mirrors the Zyvor brand design system's
// --zy-s1..s10, adapted to this console's denser layout).
export const S = { 1: 4, 2: 8, 3: 12, 4: 16, 5: 20, 6: 28, 7: 36, 8: 48, 9: 64, 10: 88 };

// Elevation — layered shadow depth for cards/panels/overlays. RN's
// shadow* props render on iOS/web; `elevation` covers Android.
export const SHADOW = {
  e1: { shadowColor: '#000', shadowOpacity: 0.28, shadowRadius: 6, shadowOffset: { width: 0, height: 2 }, elevation: 2 },
  e2: { shadowColor: '#000', shadowOpacity: 0.36, shadowRadius: 18, shadowOffset: { width: 0, height: 8 }, elevation: 6 },
  e3: { shadowColor: '#000', shadowOpacity: 0.45, shadowRadius: 36, shadowOffset: { width: 0, height: 18 }, elevation: 14 },
};

// Motion — react-native-web passes these through as real CSS transitions on
// web; unknown style keys are silently ignored on native, so this is a
// no-op there rather than a crash.
export const MOTION = {
  fast: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '120ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
  base: { transitionProperty: 'background-color, border-color, opacity, transform, box-shadow', transitionDuration: '200ms', transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)' },
};
