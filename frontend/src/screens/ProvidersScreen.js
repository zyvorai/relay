// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, gridCols, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Card, Dot, Empty } from '../components/UI';
import { GlassChip } from '../components/GlassKit';
import { PageHeader } from '../components/PageHeader';

export function ProvidersScreen() {
  const { width } = useWindowDimensions();
  const { C, providers } = useApp();
  const cols = gridCols(width, [
    [1400, 3],
    [900, 2],
  ]);
  const healthy = providers.filter((p) => p.state === 'healthy').length;
  const unconfigured = providers.filter((p) => p.state === 'unconfigured').length;
  const degraded = providers.length - healthy - unconfigured;

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Delivery health"
        title="Providers"
        sub="Notification and delivery dependencies — provider health is separate from verified action state."
      />
      {providers.length ? (
        <>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: S[4] }}>
            <GlassChip label={`${providers.length} providers`} tone="muted" />
            {healthy > 0 ? <GlassChip label={`${healthy} healthy`} tone="healthy" /> : null}
            {unconfigured > 0 ? <GlassChip label={`${unconfigured} unconfigured`} tone="warning" /> : null}
            {degraded > 0 ? <GlassChip label={`${degraded} degraded`} tone="critical" /> : null}
          </View>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
            {providers.map((p, i) => (
              <View key={`${p.id}-${i}`} style={{ width: `${100 / cols}%`, padding: 7 }}>
                <Card elevated style={{ height: '100%' }}>
                  <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12 }}>
                    <View
                      style={{
                        width: 40,
                        height: 40,
                        borderRadius: 12,
                        backgroundColor: C.surface2,
                        borderWidth: 1,
                        borderColor: C.line,
                        alignItems: 'center',
                        justifyContent: 'center',
                      }}
                    >
                      <Dot
                        tone={p.state === 'healthy' ? 'green' : p.state === 'unconfigured' ? 'amber' : 'red'}
                        size={10}
                      />
                    </View>
                    <View style={{ flex: 1, minWidth: 0 }}>
                      <Text style={{ color: C.text, fontWeight: '700', fontSize: 14, fontFamily: FONT.body }} numberOfLines={1}>
                        {p.id}
                      </Text>
                      <Text style={{ color: C.muted, fontSize: 11, marginTop: 3, fontFamily: FONT.mono }}>
                        {p.type} · {Number(p.success_rate || 0).toFixed(1)}% uptime
                      </Text>
                    </View>
                    <Badge state={p.state} />
                  </View>
                </Card>
              </View>
            ))}
          </View>
        </>
      ) : (
        <Empty icon="share-2" title="No providers reported" body="Provider health appears after the dashboard refresh completes." />
      )}
    </ScrollView>
  );
}
