// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { Pressable, SafeAreaView, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, SHADOW, glassNav } from '../theme';
import { useApp } from '../state/AppContext';
import { ConfirmDialog, Dot, Toast } from './UI';

const baseNav = [
  ['dashboard', 'Overview'],
  ['events', 'Events'],
  ['dlq', 'DLQ'],
  ['policies', 'Policies'],
  ['providers', 'Providers'],
  ['simulator', 'Simulator'],
];

export function Shell({ children }) {
  const { width } = useWindowDimensions();
  const {
    C,
    mode,
    toggleTheme,
    screen,
    setScreen,
    session,
    logout,
    error,
    setError,
    toasts,
    confirmDialog,
    resolveConfirm,
    ready,
    live,
    attention,
    isAdmin,
  } = useApp();
  const wide = width >= 900;
  const [menuOpen, setMenuOpen] = useState(false);
  const active = screen === 'event-detail' ? 'events' : screen;
  const nav = isAdmin ? [...baseNav, ['onboarding', 'Onboarding']] : baseNav;
  const health =
    ready?.status === 'ready'
      ? { label: 'SYSTEM READY', tone: 'green' }
      : ready?.status === 'unready'
        ? { label: 'STORE DEGRADED', tone: 'amber' }
        : { label: 'REACHING…', tone: 'blue' };
  const liveLabel = live === 'live' ? 'LIVE' : live === 'poll' ? 'POLL' : live === 'connecting' ? '…' : 'IDLE';

  const go = (id) => {
    setScreen(id);
    setMenuOpen(false);
  };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: C.bg }}>
      <View
        style={{
          height: 52,
          position: 'fixed',
          top: 0,
          left: 0,
          right: 0,
          zIndex: 20,
          borderBottomWidth: 1,
          borderColor: C.line,
          flexDirection: 'row',
          alignItems: 'center',
          paddingHorizontal: wide ? S[6] : S[4],
          gap: S[5],
          ...glassNav(C),
          ...SHADOW.e1,
        }}
      >
        <Brand C={C} onPress={() => go('dashboard')} />
        {wide ? (
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[1], flex: 1 }}>
            {nav.map(([id, label]) => (
              <NavLink
                key={id}
                C={C}
                active={active === id}
                label={label}
                badge={id === 'events' ? attention.total : id === 'dlq' ? attention.dlq : 0}
                onPress={() => go(id)}
              />
            ))}
          </View>
        ) : (
          <View style={{ flex: 1 }} />
        )}
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[4] - 2 }}>
          {wide ? (
            <>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[1] + 2 }}>
                <Dot tone={live === 'live' ? 'green' : live === 'poll' ? 'blue' : 'muted'} size={6} pulse={live === 'live'} label={`Live status: ${liveLabel}`} />
                <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '800' }}>{liveLabel}</Text>
              </View>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] }}>
                <Dot tone={health.tone} label={`System health: ${health.label}`} />
                <Text style={{ color: C.muted, fontSize: 10, fontWeight: '800' }}>{health.label}</Text>
              </View>
            </>
          ) : null}
          <ThemeToggle C={C} mode={mode} onPress={toggleTheme} />
          {wide ? (
            <AccountMenu C={C} session={session} logout={logout} />
          ) : (
            <HamburgerButton C={C} open={menuOpen} onPress={() => setMenuOpen((v) => !v)} />
          )}
        </View>
      </View>

      <View style={{ flex: 1, paddingTop: 52 }}>
      {!wide && menuOpen ? (
        <View style={{ borderBottomWidth: 1, borderColor: C.line, backgroundColor: C.panel, paddingVertical: S[2] }}>
          {nav.map(([id, label]) => (
            <MobileNavRow
              key={id}
              C={C}
              active={active === id}
              label={label}
              badge={id === 'events' ? attention.total : id === 'dlq' ? attention.dlq : 0}
              onPress={() => go(id)}
            />
          ))}
          <View style={{ borderTopWidth: 1, borderColor: C.line, marginTop: S[2], paddingTop: S[3], paddingHorizontal: S[4] }}>
            <Text style={{ color: C.text, fontSize: 12, fontWeight: '800' }}>{session?.name || 'Operator'}</Text>
            <Text style={{ color: C.muted2, fontSize: 10, marginTop: 2 }}>{session?.role || ''}</Text>
            <Pressable onPress={logout}>
              <Text style={{ color: C.muted, fontSize: 11, fontWeight: '700', marginTop: S[2] }}>Sign out →</Text>
            </Pressable>
          </View>
        </View>
      ) : null}

      {error ? (
        <Pressable
          onPress={() => setError('')}
          style={{
            backgroundColor: C.redSoft,
            paddingHorizontal: S[4] + 2,
            paddingVertical: S[2] + 1,
            borderBottomWidth: 1,
            borderColor: C.red + '44',
            ...MOTION.fast,
          }}
        >
          <Text style={{ color: C.red, fontSize: 11, fontWeight: '700' }}>{error} · tap to dismiss</Text>
        </Pressable>
      ) : null}

      <View style={{ flex: 1 }}>{children}</View>
      </View>
      <Toast toasts={toasts} />
      <ConfirmDialog dialog={confirmDialog} onConfirm={() => resolveConfirm(true)} onCancel={() => resolveConfirm(false)} />
    </SafeAreaView>
  );
}

