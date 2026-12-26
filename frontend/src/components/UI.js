// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useEffect, useRef, useState } from 'react';
import { Pressable, Switch, Text, TextInput, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, SHADOW, focusRing, glassSection, hairline, skeletonShimmer } from '../theme';
import { IconTile } from './GlassKit';
import { useApp } from '../state/AppContext';
import { humanState, stateTone } from '../utils/reliability.mjs';
import { useFocusTrap } from '../hooks/useFocusTrap';

function tones(C) {
  return {
    green: { fg: C.green, bg: C.greenSoft },
    amber: { fg: C.amber, bg: C.amberSoft },
    red: { fg: C.red, bg: C.redSoft },
    blue: { fg: C.blue, bg: C.blueSoft },
    lavender: { fg: C.lavender, bg: C.lavenderSoft },
    sage: { fg: C.sage, bg: C.sageSoft },
    mistBlue: { fg: C.mistBlue, bg: C.mistBlueSoft },
    deepBlue: { fg: C.deepBlue, bg: C.deepBlueSoft },
    muted: { fg: C.muted, bg: C.panel3 },
  };
}

// Stable tag → tone mapping so each scenario category reads as a distinct
// color at a glance (like iPhone finish swatches), without relying on
// insertion order. Unknown/custom admin tags hash into the same small set.
const TAG_TONES = ['blue', 'lavender', 'sage', 'mistBlue'];
export function tagTone(tag) {
  const key = String(tag || '').toUpperCase();
  const known = {
    'PHYSICAL OUTCOME': 'blue',
    'ALTERNATE WORKFLOW': 'lavender',
    'HAPPY PATH': 'sage',
    ADVISORY: 'mistBlue',
    'PROVIDER FAILURE': 'lavender',
    CUSTOM: 'sage',
  };
  if (known[key]) return known[key];
  let hash = 0;
  for (let i = 0; i < key.length; i++) hash = (hash * 31 + key.charCodeAt(i)) >>> 0;
  return TAG_TONES[hash % TAG_TONES.length];
}

export function tagColor(C, tag) {
  return tones(C)[tagTone(tag)];
}

export function Badge({ state, label }) {
  const { C } = useApp();
  const t = tones(C)[stateTone(state)] || tones(C).muted;
  return (
    <View
      style={{
        alignSelf: 'flex-start',
        paddingHorizontal: S[3] - 1,
        paddingVertical: S[1] + 1,
        borderRadius: R.pill,
        backgroundColor: t.bg,
        borderWidth: 1,
        borderColor: t.fg + '59',
        ...MOTION.fast,
      }}
    >
      <Text style={{ color: t.fg, fontSize: 11, fontWeight: '700', letterSpacing: 0.2 }}>
        {label || humanState(state)}
      </Text>
    </View>
  );
}

// `label` makes this a meaningful status indicator to screen readers (e.g.
// Shell's live/health dots, where it's the only visual signal). Omit it for
// purely decorative uses (e.g. inside Metric, where adjacent text already
// says the same thing) — those are hidden from the accessibility tree
// instead of announced as an unlabeled shape.
export function Dot({ tone = 'green', size = 8, pulse = false, label }) {
  const { C } = useApp();
  const t = tones(C)[tone] || tones(C).green;
  const [beatOn, setBeatOn] = useState(false);

  useEffect(() => {
    if (!pulse) return;
    const id = setInterval(() => setBeatOn((v) => !v), 900);
    return () => clearInterval(id);
  }, [pulse]);

  const dotStyle = {
    width: size,
    height: size,
    borderRadius: size,
    backgroundColor: t.fg,
    shadowColor: t.fg,
    shadowOpacity: 0.7,
    shadowRadius: 6,
  };
  const a11yProps = label
    ? { accessibilityLabel: label, accessibilityRole: 'text' }
    : { accessibilityElementsHidden: true, importantForAccessibility: 'no-hide-descendants' };

  if (!pulse) return <View style={dotStyle} {...a11yProps} />;
  return (
    <View
      {...a11yProps}
      style={{
        ...dotStyle,
        opacity: beatOn ? 0.45 : 1,
        transform: [{ scale: beatOn ? 1.2 : 1 }],
        transitionProperty: 'opacity, transform',
        transitionDuration: '900ms',
        transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)',
      }}
    />
  );
}

