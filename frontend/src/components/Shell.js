// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useCallback, useMemo, useState } from 'react';
import { Pressable, SafeAreaView, Text, View, useWindowDimensions } from 'react-native';
import { useApp } from '../state/AppContext';
import { useKeyboardShortcut } from '../hooks/useKeyboardShortcut';
import { getCommandPaletteItems, getSubnavItems } from '../lib/nav';
import { ConfirmDialog, Toast } from './UI';
import { Sidebar, MobileNavStrip, useSidebarCollapse } from './Sidebar';
import { TopBar, SubnavTabs } from './TopBar';
import { CommandPalette } from './CommandPalette';
import { dashboardRingsFromData } from './dashboard/ControlLoopRings';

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
    dashboard,
  } = useApp();
  const wide = width >= 1000;
  const [paletteOpen, setPaletteOpen] = useState(false);
  const { collapsed, setCollapsed, collapse, expand } = useSidebarCollapse();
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
  useKeyboardShortcut({ key: '[', ctrlOrMeta: false, handler: collapse });
  useKeyboardShortcut({ key: ']', ctrlOrMeta: false, handler: expand });

  const paletteItems = useMemo(
    () => getCommandPaletteItems({ isAdmin, go, goEvents }),
    [isAdmin, go, goEvents],
  );

  const badges = {
    events: attention.total,
    dlq: attention.dlq,
  };

  const stageValues = useMemo(() => {
    const rings = dashboard ? dashboardRingsFromData(dashboard, C) : [];
    const map = {};
    rings.forEach((r) => {
      map[r.id] = r.value;
    });
    return map;
  }, [dashboard, C]);

  const subnavItems = useMemo(() => getSubnavItems(isAdmin), [isAdmin]);

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: C.bg, position: 'relative' }}>
      {mode === 'dark' && typeof document !== 'undefined' ? (
        <>
          <View pointerEvents="none" style={{ position: 'fixed', inset: 0, zIndex: 0 }} className="aurora-bg" />
          <View pointerEvents="none" style={{ position: 'fixed', inset: 0, zIndex: 0 }} className="grain-overlay" />
        </>
      ) : null}

      <View style={{ flex: 1, flexDirection: 'row', minHeight: 0, position: 'relative', zIndex: 10 }}>
        <Sidebar
          C={C}
          mode={mode}
          active={active}
          onNavigate={go}
          session={session}
          badges={badges}
          stageValues={stageValues}
          onStagePress={onStagePress}
          onAttentionPress={onAttentionPress}
          attention={attention}
          ready={ready}
          live={live}
          wide={wide}
          isAdmin={isAdmin}
          collapsed={collapsed}
          onCollapsedChange={setCollapsed}
        />

        <View style={{ flex: 1, minWidth: 0, minHeight: 0, flexDirection: 'column' }}>
          <TopBar
            C={C}
            mode={mode}
            toggleTheme={toggleTheme}
            onSearchClick={() => setPaletteOpen(true)}
            session={session}
            logout={logout}
          />

          {!wide ? (
            <MobileNavStrip C={C} active={active} onNavigate={go} badges={badges} isAdmin={isAdmin} />
          ) : (
            <SubnavTabs C={C} items={subnavItems} active={active} onNavigate={go} badges={badges} />
          )}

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

          <View style={{ flex: 1, minHeight: 0 }}>{children}</View>
        </View>
      </View>

      <Toast toasts={toasts} />
      <ConfirmDialog dialog={confirmDialog} onConfirm={() => resolveConfirm(true)} onCancel={() => resolveConfirm(false)} />
      <CommandPalette open={paletteOpen} onClose={() => setPaletteOpen(false)} items={paletteItems} />
    </SafeAreaView>
  );
}
