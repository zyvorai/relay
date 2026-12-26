// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useMemo, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, prefersReducedMotion, theatreEnter } from '../../theme';
import { useAnimatedNumber } from '../../hooks/useAnimatedNumber';

function ringStroke(value, radius) {
  const circumference = 2 * Math.PI * radius;
  if (value == null || !Number.isFinite(value)) return { dash: 0, gap: circumference };
  const filled = (Math.min(100, Math.max(0, value)) / 100) * circumference;
  return { dash: filled, gap: circumference - filled };
}

function buildRingsSvg(rings, radii, animate) {
  const ringEls = rings
    .map((ring, i) => {
      const radius = radii[i] ?? 28;
      const { dash, gap } = ringStroke(ring.value, radius);
      const empty = ring.value == null;
      const delay = i * 120;
      const animClass = animate ? `class="revati-orbit-ring" style="animation-delay:${delay}ms"` : '';
      return `
        <g>
          <circle cx="100" cy="100" r="${radius}" fill="none" stroke="rgba(128,128,128,0.15)" stroke-width="5"/>
          <circle cx="100" cy="100" r="${radius}" fill="none" stroke="${ring.color}"
            stroke-width="5" stroke-linecap="${empty ? 'butt' : 'round'}"
            stroke-dasharray="${empty ? '2 7' : `${dash} ${gap}`}"
            transform="rotate(-90 100 100)" opacity="${empty ? 0.25 : 0.92}" ${animClass}/>
        </g>`;
    })
    .join('');
  return `<svg viewBox="0 0 200 200" width="100%" height="100%" xmlns="http://www.w3.org/2000/svg">${ringEls}</svg>`;
}

export function dashboardRingsFromData(d, C) {
  const accepted = Number(d?.accepted_events || 0);
  const verified = Number(d?.verified_actions || 0);
  const ack = Number(d?.ack_rate || 0);
  // notification_success is already a 0-100 percentage (see pct() usage in
  // DashboardScreen) — do not re-scale it here.
  const notify = Number(d?.notification_success || 0);
  const verifyShare = accepted > 0 ? Math.min(100, (verified / accepted) * 100) : null;
  const dlq = Number(d?.dlq || 0);
  const queueHealth = Math.max(0, 100 - dlq * 12);

  return [
    { id: 'accept', label: 'Accept', value: accepted > 0 ? 100 : 0, color: C.green },
    { id: 'notify', label: 'Notify', value: notify, color: C.accent },
    { id: 'ack', label: 'Ack', value: ack, color: C.amber },
    { id: 'act', label: 'Act', value: verifyShare != null ? Math.min(100, verifyShare + 20) : notify * 0.8, color: C.mistBlue },
    { id: 'verify', label: 'Verify', value: verifyShare, color: C.green },
    { id: 'queue', label: 'Queue', value: queueHealth, color: dlq > 0 ? C.amber : C.green },
  ];
}

// Honest empty-state rings for pre-data contexts (pre-auth login, pre-setup
// onboarding) — the same real component operators see live, just with
// nothing to report yet (ringStroke renders null values as dashed/unfilled).
export function idleRings(C) {
  return [
    { id: 'accept', label: 'Accept', value: null, color: C.green },
    { id: 'notify', label: 'Notify', value: null, color: C.accent },
    { id: 'ack', label: 'Ack', value: null, color: C.amber },
    { id: 'act', label: 'Act', value: null, color: C.mistBlue },
    { id: 'verify', label: 'Verify', value: null, color: C.green },
  ];
}

export function scoreTone(score, C) {
  if (score == null) return C.muted;
  if (score >= 95) return C.green;
  if (score >= 75) return C.accent;
  if (score >= 50) return C.amber;
  return C.red;
}

export function scoreVariant(score) {
  if (score == null) return 'neutral';
  if (score >= 95) return 'healthy';
  if (score >= 75) return 'good';
  if (score >= 50) return 'warn';
  return 'critical';
}

