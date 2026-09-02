// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, NAV_H, glassNav } from '../theme';

export function TopBar({ C, mode, toggleTheme, onSearchClick, session, logout }) {
  const [hoverSearch, setHoverSearch] = useState(false);
  const initial = String(session?.username || session?.email || 'D').charAt(0).toUpperCase();

  return (
    <View
      style={{
        height: NAV_H,
        borderBottomWidth: 1,
        borderColor: C.navBorder,
        paddingHorizontal: 20,
        flexDirection: 'row',
        alignItems: 'center',
        gap: 12,
        zIndex: 30,
        ...glassNav(C),
      }}
    >
      <Text style={{ color: C.text, fontWeight: '600', fontSize: 15, fontFamily: FONT.display, marginRight: 8 }}>Relay</Text>
      <Pressable
        onPress={onSearchClick}
        onHoverIn={() => setHoverSearch(true)}
        onHoverOut={() => setHoverSearch(false)}
        style={{
          flex: 1,
          maxWidth: 560,
          height: 40,
          borderRadius: 980,
          borderWidth: 1,
          borderColor: hoverSearch ? C.accent + '55' : 'transparent',
          backgroundColor: C.surface1,
          flexDirection: 'row',
          alignItems: 'center',
          paddingHorizontal: 12,
          gap: 8,
          ...MOTION.fast,
        }}
      >
        <Feather name="search" size={16} color={C.muted2} />
        <Text style={{ color: C.muted2, fontSize: 13, flex: 1, fontFamily: FONT.body }}>
          Search events, correlation IDs, providers…
        </Text>
        <View
          style={{
            paddingHorizontal: 8,
            paddingVertical: 3,
            borderRadius: 6,
            borderWidth: 1,
            borderColor: C.hairline,
            backgroundColor: C.surface2,
          }}
        >
          <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', fontFamily: FONT.mono }}>⌘K</Text>
        </View>
      </Pressable>

      <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginLeft: 'auto' }}>
        <IconBtn C={C} onPress={toggleTheme} title="Theme">
          <Feather name={mode === 'dark' ? 'moon' : 'sun'} size={16} color={mode === 'dark' ? C.accent : C.amber} />
        </IconBtn>
        <IconBtn C={C} onPress={onSearchClick} title="Notifications">
          <Feather name="bell" size={16} color={C.muted} />
        </IconBtn>
        <Pressable
          onPress={logout}
          title="Sign out"
          style={{
            width: 40,
            height: 40,
            borderRadius: 12,
            borderWidth: 1,
            borderColor: C.line,
            backgroundColor: C.surface1,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Text style={{ color: C.text, fontWeight: '700', fontSize: 13, fontFamily: FONT.mono }}>{initial}</Text>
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
        width: 40,
        height: 40,
        borderRadius: 12,
        borderWidth: 1,
        borderColor: C.line,
        backgroundColor: hover ? C.navHover : C.surface1,
        alignItems: 'center',
        justifyContent: 'center',
        ...MOTION.fast,
      }}
    >
      {children}
    </Pressable>
  );
}

export function SubnavTabs({ C, items, active, onNavigate, badges = {} }) {
  return (
    <View
      style={{
        height: 44,
        borderBottomWidth: 1,
        borderColor: C.navBorder,
        paddingHorizontal: 32,
        flexDirection: 'row',
        alignItems: 'flex-end',
        gap: 4,
        backgroundColor: 'transparent',
      }}
    >
      {items.map((item) => {
        const isActive = active === item.id || (active === 'event-detail' && item.id === 'events');
        const badge = badges[item.id];
        return (
          <Pressable
            key={item.id}
            onPress={() => onNavigate(item.id)}
            style={{
              paddingHorizontal: 14,
              paddingVertical: 10,
              borderBottomWidth: 2,
              borderBottomColor: isActive ? C.accent : 'transparent',
              flexDirection: 'row',
              alignItems: 'center',
              gap: 6,
            }}
          >
            <Text
              style={{
                color: isActive ? C.text : C.muted,
                fontSize: 13,
                fontWeight: isActive ? '600' : '500',
                fontFamily: FONT.body,
              }}
            >
              {item.label}
            </Text>
            {badge > 0 ? (
              <Text style={{ color: isActive ? C.accent : C.muted2, fontSize: 11, fontWeight: '700' }}>{badge}</Text>
            ) : null}
          </Pressable>
        );
      })}
    </View>
  );
}
