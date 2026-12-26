// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/** Apple Store–style page header: large title + muted lede. */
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
          marginBottom: S[6],
        },
        style,
      ]}
    >
      <View style={{ flex: 1, minWidth: 0 }}>
        {eyebrow ? (
          <Text
            style={{
              color: C.muted,
              fontSize: 11,
              fontWeight: '700',
              letterSpacing: 1,
              textTransform: 'uppercase',
              fontFamily: FONT.body,
            }}
          >
            {eyebrow}
          </Text>
        ) : null}
        <Text
          style={{
            color: C.text,
            fontSize: 32,
            fontWeight: '600',
            marginTop: eyebrow ? 6 : 0,
            letterSpacing: -0.7,
            fontFamily: FONT.display,
          }}
        >
          {title}
        </Text>
        {sub ? (
          <Text style={{ color: C.muted, fontSize: 17, lineHeight: 25, marginTop: 8, maxWidth: 720 }}>{sub}</Text>
        ) : null}
      </View>
      {right ? <View style={{ flexShrink: 0, paddingTop: 4 }}>{right}</View> : null}
    </View>
  );
}

export function PanelLabel({ children, style }) {
  const { C } = useApp();
  return (
    <Text
      style={[
        {
          color: C.muted,
          fontSize: 12,
          fontWeight: '600',
          marginTop: 18,
          marginBottom: 9,
          fontFamily: FONT.body,
        },
        style,
      ]}
    >
      {children}
    </Text>
  );
}
