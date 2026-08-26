// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useState } from 'react';
import { Pressable, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { CONTENT_MAX, FONT, GUTTER, MOTION, NAV_H, NAV_TOTAL, R, S, SUBNAV_H, glassNav, hairline } from '../theme';
import { ATTENTION_RAIL_ITEMS, CONTROL_LOOP_STAGES, getSubnavItems } from '../lib/nav';

export function GlobalNav({
  C,
  mode,
  toggleTheme,
  active,
  onNavigate,
  session,
  logout,
  onSearchClick,
  badges = {},
  navOpen = false,
  onStagePress,
  onAttentionPress,
  attention = {},
}) {
  const [accountOpen, setAccountOpen] = useState(false);
  const [sheetOpen, setSheetOpen] = useState(false);
  const { width } = useWindowDimensions();
  const compact = width < 1000;
  const subnav = getSubnavItems(session?.role === 'admin');
  const roleInitial = (session?.name || session?.username || 'O')[0].toUpperCase();
  const open = navOpen || sheetOpen || accountOpen;

  useEffect(() => {
    if (typeof document === 'undefined') return undefined;
    document.body.style.overflow = sheetOpen ? 'hidden' : '';
    return () => {
      document.body.style.overflow = '';
    };
  }, [sheetOpen]);

  const go = (id) => {
    onNavigate(id);
    setSheetOpen(false);
  };

  return (
    <>
      <View
        style={{
          position: 'fixed',
          top: 0,
          left: 0,
          right: 0,
          zIndex: 60,
          borderBottomWidth: open && !sheetOpen ? 0 : 1,
          borderColor: C.navBorder,
          ...glassNav(C, open),
        }}
      >
        <View
          style={{
            maxWidth: CONTENT_MAX,
            width: '100%',
            alignSelf: 'center',
            paddingHorizontal: GUTTER,
            height: NAV_H,
            flexDirection: 'row',
            alignItems: 'center',
            gap: S[1],
          }}
        >
          <Pressable onPress={() => go('dashboard')} style={{ flexDirection: 'row', alignItems: 'center', gap: 7 }}>
            <View
              style={{
                width: 28,
                height: 28,
                borderRadius: R.sm,
                backgroundColor: C.accent,
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <Text style={{ color: '#FFFFFF', fontWeight: '800', fontSize: 11, fontFamily: FONT.display }}>R</Text>
            </View>
            <Text style={{ color: C.text, fontWeight: '700', fontSize: 15, letterSpacing: -0.45, fontFamily: FONT.display }}>
              relay
            </Text>
          </Pressable>

          <View style={{ flex: 1 }} />

          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 2 }}>
            <Pressable
              onPress={onSearchClick}
              style={({ hovered }) => ({
                flexDirection: 'row',
                alignItems: 'center',
                gap: 6,
                paddingHorizontal: 10,
                paddingVertical: 6,
                borderRadius: R.sm,
                backgroundColor: hovered ? C.navHover : 'transparent',
                ...MOTION.fast,
              })}
            >
              <Feather name="search" size={14} color={C.text} />
              <Text style={{ color: C.text, fontSize: 12, display: 'none' }}>Search</Text>
              <Text style={{ color: C.muted2, fontSize: 10, fontFamily: FONT.mono, opacity: 0.6 }}>⌘K</Text>
            </Pressable>

            <Pressable
              onPress={toggleTheme}
              accessibilityLabel={mode === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
              style={({ hovered }) => ({
                width: 30,
                height: 30,
                borderRadius: R.sm,
                alignItems: 'center',
                justifyContent: 'center',
                backgroundColor: hovered ? C.navHover : 'transparent',
                ...MOTION.fast,
              })}
            >
              <Feather name={mode === 'dark' ? 'sun' : 'moon'} size={16} color={C.text} />
            </Pressable>

            <AccountButton
              C={C}
              roleInitial={roleInitial}
              open={accountOpen}
              onToggle={() => setAccountOpen((v) => !v)}
              onClose={() => setAccountOpen(false)}
              logout={logout}
              hidden={compact}
            />

            {compact ? (
              <Pressable
                onPress={() => setSheetOpen((v) => !v)}
                accessibilityLabel="Menu"
                style={{
                  width: 30,
                  height: 30,
                  borderRadius: R.sm,
                  alignItems: 'center',
                  justifyContent: 'center',
                }}
              >
                <Feather name="menu" size={17} color={C.text} />
              </Pressable>
            ) : null}
          </View>
        </View>

        <View style={{ borderTopWidth: 1, borderColor: mode === 'dark' ? hairline(C, mode) : C.navBorder }}>
          <View
            style={{
              maxWidth: CONTENT_MAX,
              width: '100%',
              alignSelf: 'center',
              paddingHorizontal: GUTTER,
              flexDirection: 'row',
              alignItems: 'center',
              gap: 4,
              height: SUBNAV_H,
              overflow: 'scroll',
            }}
          >
            {subnav.map((item) => (
              <SubnavTab
                key={item.id}
                C={C}
                label={item.label}
                active={active === item.id}
                badge={badges[item.id] || 0}
                onPress={() => go(item.id)}
              />
            ))}
          </View>
        </View>
      </View>

      {compact && sheetOpen ? (
        <View
          style={{
            position: 'fixed',
            top: NAV_TOTAL,
            left: 0,
            right: 0,
            bottom: 0,
            zIndex: 57,
            backgroundColor: C.navBgOpen,
            backdropFilter: 'blur(20px)',
            WebkitBackdropFilter: 'blur(20px)',
            paddingHorizontal: GUTTER,
            paddingTop: S[3],
            paddingBottom: S[8],
            overflow: 'scroll',
          }}
        >
          <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', letterSpacing: 1.2, marginBottom: S[2] }}>
            CONSOLE
          </Text>
          {subnav.map((item) => (
            <Pressable key={item.id} onPress={() => go(item.id)} style={{ paddingVertical: S[3] }}>
              <Text style={{ color: active === item.id ? C.accent : C.text, fontSize: 21, fontWeight: '600', fontFamily: FONT.display }}>
                {item.label}
                {badges[item.id] ? ` (${badges[item.id]})` : ''}
              </Text>
            </Pressable>
          ))}
          {onStagePress ? (
            <View style={{ borderTopWidth: 1, borderColor: C.line, marginTop: S[4], paddingTop: S[4] }}>
              <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', letterSpacing: 1.2, marginBottom: S[2] }}>
                CONTROL LOOP
              </Text>
              {CONTROL_LOOP_STAGES.map((stage) => (
                <Pressable
                  key={stage.id}
                  onPress={() => {
                    onStagePress(stage.filter);
                    setSheetOpen(false);
                  }}
                  style={{ flexDirection: 'row', alignItems: 'center', gap: S[3], paddingVertical: S[2] }}
                >
                  <Feather name={stage.icon} size={18} color={C.accent} />
                  <Text style={{ color: C.text, fontSize: 17, fontWeight: '500' }}>{stage.label}</Text>
                </Pressable>
              ))}
              {ATTENTION_RAIL_ITEMS.filter((item) => (attention[item.countKey] || 0) > 0).map((item) => (
                <Pressable
                  key={item.id}
                  onPress={() => {
                    onAttentionPress?.(item.target);
                    setSheetOpen(false);
                  }}
                  style={{ flexDirection: 'row', alignItems: 'center', gap: S[3], paddingVertical: S[2] }}
                >
                  <Feather name={item.icon} size={18} color={C.amber} />
                  <Text style={{ color: C.amber, fontSize: 17, fontWeight: '500' }}>
                    {item.label} ({attention[item.countKey]})
                  </Text>
                </Pressable>
              ))}
            </View>
          ) : null}
          <View style={{ borderTopWidth: 1, borderColor: C.line, marginTop: S[4], paddingTop: S[4] }}>
            <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '600', letterSpacing: 1.2, marginBottom: S[2] }}>
              ACCOUNT
            </Text>
            <Text style={{ color: C.text, fontSize: 15, fontWeight: '600' }}>{session?.name || 'Operator'}</Text>
            <Text style={{ color: C.muted, fontSize: 12, marginTop: 2 }}>{session?.role || ''}</Text>
            <Pressable onPress={logout} style={{ marginTop: S[3] }}>
              <Text style={{ color: C.red, fontSize: 14, fontWeight: '600' }}>Sign out</Text>
            </Pressable>
          </View>
        </View>
      ) : null}
    </>
  );
}

