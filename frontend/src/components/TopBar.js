// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, NAV_H, glassNav } from '../theme';
import { BrandLink } from './BrandMark';

export function TopBar({ C, mode, toggleTheme, onSearchClick, session, logout, health, showMobileBrand = false, onBrandProductPress }) {
  const [hoverSearch, setHoverSearch] = useState(false);
  const username = session?.username || session?.email || '';

  return (
    <View
      style={{
        height: NAV_H,
        borderBottomWidth: 1,
        borderColor: C.navBorder,
        paddingHorizontal: 20,
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        zIndex: 30,
        ...glassNav(C),
      }}
    >
      <BrandLink C={C} size={24} product="Relay" onProductPress={onBrandProductPress} />

      <View style={{ flex: 1 }} />

      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
        {showMobileBrand ? (
          <IconBtn C={C} onPress={onSearchClick} title="Search">
            <Feather name="search" size={14} color={C.muted} />
          </IconBtn>
        ) : (
          <Pressable
            onPress={onSearchClick}
            onHoverIn={() => setHoverSearch(true)}
            onHoverOut={() => setHoverSearch(false)}
            accessibilityLabel="Open search"
            style={{
              height: 32,
              borderRadius: 8,
              borderWidth: 1,
              borderColor: hoverSearch ? C.lineStrong : C.hairline,
              backgroundColor: 'transparent',
              flexDirection: 'row',
              alignItems: 'center',
              paddingHorizontal: 10,
              gap: 6,
              ...MOTION.fast,
            }}
          >
            <Feather name="search" size={13} color={C.muted} />
            <Text style={{ color: C.muted, fontSize: 13, fontFamily: FONT.body }}>Search</Text>
            <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', fontFamily: FONT.mono, marginLeft: 4 }}>⌘K</Text>
          </Pressable>
        )}

        <IconBtn C={C} onPress={toggleTheme} title={mode === 'dark' ? 'Light theme' : 'Dark theme'}>
          <Feather name={mode === 'dark' ? 'sun' : 'moon'} size={14} color={C.muted} />
        </IconBtn>

        {health ? (
          <View
            accessibilityRole="text"
            accessibilityLabel={`System status: ${health.label}. ${health.detail}`}
            style={{ flexDirection: 'row', alignItems: 'center', gap: 6, paddingHorizontal: 8, height: 28, borderRadius: 14, borderWidth: 1, borderColor: C.line }}
          >
            <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: C[health.tone] || C.muted }} />
            {!showMobileBrand ? <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }}>{health.label}</Text> : null}
          </View>
        ) : null}

        {username && !showMobileBrand ? (
          <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }} numberOfLines={1}>
            {username}
          </Text>
        ) : null}

        <IconBtn C={C} onPress={logout} title="Sign out">
          <Feather name="log-out" size={14} color={C.muted} />
        </IconBtn>
      </View>
    </View>
  );
}

function IconBtn({ C, onPress, title, children }) {
  return (
    <Pressable
      onPress={onPress}
      title={title}
      accessibilityLabel={title}
      style={({ hovered }) => ({
        width: 32,
        height: 32,
        borderRadius: 8,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: hovered ? C.navHover : 'transparent',
        ...MOTION.fast,
      })}
    >
      {children}
    </Pressable>
  );
}
