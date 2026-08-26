// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, glassSection } from '../../theme';
import { GlassChip, GlassHero } from '../GlassKit';
import { scoreVariant } from './ControlLoopRings';
import { useApp } from '../../state/AppContext';

export function DashboardHero({ score, attention, wide, children }) {
  const variant = scoreVariant(score);
  return (
    <GlassHero variant={variant} style={{ padding: S[6] - 4, minHeight: wide ? 280 : 240 }}>
      {children}
    </GlassHero>
  );
}

export function StatusRibbon({ attention, live, ready, integrityLine, onChipPress }) {
  const { C, mode, session } = useApp();
  const tenant = session?.tenant || 'fasal-demo';
  const needsAttention = attention?.total > 0;
  const ribbonTone = needsAttention ? 'warning' : attention?.dlq > 0 ? 'critical' : 'healthy';

  const chips = [];
  if (attention?.total > 0) {
    chips.push({ label: `${attention.total} attention`, tone: 'warning', filter: 'attention' });
  }
  if (attention?.dlq > 0) {
    chips.push({ label: `${attention.dlq} DLQ`, tone: 'critical', filter: 'failed' });
  }
  if (attention?.ack > 0) {
    chips.push({ label: `${attention.ack} awaiting ACK`, tone: 'warning', filter: 'awaiting_ack' });
  }
  const liveLabel = live === 'live' ? 'LIVE' : live === 'poll' ? 'POLL' : 'IDLE';
  chips.push({ label: liveLabel, tone: live === 'live' ? 'green' : 'muted', filter: null });
  const health =
    ready?.status === 'ready' ? 'READY' : ready?.status === 'unready' ? 'DEGRADED' : '…';
  chips.push({ label: health, tone: ready?.status === 'ready' ? 'green' : 'amber', filter: null });

  const borderTone = ribbonTone === 'healthy' ? C.green : ribbonTone === 'warning' ? C.amber : C.red;

  return (
    <View
      style={{
        position: 'sticky',
        top: 0,
        zIndex: 5,
        marginBottom: S[4],
        marginHorizontal: -2,
        paddingHorizontal: 2,
        paddingVertical: S[3],
        borderRadius: R.lg,
        borderWidth: 1,
        borderColor: borderTone + '33',
        ...glassSection(C, mode === 'dark'),
        backgroundColor: mode === 'dark' ? C.glassStrong : C.navBgOpen,
        backdropFilter: 'saturate(180%) blur(20px)',
        WebkitBackdropFilter: 'saturate(180%) blur(20px)',
      }}
    >
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: S[2], marginBottom: S[2] }}>
        <View style={{ flex: 1, minWidth: 200 }}>
          <Text style={{ color: C.text, fontSize: 13, fontWeight: '700', fontFamily: FONT.display }}>
            {tenant}
          </Text>
          <Text style={{ color: C.muted, fontSize: 11, marginTop: 2, lineHeight: 16 }}>
            {integrityLine || (needsAttention ? 'Control loop needs operator attention.' : 'Integrity holding — all stages within tolerance.')}
          </Text>
        </View>
      </View>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[2] }}>
        {chips.map((chip) => (
          <GlassChip
            key={chip.label}
            label={chip.label}
            tone={chip.tone}
            onPress={chip.filter && onChipPress ? () => onChipPress(chip.filter) : undefined}
          />
        ))}
      </View>
    </View>
  );
}

export function PriorityActionCard({ C, priority, title, body, actionLabel, onPress, icon = 'alert-circle' }) {
  const { mode } = useApp();
  const border = priority === 1 ? C.red : priority === 2 ? C.amber : C.accent;
  const bg = priority === 1 ? C.redSoft : priority === 2 ? C.amberSoft : C.accentTint;
  return (
    <View
      style={{
        borderRadius: R.md,
        borderWidth: 1,
        borderLeftWidth: 4,
        borderColor: C.hairline || C.line,
        borderLeftColor: border,
        backgroundColor: bg,
        padding: S[4],
        marginTop: S[3],
        ...glassSection(C, mode === 'dark'),
        boxShadow: mode === 'dark' ? '0 1px 0 rgba(255,255,255,0.04) inset' : undefined,
        ...MOTION.theatre,
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'flex-start', gap: S[3] }}>
        <View
          style={{
            width: 36,
            height: 36,
            borderRadius: R.sm,
            backgroundColor: C.panel,
            alignItems: 'center',
            justifyContent: 'center',
            borderWidth: 1,
            borderColor: border + '44',
          }}
        >
          <Feather name={icon} size={18} color={border} />
        </View>
        <View style={{ flex: 1 }}>
          <Text style={{ color: border, fontSize: 9, fontWeight: '900', letterSpacing: 1 }}>P{priority}</Text>
          <Text style={{ color: C.text, fontSize: 15, fontWeight: '700', marginTop: 2, fontFamily: FONT.display }}>{title}</Text>
          <Text style={{ color: C.muted, fontSize: 12, lineHeight: 17, marginTop: 4 }}>{body}</Text>
          {actionLabel && onPress ? (
            <Text onPress={onPress} style={{ color: C.accent, fontSize: 12, fontWeight: '700', marginTop: S[2] }}>
              {actionLabel} →
            </Text>
          ) : null}
        </View>
      </View>
    </View>
  );
}
