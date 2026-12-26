// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Pressable, Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { ago } from '../utils/reliability.mjs';
import { eventStoreCardProps } from './StoreCard';

/** One event as a quiet line: what, from where, and where it has got to. */
export function EventRow({ event: e, onPress, label, first = false, highlighted = false }) {
  const { C } = useApp();
  const at = e.updated_at || e.accepted_at;
  // The same wording as the rest of the console ("Rolled back", not "compensated"), in sentence case.
  const words = eventStoreCardProps(e).eyebrow.toLowerCase();
  const state = words.charAt(0).toUpperCase() + words.slice(1);
  const detail = [e.source, e.severity, at ? ago(at) : ''].filter(Boolean).join(' · ');
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={label || e.type}
      style={({ hovered }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        gap: S[4],
        paddingVertical: S[4],
        paddingHorizontal: S[3],
        borderRadius: highlighted || hovered ? 12 : 0,
        borderTopWidth: first ? 0 : 1,
        borderTopColor: C.line,
        backgroundColor: highlighted ? C.accentTint : hovered ? C.navHover : 'transparent',
      })}
    >
      <View style={{ flex: 1, minWidth: 0 }}>
        <Text numberOfLines={1} style={{ color: C.text, fontSize: 17, fontFamily: FONT.body }}>{e.type}</Text>
        <Text numberOfLines={1} style={{ color: C.muted, fontSize: 13, marginTop: 2 }}>{detail}</Text>
      </View>
      <Text style={{ color: C.muted, fontSize: 15 }}>{state}</Text>
    </Pressable>
  );
}
