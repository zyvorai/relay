// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Image, Linking, Pressable, Text, View } from 'react-native';
import { FONT } from '../theme';

const Z_MARK = require('../../assets/zyvor-z-mark.svg');

/** zyvor.dev open orange "Z" — same glyph as Fabric ZyvorMark. */
export function BrandMark({ size = 24, style }) {
  return (
    <Image
      source={Z_MARK}
      accessibilityLabel="Zyvor"
      style={[{ width: size, height: size, resizeMode: 'contain' }, style]}
    />
  );
}

/** Full navbar lockup as on zyvor.dev / Fabric — orange Z + "zyvor". */
export function ZyvorLockup({ size = 24, showWordmark = true, wordmarkColor, style }) {
  return (
    <View style={[{ flexDirection: 'row', alignItems: 'center', gap: 8 }, style]}>
      <BrandMark size={size} />
      {showWordmark ? (
        <Text
          style={{
            color: wordmarkColor || '#f5f5f7',
            fontFamily: FONT.display,
            fontSize: Math.round(size * 0.72),
            fontWeight: '600',
            letterSpacing: -0.3,
            lineHeight: Math.round(size * 0.85),
          }}
        >
          zyvor
        </Text>
      ) : null}
    </View>
  );
}

/** Console brand: zyvor lockup + muted product name (Fabric pattern). */
export function BrandLink({ C, collapsed = false, product = 'Revati', size = 24, onProductPress }) {
  const openZyvor = () => {
    if (typeof window !== 'undefined') window.open('https://zyvor.dev', '_blank', 'noopener,noreferrer');
    else Linking.openURL('https://zyvor.dev');
  };

  if (collapsed) {
    return (
      <Pressable
        onPress={openZyvor}
        accessibilityRole="link"
        accessibilityLabel="zyvor.dev"
        style={({ hovered }) => ({ opacity: hovered ? 0.88 : 1 })}
      >
        <BrandMark size={size} />
      </Pressable>
    );
  }

  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, minWidth: 0, flex: 1 }}>
      <Pressable
        onPress={openZyvor}
        accessibilityRole="link"
        accessibilityLabel="zyvor.dev"
        style={({ hovered }) => ({
          flexDirection: 'row',
          alignItems: 'center',
          gap: 8,
          opacity: hovered ? 0.88 : 1,
          minWidth: 0,
        })}
      >
        <ZyvorLockup size={size} wordmarkColor={C.text} />
      </Pressable>
      {product ? (
        <Pressable
          onPress={onProductPress}
          accessibilityRole={onProductPress ? 'button' : 'text'}
          accessibilityLabel={product}
          style={{ minWidth: 0 }}
        >
          <Text
            style={{
              color: C.muted,
              fontFamily: FONT.display,
              fontSize: 15,
              fontWeight: '500',
              letterSpacing: -0.2,
            }}
            numberOfLines={1}
          >
            {product}
          </Text>
        </Pressable>
      ) : null}
    </View>
  );
}