export function Card({ children, style, onPress, elevated = false, accessibilityLabel }) {
  const { C, mode } = useApp();
  const [hover, setHover] = useState(false);
  const interactive = !!onPress;
  const body = (
    <View
      // A pressable card carries the label on its Pressable; a plain one must carry it itself,
      // or the label (used by tests and assistive technology to find a panel) is silently dropped.
      accessibilityLabel={interactive ? undefined : accessibilityLabel}
      style={[
        {
          borderWidth: 1,
          borderColor: interactive && hover ? C.accent + '55' : hairline(C),
          borderRadius: R.lg,
          padding: S[5] - 2,
          ...(elevated ? glassSection(C) : { backgroundColor: C.glassBg }),
          ...(interactive && hover ? SHADOW.e2 : elevated ? (mode === 'dark' ? SHADOW.cardDark : SHADOW.card) : SHADOW.e1),
          transform: interactive && hover ? [{ translateY: -1 }] : [{ translateY: 0 }],
          ...MOTION.theatre,
        },
        style,
      ]}
    >
      {children}
    </View>
  );
  if (!interactive) return body;
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      style={({ pressed }) => ({ opacity: pressed ? 0.82 : 1, ...MOTION.fast })}
    >
      {body}
    </Pressable>
  );
}

export function SectionTitle({ eyebrow, title, right }) {
  const { C } = useApp();
  return (
    <View
      style={{
        flexDirection: 'row',
        alignItems: 'flex-end',
        justifyContent: 'space-between',
        gap: S[3],
        marginBottom: S[4] - 2,
      }}
    >
      <View style={{ flex: 1 }}>
        {eyebrow ? (
          <Text style={{ color: C.accent, fontSize: 10, fontWeight: '900', letterSpacing: 1.5, marginBottom: S[1] + 1, fontFamily: FONT.body }}>
            {eyebrow.toUpperCase()}
          </Text>
        ) : null}
        <Text style={{ color: C.text, fontSize: 20, fontWeight: '800', letterSpacing: -0.4, fontFamily: FONT.display }}>{title}</Text>
      </View>
      {right}
    </View>
  );
}

export function Button({ title, onPress, kind = 'primary', tone, disabled = false, compact = false, icon }) {
  const { C } = useApp();
  const [hover, setHover] = useState(false);
  let cfg;
  if (kind === 'danger') {
    cfg = { bg: C.redSoft, fg: C.red, border: C.red + '55', hoverBorder: C.red, hoverBg: C.redSoft };
  } else if (kind === 'ghost') {
    cfg = {
      bg: hover ? C.navHover : 'transparent',
      fg: C.muted,
      border: 'transparent',
      hoverBorder: 'transparent',
      hoverBg: C.navHover,
      radius: R.sm,
    };
  } else if (kind === 'secondary' && tone && tones(C)[tone]) {
    const t = tones(C)[tone];
    cfg = {
      bg: t.bg,
      fg: t.fg,
      border: t.fg + '55',
      hoverBorder: t.fg,
      hoverBg: t.bg,
      radius: R.lg,
    };
  } else if (kind === 'secondary') {
    cfg = {
      bg: hover ? C.navHover : C.surface1,
      fg: C.text,
      border: C.line,
      hoverBorder: C.line,
      hoverBg: C.navHover,
      radius: R.lg,
    };
  } else {
    cfg = {
      bg: C.accent,
      fg: '#ffffff',
      border: 'transparent',
      hoverBorder: 'transparent',
      hoverBg: C.accentDeep,
      radius: R.md,
    };
  }
  const radius = cfg.radius ?? R.md;
  return (
    <Pressable
      disabled={disabled}
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityRole="button"
      accessibilityLabel={title}
      accessibilityState={{ disabled }}
      style={({ pressed }) => ({
        backgroundColor: hover && !disabled && cfg.hoverBg ? cfg.hoverBg : cfg.bg,
        borderColor: hover && !disabled ? cfg.hoverBorder : cfg.border,
        borderWidth: kind === 'ghost' ? 0 : 1,
        borderRadius: radius,
        paddingHorizontal: compact ? S[3] : S[4],
        paddingVertical: compact ? S[2] : 9,
        minHeight: compact ? undefined : 36,
        opacity: disabled ? 0.45 : pressed ? 0.88 : 1,
        transform: [{ translateY: hover && !disabled && kind !== 'ghost' ? -1 : 0 }],
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'center',
        gap: S[1] + 3,
        ...(kind === 'primary' && !disabled ? { boxShadow: `0 6px 18px ${C.accentGlow}` } : {}),
        ...MOTION.fast,
      })}
    >
      {icon ? <Feather name={icon} size={compact ? 13 : 14} color={cfg.fg} /> : null}
      <Text style={{ color: cfg.fg, fontSize: compact ? 12 : 14, fontWeight: '600', letterSpacing: -0.1, fontFamily: FONT.body }}>{title}</Text>
    </Pressable>
  );
}

