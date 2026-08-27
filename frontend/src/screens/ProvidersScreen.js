// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Card, Dot, Empty } from '../components/UI';
import { PageHeader } from '../components/PageHeader';

export function ProvidersScreen() {
  const { width } = useWindowDimensions();
  const { C, providers } = useApp();
  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Delivery fabric"
        title="Providers"
        sub="Cloud services stay replaceable. Reliability stays in Relay — provider state is separate from acknowledgement and verified action state."
      />
      {providers.length ? (
        <Card elevated style={{ padding: 0, overflow: 'hidden' }}>
          <View style={{ padding: 20, borderBottomWidth: 1, borderColor: C.hairline, backgroundColor: C.surface1 }}>
            <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display }}>
              Explicit, replaceable dependencies
            </Text>
            <Text style={{ color: C.muted, fontSize: 12, lineHeight: 19, marginTop: 7, maxWidth: 700 }}>
              On-prem mocks, webhooks, and optional cloud channels. Relay owns the control loop; providers are plugs.
            </Text>
          </View>
          {providers.map((p, i) => (
            <View
              key={`${p.id}-${i}`}
              style={{
                padding: 18,
                borderBottomWidth: i < providers.length - 1 ? 1 : 0,
                borderColor: C.hairline,
                flexDirection: 'row',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 12,
              }}
            >
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12, flex: 1 }}>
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
                <View style={{ flex: 1 }}>
                  <Text style={{ color: C.text, fontWeight: '700', fontSize: 14, fontFamily: FONT.body }}>{p.id}</Text>
                  <Text style={{ color: C.muted, fontSize: 11, marginTop: 3, fontFamily: FONT.mono }}>
                    {p.type} · {Number(p.success_rate || 0).toFixed(1)}% uptime
                  </Text>
                </View>
              </View>
              <Badge state={p.state} />
            </View>
          ))}
        </Card>
      ) : (
        <Empty title="No providers reported" body="Provider health appears after the dashboard refresh completes." />
      )}
    </ScrollView>
  );
}
