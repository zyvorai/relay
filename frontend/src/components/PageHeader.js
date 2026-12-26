// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/** Centred title and one line of explanation. `section` gives a left-aligned heading inside a page. */
export function PageHeader({ title, sub, right, style, section = false }) {
  const { C } = useApp();
  const align = section ? 'flex-start' : 'center';
  return (
    <View style={[{ alignItems: align, gap: S[3], paddingTop: section ? 0 : S[6], marginBottom: S[6] }, style]}>
      <Text accessibilityRole="header" style={{ color: C.text, fontSize: section ? 24 : 48, fontWeight: '600', letterSpacing: section ? -0.4 : -1.6, textAlign: section ? 'left' : 'center', fontFamily: FONT.display }}>
        {title}
      </Text>
      {sub ? (
        <Text style={{ color: C.muted, fontSize: section ? 15 : 19, lineHeight: section ? 22 : 27, maxWidth: 640, textAlign: section ? 'left' : 'center' }}>{sub}</Text>
      ) : null}
      {right ? <View style={{ flexDirection: 'row', flexWrap: 'wrap', justifyContent: align, gap: S[2], marginTop: S[2] }}>{right}</View> : null}
    </View>
  );
}

export function PanelLabel({ children, style }) {
  const { C } = useApp();
  return (
    <Text
      style={[
        {
          color: C.text,
          fontSize: 20,
          fontWeight: '600',
          marginTop: 4,
          marginBottom: 12,
          fontFamily: FONT.body,
        },
        style,
      ]}
    >
      {children}
    </Text>
  );
}
