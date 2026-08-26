// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, SHADOW, finishTone, glassSection, theatreEnter } from '../theme';
import { useApp } from '../state/AppContext';
import { useAnimatedNumber } from '../hooks/useAnimatedNumber';

const TONE_ICON = {
  healthy: 'check-circle',
  warn: 'alert-triangle',
  critical: 'x-circle',
  info: 'info',
  mistBlue: 'bell',
  lavender: 'check-circle',
  sage: 'shield',
  deepBlue: 'layers',
  blue: 'activity',
  green: 'check-circle',
  amber: 'alert-triangle',
  red: 'x-circle',
};

const HERO_BORDER = {
  healthy: 'accent',
  good: 'blue',
  warn: 'amber',
  critical: 'red',
  neutral: 'line',
};

export function GlassPanel({ children, style, tone, elevated = false, onPress }) {
  const { C, mode } = useApp();
  const [hover, setHover] = useState(false);
  const t = tone ? finishTone(C, tone) : null;
  const border = t ? t.fg + '55' : C.glassBorder;
  const body = (
    <View
      style={[
        {
          borderRadius: R.lg,
          borderWidth: 1,
          borderColor: hover && onPress ? C.accent + '55' : border,
          padding: S[5] - 2,
          overflow: 'hidden',
          ...glassSection(C, mode === 'dark'),
          ...(elevated ? (mode === 'dark' ? SHADOW.cardDark : SHADOW.card) : SHADOW.e1),
          transform: hover && onPress ? [{ translateY: -1 }] : [{ translateY: 0 }],
          ...MOTION.theatre,
        },
        style,
      ]}
    >
      {children}
    </View>
  );
  if (!onPress) return body;
  return (
    <Pressable onPress={onPress} onHoverIn={() => setHover(true)} onHoverOut={() => setHover(false)}>
      {body}
    </Pressable>
  );
}

export function GlassHero({ children, variant = 'healthy', style }) {
  const { C, mode } = useApp();
  const borderKey = HERO_BORDER[variant] || 'line';
  const glow = finishTone(C, borderKey === 'accent' ? 'blue' : borderKey === 'line' ? 'mistBlue' : borderKey);
  return (
    <View
      style={[
        {
          borderRadius: R.lg,
          borderWidth: 1,
          borderColor: glow.fg + '66',
          overflow: 'hidden',
          position: 'relative',
          ...glassSection(C, mode === 'dark'),
          ...(mode === 'dark' ? SHADOW.cardDark : SHADOW.card),
        },
        style,
      ]}
    >
      <View
        style={{
          position: 'absolute',
          top: -60,
          right: -40,
          width: 220,
          height: 220,
          borderRadius: 110,
          backgroundColor: glow.fg,
          opacity: mode === 'dark' ? 0.14 : 0.1,
          filter: 'blur(50px)',
        }}
      />
      <View
        style={{
          position: 'absolute',
          bottom: -30,
          left: -30,
          width: 140,
          height: 140,
          borderRadius: 70,
          backgroundColor: C.lavender,
          opacity: 0.06,
          filter: 'blur(40px)',
        }}
      />
      <View style={{ position: 'relative', zIndex: 1 }}>{children}</View>
    </View>
  );
}

export function GlassMetricTile({ label, value, sub, tone = 'blue', index = 0, icon }) {
  const { C, mode } = useApp();
  const t = finishTone(C, tone);
  const num = typeof value === 'number' ? value : parseFloat(String(value).replace(/[^0-9.-]/g, ''));
  const animated = useAnimatedNumber(Number.isFinite(num) ? num : 0);
  const display = typeof value === 'number' ? animated : value;
  const iconName = icon || TONE_ICON[tone] || 'activity';

  return (
    <View
      style={[
        {
          flex: 1,
          minWidth: 150,
          borderRadius: R.lg,
          borderWidth: 1,
          borderColor: C.hairline || C.glassBorder,
          padding: S[4] + 2,
          ...glassSection(C, mode === 'dark'),
          ...(mode === 'dark' ? SHADOW.cardDark : SHADOW.card),
          ...theatreEnter(index),
        },
      ]}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2], marginBottom: S[3] }}>
        <View
          style={{
            width: 32,
            height: 32,
            borderRadius: R.sm,
            backgroundColor: t.bg,
            alignItems: 'center',
            justifyContent: 'center',
            borderWidth: 1,
            borderColor: t.fg + '33',
          }}
        >
          <Feather name={iconName} size={16} color={t.fg} />
        </View>
        <Text style={{ color: C.muted, fontSize: 10, fontWeight: '800', letterSpacing: 0.6, flex: 1, textTransform: 'uppercase' }}>
          {label}
        </Text>
      </View>
      <Text
        style={{
          color: C.text,
          fontSize: 32,
          fontWeight: '800',
          letterSpacing: -1.5,
          fontFamily: FONT.display,
          fontVariant: ['tabular-nums'],
        }}
      >
        {display}
      </Text>
      <Text style={{ color: t.fg, fontSize: 11, fontWeight: '600', marginTop: S[1] }}>{sub}</Text>
    </View>
  );
}

export function GlassChip({ label, tone = 'healthy', onPress, badge }) {
  const { C } = useApp();
  const t = finishTone(C, tone === 'healthy' ? 'green' : tone === 'warning' ? 'amber' : tone === 'critical' ? 'red' : tone === 'muted' ? 'blue' : tone);
  const [hover, setHover] = useState(false);
  const style = {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 6,
    paddingHorizontal: 10,
    paddingVertical: 5,
    borderRadius: R.pill,
    backgroundColor: hover && onPress ? t.bg : C.surface2 || C.panel2,
    borderWidth: 1,
    borderColor: t.fg + (hover && onPress ? '66' : '44'),
    ...MOTION.fast,
  };
  const inner = (
    <>
      <View style={{ width: 6, height: 6, borderRadius: 3, backgroundColor: tone === 'muted' ? C.muted : t.fg }} />
      <Text style={{ color: tone === 'muted' ? C.muted : t.fg, fontSize: 10, fontWeight: '800', letterSpacing: 0.4 }}>{label}</Text>
      {badge > 0 ? (
        <View style={{ minWidth: 16, height: 16, paddingHorizontal: 4, borderRadius: 8, backgroundColor: t.bg, alignItems: 'center', justifyContent: 'center' }}>
          <Text style={{ color: t.fg, fontSize: 9, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </>
  );
  if (!onPress) return <View style={style}>{inner}</View>;
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={style}
    >
      {inner}
    </Pressable>
  );
}
