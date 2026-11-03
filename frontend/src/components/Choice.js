// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Pressable, Text } from 'react-native';
import { FONT } from '../theme';
import { useApp } from '../state/AppContext';

// One selectable option in a radio group (role, expiry, approval tier).
export function Choice({ label, checked, onPress, help }) {
  const { C } = useApp();
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="radio"
      accessibilityState={{ checked }}
      accessibilityLabel={label}
      accessibilityHint={help}
      style={{
        paddingHorizontal: 14,
        height: 36,
        borderRadius: 18,
        borderWidth: 1,
        borderColor: checked ? C.accent : C.line,
        backgroundColor: checked ? C.accentTint : 'transparent',
        justifyContent: 'center',
      }}
    >
      <Text style={{ color: checked ? C.accent : C.text, fontSize: 13, fontWeight: checked ? '600' : '400', fontFamily: FONT.body }}>{label}</Text>
    </Pressable>
  );
}
