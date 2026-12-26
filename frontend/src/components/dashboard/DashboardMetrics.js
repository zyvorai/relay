// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { MOTION, R, S } from '../../theme';
import { GlassMetricTile } from '../GlassKit';

export function MetricTile(props) {
  return <GlassMetricTile {...props} />;
}

export function SignalBar({ C, label, value, numeric = 0, tone = 'green', last = false }) {
  const toneMap = {
    green: C.green,
    amber: C.amber,
    red: C.red,
    blue: C.blue,
    mistBlue: C.mistBlue,
    lavender: C.lavender,
    sage: C.sage,
  };
  const fg = toneMap[tone] || C.blue;
  const pct = Math.min(100, Math.max(0, numeric));
  return (
    <View style={{ paddingVertical: S[3], borderBottomWidth: last ? 0 : 1, borderColor: C.line }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginBottom: 6 }}>
        <Text style={{ color: C.muted, fontSize: 12, flex: 1, paddingRight: 8 }}>{label}</Text>
        <Text style={{ color: fg, fontWeight: '800', fontSize: 13 }}>{value}</Text>
      </View>
      <View style={{ height: 6, borderRadius: 3, backgroundColor: C.panel2, overflow: 'hidden' }}>
        <View
          style={{
            height: '100%',
            width: `${pct || (parseFloat(String(value)) || 0)}%`,
            backgroundColor: fg,
            borderRadius: 3,
            ...MOTION.base,
          }}
        />
      </View>
    </View>
  );
}

export function ProviderHealthRow({ C, provider, index, total, onPress }) {
  const tone = provider.state === 'healthy' ? 'green' : provider.state === 'unconfigured' ? 'amber' : 'red';
  const fg = tone === 'green' ? C.green : tone === 'amber' ? C.amber : C.red;
  const pct = provider.state === 'healthy' ? 100 : provider.state === 'unconfigured' ? 40 : 15;

  return (
    <View
      style={{
        paddingVertical: S[3],
        borderBottomWidth: index < total - 1 ? 1 : 0,
        borderColor: C.line,
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10, flex: 1 }}>
          <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: fg }} />
          <View>
            <Text style={{ color: C.text, fontWeight: '700', fontSize: 12 }}>{provider.id}</Text>
            <Text style={{ color: C.muted, fontSize: 10, marginTop: 2 }}>{provider.type}</Text>
          </View>
        </View>
        <Text style={{ color: fg, fontWeight: '800', fontSize: 10, letterSpacing: 0.5 }}>
          {String(provider.state || '').toUpperCase()}
        </Text>
      </View>
      <View style={{ height: 4, borderRadius: 2, backgroundColor: C.panel2, overflow: 'hidden' }}>
        <View style={{ height: '100%', width: `${pct}%`, backgroundColor: fg, borderRadius: 2, ...MOTION.base }} />
      </View>
    </View>
  );
}

export function EventCapsuleStrip({ C, events, onOpen }) {
  if (!events?.length) return null;
  return (
    <View style={{ marginBottom: S[4] }}>
      <Text style={{ color: C.muted, fontSize: 10, fontWeight: '800', letterSpacing: 1, marginBottom: S[2] }}>
        LIVE EVENTS
      </Text>
      <View style={{ flexDirection: 'row', gap: S[2], overflow: 'scroll', paddingBottom: 4 }}>
        {events.slice(0, 6).map((e) => (
          <EventCapsule key={e.id} C={C} event={e} onOpen={onOpen} />
        ))}
      </View>
    </View>
  );
}

// Whole card is the tap target (not just the "Open →" text) — a bigger,
// more forgiving hit area, with the same hover-lift/press-scale feedback
// used everywhere else interactive.
function EventCapsule({ C, event: e, onOpen }) {
  const [hover, setHover] = useState(false);
  const hot = ['awaiting_ack', 'escalated', 'failed', 'compensating', 'compensated'].includes(e.state);
  return (
    <Pressable
      onPress={() => onOpen(e.id)}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={({ pressed }) => ({
        minWidth: 160,
        padding: S[3],
        borderRadius: R.md,
        backgroundColor: hot ? C.amberSoft : C.panel2,
        borderWidth: 1,
        borderColor: hot ? C.amber + '55' : hover ? C.accent + '55' : C.line,
        transform: [{ translateY: hover ? -1 : 0 }, { scale: pressed ? 0.98 : 1 }],
        ...(hot
          ? {
              shadowColor: C.amber,
              shadowOpacity: 0.25,
              shadowRadius: 12,
              shadowOffset: { width: 0, height: 0 },
            }
          : {}),
        ...MOTION.fast,
      })}
    >
      <Text style={{ color: C.text, fontSize: 12, fontWeight: '700' }} numberOfLines={1}>
        {e.type}
      </Text>
      <Text style={{ color: C.muted, fontSize: 10, marginTop: 4 }} numberOfLines={1}>
        {e.source}
      </Text>
      <Text style={{ color: C.accent, fontSize: 10, fontWeight: '700', marginTop: 8 }}>Open →</Text>
    </Pressable>
  );
}