export function ControlLoopRings({ C, rings, centerLabel = 'Integrity', score, onRingPress }) {
  const radii = [82, 70, 58, 46, 34, 24];
  const animate = !prefersReducedMotion();
  const animatedScore = useAnimatedNumber(score ?? 0);
  const svgHtml = useMemo(() => buildRingsSvg(rings, radii, animate), [rings, animate]);
  const tone = scoreTone(score, C);
  const storageKey = 'revati-orbit-expanded';
  const [expanded, setExpanded] = useState(() => {
    if (typeof sessionStorage === 'undefined') return true;
    const v = sessionStorage.getItem(storageKey);
    return v == null ? true : v === '1';
  });

  function toggleExpanded() {
    const next = !expanded;
    setExpanded(next);
    try {
      sessionStorage.setItem(storageKey, next ? '1' : '0');
    } catch {
      /* ignore */
    }
  }

  return (
    <View style={{ ...theatreEnter(1) }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: expanded ? S[2] : 0 }}>
        {!expanded ? (
          <Text style={{ color: C.muted, fontSize: 11, flex: 1 }}>
            {rings.map((r) => `${r.label} ${r.value != null ? Math.round(r.value) + '%' : '—'}`).join(' · ')}
          </Text>
        ) : null}
        <Pressable
          onPress={toggleExpanded}
          accessibilityLabel={expanded ? 'Collapse orbit legend' : 'Expand orbit legend'}
          style={({ hovered }) => ({
            paddingHorizontal: 8,
            paddingVertical: 4,
            borderRadius: R.sm,
            backgroundColor: hovered ? C.accentTint : 'transparent',
            marginLeft: 'auto',
            ...MOTION.fast,
          })}
        >
          <Feather name={expanded ? 'chevron-up' : 'chevron-down'} size={16} color={C.muted} />
        </Pressable>
      </View>
      {expanded ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[4], alignItems: 'center' }}>
          <View
            style={{
              width: 200,
              height: 200,
              position: 'relative',
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <View
              style={{
                position: 'absolute',
                width: 200,
                height: 200,
                ...(typeof document !== 'undefined' ? { dangerouslySetInnerHTML: { __html: svgHtml } } : {}),
              }}
            />
            <View style={{ alignItems: 'center', zIndex: 1 }}>
              <Text style={{ color: C.muted, fontSize: 10, fontWeight: '700', letterSpacing: 1.2, textTransform: 'uppercase' }}>
                {centerLabel}
              </Text>
              <Text style={{ color: tone, fontSize: 32, fontWeight: '800', letterSpacing: -1.5, fontFamily: FONT.display }}>
                {score == null ? '—' : animatedScore}
                {score != null ? <Text style={{ fontSize: 16, fontWeight: '700' }}>%</Text> : null}
              </Text>
            </View>
          </View>

          <View style={{ flex: 1, minWidth: 160, gap: 6 }}>
            {rings.map((ring, index) => (
              <RingLegendRow
                key={ring.id}
                C={C}
                ring={ring}
                index={index}
                onPress={onRingPress ? () => onRingPress(ring) : undefined}
              />
            ))}
          </View>
        </View>
      ) : null}
    </View>
  );
}

function RingLegendRow({ C, ring, index, onPress }) {
  const tone = scoreTone(ring.value, C);
  const rowStyle = {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 10,
    paddingVertical: 6,
    paddingHorizontal: 8,
    borderRadius: R.sm,
    ...MOTION.fast,
  };
  const inner = (
    <>
      <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: ring.color }} />
      <View style={{ flex: 1, minWidth: 0 }}>
        <Text style={{ color: C.text, fontSize: 13, fontWeight: '600' }}>{ring.label}</Text>
        <Text style={{ color: ring.value != null ? tone : C.muted2, fontSize: 11, marginTop: 1 }}>
          {ring.value != null ? `${Math.round(ring.value)}%` : 'No data'}
        </Text>
      </View>
    </>
  );
  if (onPress) {
    return (
      <Pressable onPress={onPress} style={({ hovered }) => ({ ...rowStyle, backgroundColor: hovered ? C.accentTint : 'transparent' })}>
        {inner}
      </Pressable>
    );
  }
  return <View style={rowStyle}>{inner}</View>;
}
