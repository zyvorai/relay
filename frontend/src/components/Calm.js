// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// The calm page pattern: one centred state, at most one thing to do, then large quiet cards.

import React from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button } from './UI';

export const CALM_WIDTH = 1040;

export const calmColumn = (pad) => ({ padding: pad, paddingBottom: 100, width: '100%', maxWidth: CALM_WIDTH, alignSelf: 'center' });

export function Hero({ status, tone = 'green', title, sub }) {
  const { C } = useApp();
  return (
    <View style={{ alignItems: 'center', paddingTop: S[7], paddingBottom: S[6], gap: S[3] }}>
      {status ? (
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
          <View style={{ width: 9, height: 9, borderRadius: 5, backgroundColor: C[tone] }} />
          <Text style={{ color: C.text, fontSize: 16, fontWeight: '600', fontFamily: FONT.body }}>{status}</Text>
        </View>
      ) : null}
      <Text accessibilityRole="header" style={{ color: C.text, fontSize: 48, fontWeight: '600', letterSpacing: -1.6, textAlign: 'center', fontFamily: FONT.display }}>
        {title}
      </Text>
      {sub ? <Text style={{ color: C.muted, fontSize: 19, lineHeight: 27, textAlign: 'center', maxWidth: 640, fontFamily: FONT.body }}>{sub}</Text> : null}
    </View>
  );
}

export function Panel({ children, style, accessibilityLabel }) {
  const { C } = useApp();
  return (
    <View accessibilityLabel={accessibilityLabel} style={[{ backgroundColor: C.panel, borderRadius: 24, padding: S[6], marginBottom: S[4] + 4 }, style]}>
      {children}
    </View>
  );
}

export function PanelTitle({ children }) {
  const { C } = useApp();
  return <Text style={{ color: C.text, fontSize: 24, fontWeight: '600', letterSpacing: -0.4, marginBottom: S[2], fontFamily: FONT.display }}>{children}</Text>;
}

export function Nudge({ title, body, action, onPress, children }) {
  const { C } = useApp();
  return (
    <Panel accessibilityLabel="One thing to do">
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: S[4] }}>
        <View style={{ flex: 1, minWidth: 260, gap: 6 }}>
          <Text style={{ color: C.amber, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>One thing to do</Text>
          <Text style={{ color: C.text, fontSize: 28, fontWeight: '600', letterSpacing: -0.5, fontFamily: FONT.display }}>{title}</Text>
          {body ? <Text style={{ color: C.muted, fontSize: 16, lineHeight: 24, fontFamily: FONT.body }}>{body}</Text> : null}
        </View>
        {action ? <Button title={action} onPress={onPress} /> : null}
      </View>
      {children}
    </Panel>
  );
}
