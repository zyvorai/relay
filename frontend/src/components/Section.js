// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';

/**
 * A plain row that opens to show its details. The contents are built on first open and then only
 * hidden, so what was typed (or a secret shown once) survives closing the row.
 */
export function Section({ title, sub, right, first = false, forceOpen = false, children }) {
  const { C } = useApp();
  const [open, setOpen] = useState(false);
  const [opened, setOpened] = useState(false);
  const shown = open || forceOpen;
  return (
    <View style={{ borderTopWidth: first ? 0 : 1, borderTopColor: C.line }}>
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[4] }}>
        <Pressable
          onPress={() => {
            setOpened(true);
            setOpen(!shown);
          }}
          accessibilityRole="button"
          accessibilityLabel={title}
          aria-expanded={shown}
          style={({ hovered }) => ({ flex: 1, minWidth: 0, flexDirection: 'row', alignItems: 'center', gap: S[3], paddingVertical: S[4], opacity: hovered ? 0.7 : 1 })}
        >
          <Feather name={shown ? 'chevron-down' : 'chevron-right'} size={16} color={C.muted} />
          <View style={{ flex: 1, minWidth: 0 }}>
            <Text numberOfLines={1} style={{ color: C.text, fontSize: 17, fontFamily: FONT.body }}>{title}</Text>
            {sub ? <Text numberOfLines={shown ? undefined : 1} style={{ color: C.muted, fontSize: 13, lineHeight: 19, marginTop: 2 }}>{sub}</Text> : null}
          </View>
        </Pressable>
        {right}
      </View>
      {shown || opened ? <View style={{ display: shown ? 'flex' : 'none', paddingLeft: S[5] + 8, paddingBottom: S[5] }}>{children}</View> : null}
    </View>
  );
}
