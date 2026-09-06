// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, glassSection, statusToneColors } from '../../theme';
import { GlassChip, GlassHero } from '../GlassKit';
import { scoreVariant } from './ControlLoopRings';
import { useApp } from '../../state/AppContext';

export function DashboardHero({ score, attention, wide, style, children }) {
  const variant = scoreVariant(score);
  return (
    <GlassHero variant={variant} style={[{ padding: S[6] - 4, minHeight: wide ? 280 : 240 }, style]}>
      {children}
    </GlassHero>
  );
}

export function StatusRibbon({ attention, live, ready, integrityLine, onChipPress, actions }) {
  const { C, mode, session } = useApp();
  const tenant = session?.tenant || session?.tenant_id || 'fasal-demo';
  const needsAttention = attention?.total > 0;

  const chips = [];
  if (attention?.total > 0) {
    chips.push({ label: `${attention.total} ATTENTION`, tone: 'attention', filter: 'attention' });
  }
  if (attention?.dlq > 0) {
    chips.push({ label: `${attention.dlq} DLQ`, tone: 'critical', filter: 'failed' });
  }
  const liveOn = live === 'live' || live === 'on' || live === true;
  chips.push({ label: liveOn ? 'LIVE' : live === 'poll' ? 'POLL' : 'IDLE', tone: liveOn ? 'healthy' : 'info', filter: null });
  const readyOk = ready?.status === 'ready' || ready?.status === 'ok' || ready?.ok;
  chips.push({ label: readyOk ? 'READY' : String(ready?.status || '…').toUpperCase(), tone: readyOk ? 'verified' : 'attention', filter: null });

  return (
    <View
      style={{
        marginBottom: S[5],
        flexDirection: 'row',
        flexWrap: 'wrap',
        alignItems: 'flex-start',
        justifyContent: 'space-between',
        gap: S[4],
      }}
    >
      <View style={{ flex: 1, minWidth: 240 }}>
        <Text style={{ color: C.muted, fontSize: 11, fontWeight: '700', letterSpacing: 1, textTransform: 'uppercase', fontFamily: FONT.body }}>
          Tenant
        </Text>
        <Text style={{ color: C.text, fontSize: 32, fontWeight: '600', marginTop: 6, letterSpacing: -0.8, fontFamily: FONT.display }}>
          {tenant}
        </Text>
        <Text style={{ color: C.muted, fontSize: 14, marginTop: 6, lineHeight: 20 }}>
          {integrityLine || (needsAttention ? 'Control loop needs operator attention.' : 'Integrity holding — all stages within tolerance.')}
        </Text>
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: 14 }}>
          {chips.map((chip) => {
            const colors = statusToneColors(C, chip.tone);
            return (
              <GlassChip
                key={chip.label}
                label={chip.label}
                tone={chip.tone === 'attention' ? 'warning' : chip.tone === 'critical' ? 'critical' : chip.tone === 'healthy' || chip.tone === 'verified' ? 'green' : 'muted'}
                onPress={chip.filter && onChipPress ? () => onChipPress(chip.filter) : undefined}
                style={{
                  backgroundColor: colors.chip,
                  borderColor: colors.border,
                }}
              />
            );
          })}
        </View>
      </View>
      {actions ? <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 10, alignItems: 'center' }}>{actions}</View> : null}
    </View>
  );
}

export function PriorityActionCard({ C, priority, title, body, actionLabel, onPress, icon = 'alert-circle', tone }) {
  const { mode } = useApp();
  const toneKey = tone || (priority === 1 ? 'critical' : priority === 2 ? 'escalated' : 'verified');
  const colors = statusToneColors(C, toneKey === 'escalated' ? 'escalated' : toneKey);
  const border = colors.text;
  const bg = colors.chip;
  return (
    <View
      style={{
        borderRadius: R.lg,
        borderWidth: 1,
        borderColor: colors.border,
        backgroundColor: bg,
        padding: S[4],
        marginTop: S[3],
        flex: 1,
        minWidth: 260,
        ...glassSection(C),
        boxShadow: mode === 'dark' ? '0 1px 0 rgba(255,255,255,0.04) inset' : undefined,
        ...MOTION.theatre,
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'flex-start', gap: S[3] }}>
        <View
          style={{
            width: 36,
            height: 36,
            borderRadius: R.md,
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
          <Text style={{ color: border, fontSize: 10, fontWeight: '900', letterSpacing: 1, fontFamily: FONT.mono }}>P{priority}</Text>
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
