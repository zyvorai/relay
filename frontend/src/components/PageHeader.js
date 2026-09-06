// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/** Terminal-style page header: accent prompt eyebrow + mono title. */
export function PageHeader({ eyebrow, title, sub, right, style }) {
  const { C } = useApp();
  return (
    <View
      style={[
        {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'flex-end',
          gap: 20,
          paddingTop: 10,
          paddingBottom: 16,
          marginBottom: S[2],
        },
        style,
      ]}
    >
      <View style={{ flex: 1, minWidth: 0 }}>
        {eyebrow ? (
          <Text
            style={{
              color: C.cyan || C.mistBlue,
              fontSize: 11,
              fontWeight: '600',
              letterSpacing: 0.4,
              fontFamily: FONT.mono,
              marginBottom: 6,
            }}
          >
            {`› ${String(eyebrow).toLowerCase()}`}
          </Text>
        ) : null}
        <Text
          style={{
            color: C.text,
            fontSize: 26,
            fontWeight: '600',
            letterSpacing: -0.4,
            fontFamily: FONT.display,
            lineHeight: 32,
          }}
        >
          {title}
          <Text style={{ color: C.accent }}>_</Text>
        </Text>
        {sub ? (
          <Text
            style={{
              color: C.muted,
              fontSize: 13,
              lineHeight: 20,
              marginTop: 8,
              maxWidth: 640,
              fontFamily: FONT.body,
            }}
          >
            {sub}
          </Text>
        ) : null}
      </View>
      {right ? <View style={{ flexShrink: 0, paddingBottom: 2 }}>{right}</View> : null}
    </View>
  );
}

export function PanelLabel({ children, style }) {
  const { C } = useApp();
  return (
    <Text
      style={[
        {
          color: C.amber,
          fontSize: 10,
          fontWeight: '600',
          letterSpacing: 0.8,
          textTransform: 'uppercase',
          fontFamily: FONT.mono,
          marginBottom: 8,
        },
        style,
      ]}
    >
      {children}
    </Text>
  );
}
