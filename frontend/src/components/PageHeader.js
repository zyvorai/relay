// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/** Kryton-style page header: accent eyebrow + title + lead + right CTA. */
export function PageHeader({ eyebrow, title, sub, right, style }) {
  const { C } = useApp();
  return (
    <View
      style={[
        {
          flexDirection: 'row',
          justifyContent: 'space-between',
          alignItems: 'flex-end',
          gap: 24,
          paddingTop: 14,
          paddingBottom: 18,
          marginBottom: S[2],
        },
        style,
      ]}
    >
      <View style={{ flex: 1, minWidth: 0 }}>
        {eyebrow ? (
          <Text
            style={{
              color: C.accent,
              fontSize: 12,
              fontWeight: '600',
              letterSpacing: 0.8,
              textTransform: 'uppercase',
              opacity: 0.85,
              fontFamily: FONT.body,
              marginBottom: 6,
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
            letterSpacing: -0.5,
            fontFamily: FONT.display,
            lineHeight: 36,
          }}
        >
          {title}
        </Text>
        {sub ? (
          <Text
            style={{
              color: C.muted,
              fontSize: 16,
              lineHeight: 24,
              marginTop: 10,
              maxWidth: 560,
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
          color: C.muted2,
          fontSize: 11,
          fontWeight: '700',
          letterSpacing: 1,
          textTransform: 'uppercase',
          fontFamily: FONT.body,
          marginBottom: 8,
        },
        style,
      ]}
    >
      {children}
    </Text>
  );
}
