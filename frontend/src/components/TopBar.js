// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, NAV_H, glassNav } from '../theme';
import { BrandMark } from './BrandMark';

export function TopBar({ C, mode, toggleTheme, onSearchClick, session, logout, showMobileBrand = false }) {
  const [hoverSearch, setHoverSearch] = useState(false);
  const initial = String(session?.username || session?.email || 'D').charAt(0).toUpperCase();

  return (
    <View
      style={{
        height: NAV_H,
        borderBottomWidth: 1,
        borderColor: C.navBorder,
        paddingHorizontal: showMobileBrand ? 14 : 20,
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        zIndex: 30,
        ...glassNav(C),
      }}
    >
      {showMobileBrand ? (
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginRight: 'auto', minWidth: 0 }}>
          <BrandMark size={24} />
          <Text style={{ color: C.text, fontFamily: FONT.display, fontSize: 14, fontWeight: '600' }} numberOfLines={1}>
            Relay
          </Text>
        </View>
      ) : (
        <View style={{ flex: 1 }} />
      )}

      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginLeft: showMobileBrand ? 0 : 'auto' }}>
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
              width: 240,
              maxWidth: 280,
              height: 32,
              borderRadius: 10,
              borderWidth: 1,
              borderColor: hoverSearch ? C.accent + '66' : C.line,
              backgroundColor: C.panel,
              flexDirection: 'row',
              alignItems: 'center',
              paddingHorizontal: 10,
              gap: 8,
              ...MOTION.fast,
              ...(hoverSearch ? { boxShadow: `0 0 0 3px ${C.accent}18` } : {}),
            }}
          >
            <Feather name="search" size={13} color={C.muted2} />
            <Text style={{ color: C.muted2, fontSize: 13, flex: 1, fontFamily: FONT.body }}>Search…</Text>
            <View
              style={{
                paddingHorizontal: 6,
                paddingVertical: 2,
                borderRadius: 6,
                borderWidth: 1,
                borderColor: C.hairline,
                backgroundColor: C.surface1,
              }}
            >
              <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', fontFamily: FONT.mono }}>⌘K</Text>
            </View>
          </Pressable>
        )}

        <IconBtn C={C} onPress={toggleTheme} title={mode === 'dark' ? 'Light theme' : 'Dark theme'}>
          <Feather name={mode === 'dark' ? 'sun' : 'moon'} size={14} color={mode === 'dark' ? C.amber : C.muted} />
        </IconBtn>

        <Pressable
          onPress={logout}
          title="Sign out"
          accessibilityLabel="Sign out"
          style={{
            width: 28,
            height: 28,
            borderRadius: 14,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundImage: 'linear-gradient(145deg, #ffb340, #ff9f0a)',
            backgroundColor: '#ff9f0a',
          }}
        >
          <Text style={{ color: '#000', fontWeight: '700', fontSize: 11, fontFamily: FONT.display }}>{initial}</Text>
        </Pressable>
      </View>
    </View>
  );
}

function IconBtn({ C, onPress, title, children }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      accessibilityLabel={title}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{
        width: 28,
        height: 28,
        borderRadius: 14,
        borderWidth: 1,
        borderColor: C.line,
        backgroundColor: hover ? C.navHover : C.panel,
        alignItems: 'center',
        justifyContent: 'center',
        ...MOTION.fast,
      }}
    >
      {children}
    </Pressable>
  );
}
