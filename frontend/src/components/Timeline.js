// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge } from './UI';

export function Timeline({ items = [] }) {
  const { C } = useApp();
  return (
    <View>
      {items.map((x, i) => {
        const latest = i === items.length - 1;
        return (
          <View key={`${x.seq || i}-${x.at}`} style={{ flexDirection: 'row', gap: S[3], minHeight: 68 }}>
            <View style={{ alignItems: 'center', width: 20 }}>
              <View
                style={{
                  width: latest ? 10 : 8,
                  height: latest ? 10 : 8,
                  borderRadius: 10,
                  backgroundColor: latest ? C.accent : C.muted2,
                  marginTop: 6,
                  borderWidth: latest ? 2 : 0,
                  borderColor: latest ? C.accent + '33' : 'transparent',
                }}
              />
              {i < items.length - 1 ? (
                <View style={{ width: 1, flex: 1, backgroundColor: C.hairline, marginVertical: 6 }} />
              ) : null}
            </View>
            <View
              style={{
                flex: 1,
                paddingBottom: S[4],
                borderBottomWidth: i < items.length - 1 ? 1 : 0,
                borderBottomColor: C.hairline,
              }}
            >
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 8 }}>
                <Text style={{ color: C.text, fontWeight: '600', fontSize: 14, fontFamily: FONT.display, flex: 1 }}>
                  {x.message || x.kind}
                </Text>
                <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.mono }}>
                  {new Date(x.at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}
                </Text>
              </View>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginTop: 8 }}>
                <Badge state={x.state} />
                {x.actor ? <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }}>by {x.actor}</Text> : null}
              </View>
            </View>
          </View>
        );
      })}
    </View>
  );
}
