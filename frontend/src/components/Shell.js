// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useCallback, useMemo, useState } from 'react';
import { Pressable, SafeAreaView, Text, View, useWindowDimensions } from 'react-native';
import { NAV_TOTAL } from '../theme';
import { useApp } from '../state/AppContext';
import { useKeyboardShortcut } from '../hooks/useKeyboardShortcut';
import { useResizableRail } from '../hooks/useResizableRail';
import { getCommandPaletteItems } from '../lib/nav';
import { ConfirmDialog, Toast } from './UI';
import { GlobalNav } from './GlobalNav';
import { ConsoleRail, MobileRailStrip } from './ConsoleRail';
import { CommandPalette } from './CommandPalette';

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
    goEvents,
    eventFilter,
    selectedEvent,
  } = useApp();
  const wide = width >= 1000;
  const [paletteOpen, setPaletteOpen] = useState(false);
  const rail = useResizableRail({ storageKey: 'relay-rail' });
  const active = screen === 'event-detail' ? 'events' : screen;

  const go = useCallback(
    (id) => {
      setScreen(id);
    },
    [setScreen],
  );

  const onStagePress = useCallback(
    (filter) => {
      goEvents(filter);
      setScreen('events');
    },
    [goEvents, setScreen],
  );

  const onAttentionPress = useCallback(
    (target) => {
      if (target === 'dlq') setScreen('dlq');
      else {
        goEvents('attention');
        setScreen('events');
      }
    },
    [goEvents, setScreen],
  );

  useKeyboardShortcut({ key: 'k', ctrlOrMeta: true, handler: () => setPaletteOpen(true) });
  useKeyboardShortcut({ key: '[', ctrlOrMeta: false, handler: () => rail.setCollapsed(true) });
  useKeyboardShortcut({ key: ']', ctrlOrMeta: false, handler: () => rail.setCollapsed(false) });

  const paletteItems = useMemo(
    () => getCommandPaletteItems({ isAdmin, go, goEvents }),
    [isAdmin, go, goEvents],
  );

  const badges = {
    events: attention.total,
    dlq: attention.dlq,
  };

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: C.bg }}>
      <GlobalNav
        C={C}
        mode={mode}
        toggleTheme={toggleTheme}
        active={active}
        onNavigate={go}
        session={session}
        logout={logout}
        onSearchClick={() => setPaletteOpen(true)}
        badges={badges}
        onStagePress={onStagePress}
        onAttentionPress={onAttentionPress}
        attention={attention}
      />

      <View style={{ flex: 1, paddingTop: NAV_TOTAL, flexDirection: wide ? 'row' : 'column', minHeight: 0 }}>
        {!wide ? (
          <MobileRailStrip
            C={C}
            eventFilter={eventFilter}
            selectedEventState={selectedEvent?.event?.state}
            onStagePress={onStagePress}
            onAttentionPress={onAttentionPress}
            attention={attention}
          />
        ) : null}

        <ConsoleRail
          C={C}
          mode={mode}
          rail={rail}
          session={session}
          eventFilter={eventFilter}
          selectedEventState={selectedEvent?.event?.state}
          onStagePress={onStagePress}
          onAttentionPress={onAttentionPress}
          attention={attention}
          ready={ready}
          live={live}
          wide={wide}
        />

        <View style={{ flex: 1, minWidth: 0, minHeight: 0 }}>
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
          <View style={{ flex: 1 }}>{children}</View>
        </View>
      </View>

      <Toast toasts={toasts} />
      <ConfirmDialog dialog={confirmDialog} onConfirm={() => resolveConfirm(true)} onCancel={() => resolveConfirm(false)} />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} items={paletteItems} />
    </SafeAreaView>
  );
}