export function Metric({ label, value, sub, tone = 'green', style }) {
  const { C } = useApp();
  const t = tones(C)[tone] || tones(C).green;
  return (
    <Card style={[{ flex: 1, minWidth: 150 }, style]}>
      <Text style={{ color: C.muted, fontSize: 11, fontWeight: '700', textTransform: 'uppercase', letterSpacing: 0.8 }}>
        {label}
      </Text>
      <Text style={{ color: C.text, fontSize: 29, fontWeight: '800', letterSpacing: -1.2, marginTop: S[2], fontFamily: FONT.display }}>
        {value}
      </Text>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[1] + 3, marginTop: S[1] + 2 }}>
        <Dot tone={tone} size={6} />
        <Text style={{ color: t.fg, fontSize: 11, fontWeight: '700' }}>{sub}</Text>
      </View>
    </Card>
  );
}

export function Empty({ title, body, icon }) {
  const { C } = useApp();
  return (
    <Card style={{ alignItems: 'center', paddingVertical: S[6] + 4, borderStyle: 'dashed' }}>
      {icon ? (
        <IconTile icon={icon} size={56} iconSize={24} fg={C.muted} bg={C.surface1} style={{ marginBottom: S[3] }} />
      ) : null}
      <Text style={{ color: C.text, fontSize: 21, fontWeight: '600', letterSpacing: -0.34, fontFamily: FONT.display }}>{title}</Text>
      <Text style={{ color: C.muted, fontSize: 13, textAlign: 'center', maxWidth: 420, marginTop: S[1] + 3, lineHeight: 19 }}>
        {body}
      </Text>
    </Card>
  );
}

export function Field({ label, value, onChangeText, placeholder, multiline = false, secure = false, onBlur, mono = false, colors }) {
  const { C: appC } = useApp();
  const C = colors || appC;
  const [focused, setFocused] = useState(false);
  return (
    <View style={{ marginTop: S[3] }}>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginBottom: S[1] + 2 }}>
        {label}
      </Text>
      <TextInput
        value={value}
        onChangeText={onChangeText}
        onFocus={() => setFocused(true)}
        onBlur={() => {
          setFocused(false);
          onBlur?.();
        }}
        accessibilityLabel={label}
        placeholder={placeholder}
        autoCapitalize="none"
        secureTextEntry={secure}
        placeholderTextColor={C.muted2}
        multiline={multiline}
        style={{
          minHeight: multiline ? 72 : 44,
          borderRadius: R.md,
          borderWidth: 1,
          borderColor: focused ? C.accent : C.line,
          backgroundColor: C.panel2,
          color: C.text,
          paddingHorizontal: S[3],
          paddingTop: multiline ? S[2] + 2 : 0,
          fontSize: 13,
          fontFamily: mono ? FONT.mono : FONT.body,
          textAlignVertical: multiline ? 'top' : 'center',
          ...MOTION.fast,
          ...(focused ? focusRing(C) : {}),
        }}
      />
    </View>
  );
}

export function Skeleton({ width = '100%', height = 14, radius = R.sm - 2, style }) {
  const { C } = useApp();
  return <View style={[{ width, height, borderRadius: radius }, skeletonShimmer(C), style]} />;
}

export function SkeletonText({ lines = 1, width = '100%' }) {
  return (
    <View style={{ gap: S[2] }}>
      {Array.from({ length: lines }).map((_, i) => (
        <Skeleton key={i} height={12} width={lines > 1 && i === lines - 1 ? '60%' : width} />
      ))}
    </View>
  );
}

// Matches Card's shape/radius/padding exactly so it's a drop-in placeholder
// while a screen's first data fetch is in flight.
export function SkeletonCard({ style }) {
  const { C } = useApp();
  return (
    <View style={[{ backgroundColor: C.panel, borderWidth: 1, borderColor: C.line, borderRadius: R.lg, padding: S[5] - 2, ...SHADOW.e1 }, style]}>
      <Skeleton width={90} height={10} radius={4} />
      <View style={{ height: S[3] }} />
      <Skeleton width="65%" height={22} radius={4} />
      <View style={{ height: S[3] }} />
      <Skeleton width="40%" height={10} radius={4} />
    </View>
  );
}

