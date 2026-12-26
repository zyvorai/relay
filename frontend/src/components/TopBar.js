// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Pressable, ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, NAV_H, glassNav } from '../theme';
import { BrandLink } from './BrandMark';
import { getSubnavItems } from '../lib/nav';

/**
 * Top navigation: brand, screens and account actions in one bar. The screens sit on
 * their own row under it.
 */
export function TopBar({ C, mode, toggleTheme, onSearchClick, session, logout, health, active, onNavigate, badges = {}, isAdmin, isSuperAdmin, wide }) {
  const username = session?.username || session?.email || '';
  const links = getSubnavItems(isAdmin, isSuperAdmin).map((item) => (
    <NavLink key={item.id} C={C} label={item.label} active={active === item.id} badge={badges[item.id]} onPress={() => onNavigate(item.id)} />
  ));
  // A centred row that wraps; on phones it scrolls sideways instead.
  const phone = useWindowDimensions().width < 760;
  const nav = !phone ? (
    <View accessibilityRole="navigation" accessibilityLabel="Primary" style={{ flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'center', gap: 8, paddingHorizontal: 12, paddingVertical: 6 }}>
      {links}
    </View>
  ) : (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      accessibilityRole="navigation"
      accessibilityLabel="Primary"
      style={{ flexGrow: 0, maxHeight: 44 }}
      contentContainerStyle={{ alignItems: 'center', gap: 2, paddingHorizontal: 12, paddingVertical: 6 }}
    >
      {links}
    </ScrollView>
  );

  return (
    <View style={{ borderBottomWidth: 1, borderColor: C.navBorder, zIndex: 30, ...glassNav(C) }}>
      <View style={{ height: NAV_H, paddingHorizontal: wide ? 20 : 12, flexDirection: 'row', alignItems: 'center', gap: 12 }}>
        <BrandLink C={C} size={24} product="Revati" />
        <View style={{ flex: 1 }} />
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
          <IconBtn C={C} onPress={onSearchClick} title="Open search">
            <Feather name="search" size={15} color={C.muted} />
          </IconBtn>
          <IconBtn C={C} onPress={toggleTheme} title={mode === 'dark' ? 'Light theme' : 'Dark theme'}>
            <Feather name={mode === 'dark' ? 'sun' : 'moon'} size={15} color={C.muted} />
          </IconBtn>
          {health ? (
            <View
              accessibilityRole="text"
              accessibilityLabel={`System status: ${health.label}. ${health.detail}`}
              title={`${health.label}. ${health.detail}`}
              style={{ width: 20, height: 28, alignItems: 'center', justifyContent: 'center' }}
            >
              <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: C[health.tone] || C.muted }} />
            </View>
          ) : null}
          {username && wide ? (
            <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }} numberOfLines={1}>
              {username}
            </Text>
          ) : null}
          <IconBtn C={C} onPress={logout} title="Sign out">
            <Feather name="log-out" size={15} color={C.muted} />
          </IconBtn>
        </View>
      </View>
      {nav}
    </View>
  );
}

function NavLink({ C, label, active, badge, onPress }) {
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="link"
      accessibilityLabel={label}
      aria-current={active ? 'page' : undefined}
      style={({ hovered }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        gap: 4,
        height: 30,
        paddingHorizontal: 9,
        borderRadius: 15,
        backgroundColor: active ? C.accentTint : hovered ? C.navHover : 'transparent',
        ...MOTION.fast,
      })}
    >
      <Text style={{ color: active ? C.accent : C.text, fontSize: 13, fontWeight: active ? '600' : '400', fontFamily: FONT.body }}>{label}</Text>
      {badge > 0 ? <Text style={{ color: C.accent, fontSize: 10, fontWeight: '700' }}>{badge}</Text> : null}
    </Pressable>
  );
}

function IconBtn({ C, onPress, title, children }) {
  return (
    <Pressable
      onPress={onPress}
      title={title}
      accessibilityRole="button"
      accessibilityLabel={title}
      style={({ hovered }) => ({
        width: 32,
        height: 32,
        borderRadius: 16,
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