function Brand({ C, onPress }) {
  return (
    <Pressable onPress={onPress} style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] + 1 }}>
      <View
        style={{
          width: 32,
          height: 32,
          borderRadius: R.sm + 2,
          backgroundColor: C.accent,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Text style={{ color: '#FFFFFF', fontWeight: '800', fontSize: 14, fontFamily: FONT.display }}>R</Text>
      </View>
      <Text style={{ color: C.text, fontSize: 14, fontWeight: '800', letterSpacing: 0.1, fontFamily: FONT.display }}>
        ZYVOR RELAY
      </Text>
    </Pressable>
  );
}

function NavLink({ C, active, label, badge, onPress }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{
        paddingHorizontal: S[3] + 2,
        paddingVertical: S[2],
        borderRadius: R.pill,
        backgroundColor: active ? C.accentTint : hover ? C.panel2 : 'transparent',
        flexDirection: 'row',
        alignItems: 'center',
        gap: S[1] + 2,
        ...MOTION.fast,
      }}
    >
      <Text style={{ color: active ? C.accent : C.muted, fontSize: 13, fontWeight: '600', letterSpacing: -0.2 }}>{label}</Text>
      {badge > 0 ? (
        <View style={{ minWidth: 18, height: 18, paddingHorizontal: 5, borderRadius: 9, backgroundColor: C.amberSoft, alignItems: 'center', justifyContent: 'center' }}>
          <Text style={{ color: C.amber, fontSize: 9, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function MobileNavRow({ C, active, label, badge, onPress }) {
  return (
    <Pressable onPress={onPress} style={{ paddingHorizontal: S[4], paddingVertical: S[3], flexDirection: 'row', alignItems: 'center', gap: S[2] }}>
      <Text style={{ color: active ? C.accent : C.text, fontSize: 14, fontWeight: active ? '700' : '500', flex: 1 }}>{label}</Text>
      {badge > 0 ? (
        <View style={{ minWidth: 20, height: 20, paddingHorizontal: 6, borderRadius: 10, backgroundColor: C.amberSoft, alignItems: 'center', justifyContent: 'center' }}>
          <Text style={{ color: C.amber, fontSize: 10, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function ThemeToggle({ C, mode, onPress }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityRole="button"
      accessibilityLabel={mode === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'}
      style={{
        width: 34,
        height: 34,
        borderRadius: R.pill,
        alignItems: 'center',
        justifyContent: 'center',
        backgroundColor: hover ? C.panel2 : 'transparent',
        borderWidth: 1,
        borderColor: C.line,
        ...MOTION.fast,
      }}
    >
      <Feather name={mode === 'dark' ? 'moon' : 'sun'} size={16} color={C.text} />
    </Pressable>
  );
}

function AccountMenu({ C, session, logout }) {
  const [open, setOpen] = useState(false);
  return (
    <View>
      <Pressable
        onPress={() => setOpen((v) => !v)}
        accessibilityRole="button"
        accessibilityLabel={`Account menu for ${session?.name || 'Operator'}`}
        accessibilityState={{ expanded: open }}
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          gap: S[2],
          paddingHorizontal: S[2] + 2,
          paddingVertical: S[1] + 2,
          borderRadius: R.pill,
          borderWidth: 1,
          borderColor: C.line,
        }}
      >
        <View style={{ width: 22, height: 22, borderRadius: 11, backgroundColor: C.panel3, alignItems: 'center', justifyContent: 'center' }}>
          <Text style={{ color: C.muted, fontSize: 10, fontWeight: '800' }}>{(session?.name || 'O')[0]}</Text>
        </View>
        <Text style={{ color: C.text, fontSize: 12, fontWeight: '700' }}>{session?.name || 'Operator'}</Text>
      </Pressable>
      {open ? (
        <View
          style={{
            position: 'absolute',
            top: 42,
            right: 0,
            minWidth: 160,
            backgroundColor: C.panel,
            borderWidth: 1,
            borderColor: C.line,
            borderRadius: R.md,
            padding: S[2] + 2,
            ...SHADOW.e2,
          }}
        >
          <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 0.5 }}>{(session?.role || '').toUpperCase()}</Text>
          <Pressable onPress={logout} style={{ marginTop: S[2] }}>
            <Text style={{ color: C.text, fontSize: 12, fontWeight: '700' }}>Sign out →</Text>
          </Pressable>
        </View>
      ) : null}
    </View>
  );
}

function HamburgerButton({ C, open, onPress }) {
  return (
    <Pressable
      onPress={onPress}
      accessibilityRole="button"
      accessibilityLabel={open ? 'Close menu' : 'Open menu'}
      accessibilityState={{ expanded: open }}
      style={{ width: 34, height: 34, alignItems: 'center', justifyContent: 'center', gap: 4 }}
    >
      {[0, 1, 2].map((i) => (
        <View
          key={i}
          style={{
            width: 18,
            height: 2,
            borderRadius: 1,
            backgroundColor: C.text,
            transform:
              open && i === 0
                ? [{ translateY: 6 }, { rotate: '45deg' }]
                : open && i === 2
                  ? [{ translateY: -6 }, { rotate: '-45deg' }]
                  : [],
            opacity: open && i === 1 ? 0 : 1,
          }}
        />
      ))}
    </Pressable>
  );
}
