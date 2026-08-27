// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/** Neon preview-style page header: mono eyebrow + display title + muted sub. */
export function PageHeader({ eyebrow, title, sub, right, style }) {
  const { C } = useApp();
  return (
    <View
      style={[
        {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'flex-start',
          gap: 16,
          marginBottom: S[5],
        },
        style,
      ]}
    >
      <View style={{ flex: 1, minWidth: 0 }}>
        {eyebrow ? (
          <Text style={{ color: C.accent, fontSize: 11, fontWeight: '700', letterSpacing: 1.6, fontFamily: FONT.mono }}>
            {String(eyebrow).toUpperCase()}
          </Text>
        ) : null}
        <Text
          style={{
            color: C.text,
            fontSize: 36,
            fontWeight: '600',
            marginTop: eyebrow ? 6 : 0,
            letterSpacing: -1,
            fontFamily: FONT.display,
          }}
        >
          {title}
        </Text>
        {sub ? (
          <Text style={{ color: C.muted, fontSize: 14, lineHeight: 21, marginTop: 10, maxWidth: 720 }}>{sub}</Text>
        ) : null}
      </View>
      {right ? <View style={{ flexShrink: 0, paddingTop: 4 }}>{right}</View> : null}
    </View>
  );
}

export function PanelLabel({ children }) {
  const { C } = useApp();
  return (
    <Text
      style={{
        color: C.muted2,
        fontSize: 10,
        fontWeight: '700',
        letterSpacing: 1.4,
        marginTop: 18,
        marginBottom: 9,
        fontFamily: FONT.mono,
      }}
    >
      {String(children).toUpperCase()}
    </Text>
  );
}
