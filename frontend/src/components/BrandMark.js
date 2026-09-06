// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Linking, Pressable, Text, View } from 'react-native';
import { FONT } from '../theme';

/** Zyvor Z mark — bright brand tile on terminal black. */
export function BrandMark({ size = 28, style }) {
  return (
    <View
      accessibilityLabel="Zyvor"
      style={[
        {
          width: size,
          height: size,
          borderRadius: Math.round(size * 0.22),
          alignItems: 'center',
          justifyContent: 'center',
          backgroundColor: '#ff9f0a',
          backgroundImage: 'linear-gradient(145deg, #ffb340, #ff9f0a)',
          boxShadow: '0 0 14px rgba(255,159,10,0.35)',
        },
        style,
      ]}
    >
      <Text
        style={{
          color: '#000',
          fontWeight: '800',
          fontSize: Math.round(size * 0.48),
          fontFamily: FONT.display,
          lineHeight: Math.round(size * 0.52),
        }}
      >
        Z
      </Text>
    </View>
  );
}

export function BrandLink({ C, collapsed = false, product = 'Relay', size = 28 }) {
  const open = () => {
    if (typeof window !== 'undefined') window.open('https://zyvor.dev', '_blank', 'noopener,noreferrer');
    else Linking.openURL('https://zyvor.dev');
  };

  return (
    <Pressable
      onPress={open}
      accessibilityRole="link"
      accessibilityLabel={`${product} by Zyvor`}
      style={({ hovered }) => ({
        flexDirection: collapsed ? 'column' : 'row',
        alignItems: 'center',
        gap: collapsed ? 0 : 10,
        minWidth: 0,
        opacity: hovered ? 0.88 : 1,
        flex: collapsed ? undefined : 1,
      })}
    >
      <BrandMark size={size} />
      {!collapsed ? (
        <View style={{ flex: 1, minWidth: 0 }}>
          <Text style={{ color: C.muted, fontFamily: FONT.display, fontSize: 14, fontWeight: '600', letterSpacing: -0.2 }}>
            {product}
          </Text>
          <Text style={{ color: C.muted2, fontFamily: FONT.mono, fontSize: 11, marginTop: 1 }}>by zyvor</Text>
        </View>
      ) : null}
    </Pressable>
  );
}