// Transient confirmation feedback (approve, trigger scenario, replay/resolve
// a DLQ job) — distinct from the persistent, dismiss-required error banner
// in Shell.js. `toasts` is an array of `{ message, tone, id }`; each entry
// stacks above the previous ones and dismisses itself independently, so two
// actions fired in quick succession are both readable instead of the second
// silently clobbering the first.
export function Toast({ toasts }) {
  const { C } = useApp();
  const list = toasts || [];
  return (
    <View
      pointerEvents="none"
      style={{
        position: 'fixed',
        bottom: S[5],
        left: 0,
        right: 0,
        alignItems: 'center',
        zIndex: 30,
        gap: S[2],
      }}
      role="status"
      accessibilityLiveRegion="polite"
    >
      {list.map((t) => (
        <ToastEntry key={t.id} toast={t} />
      ))}
    </View>
  );
}

function ToastEntry({ toast }) {
  const { C } = useApp();
  const [visible, setVisible] = useState(false);
  useEffect(() => {
    const raf = requestAnimationFrame(() => setVisible(true));
    return () => cancelAnimationFrame(raf);
  }, []);
  const t = tones(C)[toast.tone] || tones(C).green;
  return (
    <View
      style={{
        opacity: visible ? 1 : 0,
        transform: [{ translateY: visible ? 0 : 8 }],
        ...MOTION.base,
      }}
    >
      <View
        style={{
          backgroundColor: t.bg,
          borderWidth: 1,
          borderColor: t.fg + '33',
          borderRadius: R.pill,
          paddingHorizontal: S[4],
          paddingVertical: S[2] + 2,
          ...SHADOW.e2,
        }}
      >
        <Text style={{ color: t.fg, fontSize: 12, fontWeight: '700' }}>{toast.message}</Text>
      </View>
    </View>
  );
}

// Promise-based confirm step for destructive/irreversible actions (Reject,
// Delete scenario, Resolve DLQ) — `dialog` is `{ title, message }` or null;
// see AppContext.confirm() for the resolver plumbing. Confirm defaults to
// kind="danger" since every current caller is a destructive action.
export function ConfirmDialog({ dialog, onConfirm, onCancel }) {
  const { C } = useApp();
  const panelRef = useRef(null);
  // Trap focus, close on Escape, and put focus back where it was. Land on the
  // safe action (cancel) so a stray Enter never confirms a destructive prompt.
  useFocusTrap(panelRef, !!dialog, {
    onEscape: onCancel,
    initialFocus: (node) => node.querySelector?.('button'),
  });
  if (!dialog) return null;
  return (
    <View
      style={{
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        backgroundColor: '#00000066',
        alignItems: 'center',
        justifyContent: 'center',
        zIndex: 40,
        padding: S[4],
      }}
    >
      <View
        ref={panelRef}
        style={{
          width: '100%',
          maxWidth: 420,
          backgroundColor: C.panel,
          borderWidth: 1,
          borderColor: C.line,
          borderRadius: R.xl,
          padding: S[5],
          ...SHADOW.e3,
        }}
        accessibilityRole="alertdialog"
        accessibilityLabel={dialog.title}
        aria-modal="true"
      >
        <Text style={{ color: C.text, fontSize: 17, fontWeight: '800', fontFamily: FONT.display }}>{dialog.title}</Text>
        <Text style={{ color: C.muted, fontSize: 13, lineHeight: 19, marginTop: S[2] }}>{dialog.message}</Text>
        <View style={{ flexDirection: 'row', gap: S[2] + 2, marginTop: S[4] + 2, justifyContent: 'flex-end' }}>
          <Button title="CANCEL" kind="secondary" compact onPress={onCancel} />
          <Button title="CONFIRM" kind="danger" compact onPress={onConfirm} />
        </View>
      </View>
    </View>
  );
}

export function Toggle({ label, value, onValueChange }) {
  const { C } = useApp();
  return (
    <View style={{ marginTop: S[3] + 2, flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between' }}>
      <Text style={{ color: C.muted, fontSize: 12, fontWeight: '700', flex: 1 }}>{label}</Text>
      <Switch
        accessibilityLabel={label}
        value={!!value}
        onValueChange={onValueChange}
        trackColor={{ false: C.panel3, true: C.accentTint }}
        thumbColor={value ? C.accent : C.muted2}
      />
    </View>
  );
}
