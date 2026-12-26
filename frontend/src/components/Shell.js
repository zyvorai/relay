// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Pressable, SafeAreaView, Text, View, useWindowDimensions } from 'react-native';
import { useApp } from '../state/AppContext';
import { useKeyboardShortcut } from '../hooks/useKeyboardShortcut';
import { getCommandPaletteItems } from '../lib/nav';
import { ConfirmDialog, Toast } from './UI';
import { TopBar } from './TopBar';
import { CommandPalette } from './CommandPalette';
import { FONT } from '../theme';
import { restartAnimation } from '../utils/motion';
import { healthStatus } from '../utils/reliability.mjs';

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
    refresh,
    live,
    attention,
    isAdmin,
    isSuperAdmin,
    goEvents,
  } = useApp();
  const wide = width >= 1360;
  const [paletteOpen, setPaletteOpen] = useState(false);
  const active = screen === 'event-detail' ? 'events' : screen;
  const pageRef = useRef(null);
  const firstScreen = useRef(true);
  useEffect(() => {
    if (firstScreen.current) {
      firstScreen.current = false;
      return;
    }
    restartAnimation(pageRef.current);
  }, [screen]);

  const go = useCallback(
    (id) => {
      setScreen(id);
    },
    [setScreen],
  );

  useKeyboardShortcut({ key: 'k', ctrlOrMeta: true, handler: () => setPaletteOpen(true) });

  const paletteItems = useMemo(
    () => getCommandPaletteItems({ isAdmin, isSuperAdmin, go, goEvents, toggleTheme, refresh }),
    [isAdmin, isSuperAdmin, go, goEvents, toggleTheme, refresh],
  );

  const badges = {
    events: attention.total,
    dlq: attention.dlq,
  };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: C.bg, position: 'relative' }}>
      <View style={{ flex: 1, minHeight: 0, position: 'relative', zIndex: 10 }}>
        <View style={{ flex: 1, minWidth: 0, minHeight: 0, flexDirection: 'column' }}>
          <TopBar
            C={C}
            mode={mode}
            toggleTheme={toggleTheme}
            onSearchClick={() => setPaletteOpen(true)}
            session={session}
            logout={logout}
            health={healthStatus(ready, live)}
            active={active}
            onNavigate={go}
            badges={badges}
            isAdmin={isAdmin}
            isSuperAdmin={isSuperAdmin}
            wide={wide}
          />

          {error ? (
            <Pressable
              onPress={() => setError('')}
              style={{
                backgroundColor: C.redSoft,
                paddingHorizontal: 18,
                paddingVertical: 9,
                borderBottomWidth: 1,
                borderColor: C.red + '44',
              }}
            >
              <Text style={{ color: C.red, fontSize: 11, fontWeight: '700' }}>{error} · tap to dismiss</Text>
            </Pressable>
          ) : null}

          <View ref={pageRef} style={{ flex: 1, minHeight: 0 }}>{children}</View>
          <Text
            style={{
              textAlign: 'center',
              color: C.muted2,
              fontSize: 10,
              paddingVertical: 12,
              fontFamily: FONT.body,
            }}
          >
            Revati ·{' '}
            <Text
              accessibilityRole="link"
              onPress={() => typeof window !== 'undefined' && window.open('https://zyvor.dev', '_blank', 'noopener')}
              style={{ color: C.accent }}
            >
              zyvor.dev
            </Text>
          </Text>
        </View>
      </View>

      <Toast toasts={toasts} />
      <ConfirmDialog dialog={confirmDialog} onConfirm={() => resolveConfirm(true)} onCancel={() => resolveConfirm(false)} />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} items={paletteItems} />
    </SafeAreaView>
  );
}