function SubnavTab({ C, label, active, badge, onPress }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{
        paddingHorizontal: 12,
        paddingVertical: 10,
        borderBottomWidth: 2,
        borderBottomColor: active ? C.accent : 'transparent',
        flexDirection: 'row',
        alignItems: 'center',
        gap: 6,
        ...MOTION.fast,
      }}
    >
      <Text
        style={{
          color: active ? C.text : hover ? C.text : C.muted,
          fontSize: 14,
          fontWeight: '500',
          whiteSpace: 'nowrap',
        }}
      >
        {label}
      </Text>
      {badge > 0 ? (
        <View style={{ minWidth: 18, height: 18, paddingHorizontal: 5, borderRadius: 9, backgroundColor: C.amberSoft, alignItems: 'center', justifyContent: 'center' }}>
          <Text style={{ color: C.amber, fontSize: 9, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function AccountButton({ C, roleInitial, open, onToggle, onClose, logout, hidden }) {
  if (hidden) return null;
  return (
    <View>
      <Pressable
        onPress={onToggle}
        style={({ hovered }) => ({
          flexDirection: 'row',
          alignItems: 'center',
          gap: 6,
          paddingHorizontal: 8,
          paddingVertical: 4,
          borderRadius: R.sm,
          backgroundColor: hovered ? C.navHover : 'transparent',
          ...MOTION.fast,
        })}
      >
        <View
          style={{
            width: 24,
            height: 24,
            borderRadius: 12,
            backgroundColor: C.panel2,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Text style={{ color: C.text, fontSize: 11, fontWeight: '600' }}>{roleInitial}</Text>
        </View>
        <Feather name="chevron-down" size={14} color={C.muted} />
      </Pressable>
      {open ? (
        <>
          <Pressable
            onPress={onClose}
            style={{ position: 'fixed', top: 0, left: 0, right: 0, bottom: 0, zIndex: 58 }}
          />
          <View
            style={{
              position: 'absolute',
              top: 36,
              right: 0,
              zIndex: 61,
              minWidth: 224,
              padding: 4,
              borderRadius: R.md,
              backgroundColor: C.panel,
              borderWidth: 1,
              borderColor: C.line,
              ...MOTION.fast,
            }}
          >
            <Pressable
              onPress={() => {
                onClose();
                logout();
              }}
              style={({ hovered }) => ({
                paddingHorizontal: 12,
                paddingVertical: 8,
                borderRadius: R.sm,
                backgroundColor: hovered ? C.navHover : 'transparent',
              })}
            >
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
                <Feather name="log-out" size={14} color={C.red} />
                <Text style={{ color: C.red, fontSize: 13, fontWeight: '500' }}>Sign out</Text>
              </View>
            </Pressable>
          </View>
        </>
      ) : null}
    </View>
  );
}
