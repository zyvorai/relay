// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Card, Dot, Empty, SectionTitle } from '../components/UI';

export function ProvidersScreen() {
  const { width } = useWindowDimensions();
  const { C, providers } = useApp();
  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <SectionTitle eyebrow="Dependency boundary" title="Provider health" />
      {providers.length ? (
        <Card elevated style={{ padding: 0, overflow: 'hidden' }}>
          <View style={{ padding: 20, borderBottomWidth: 1, borderColor: C.line, backgroundColor: C.panel2 }}>
            <Text style={{ color: C.text, fontSize: 18, fontWeight: '900' }}>
              Cloud services stay replaceable. Reliability stays in Relay.
            </Text>
            <Text style={{ color: C.muted, fontSize: 12, lineHeight: 19, marginTop: 7, maxWidth: 700 }}>
              GCP Pub/Sub and FCM are first-class providers, not hidden assumptions. Relay keeps provider state separate
              from business acknowledgement and verified action state.
            </Text>
          </View>
          {providers.map((p, i) => (
            <View
              key={`${p.id}-${i}`}
              style={{
                padding: 18,
                borderBottomWidth: i < providers.length - 1 ? 1 : 0,
                borderColor: C.line,
                flexDirection: 'row',
                alignItems: 'center',
                justifyContent: 'space-between',
                gap: 12,
              }}
            >
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 12, flex: 1 }}>
                <View
                  style={{
                    width: 38,
                    height: 38,
                    borderRadius: 12,
                    backgroundColor: C.panel3,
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
                  <Text style={{ color: C.text, fontWeight: '900', fontSize: 13 }}>{p.id}</Text>
                  <Text style={{ color: C.muted, fontSize: 10, marginTop: 3 }}>
                    {p.type} · {Number(p.success_rate || 0).toFixed(1)}% observed success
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
