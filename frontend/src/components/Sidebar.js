// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, SIDEBAR_W, SIDEBAR_W_COLLAPSED, glassSection, statusToneColors } from '../theme';
import { ATTENTION_RAIL_ITEMS, CONTROL_LOOP_STAGES, getSubnavItems } from '../lib/nav';
import { Dot } from './UI';

const NAV_ICONS = {
  dashboard: 'grid',
  events: 'list',
  dlq: 'archive',
  policies: 'shield',
  providers: 'share-2',
  simulator: 'activity',
  onboarding: 'rocket',
};

const COLLAPSE_KEY = 'relay-sidebar-collapsed';

function loadCollapsed() {
  if (typeof localStorage === 'undefined') return false;
  try {
    return localStorage.getItem(COLLAPSE_KEY) === '1';
  } catch {
    return false;
  }
}

function saveCollapsed(v) {
  if (typeof localStorage === 'undefined') return;
  try {
    localStorage.setItem(COLLAPSE_KEY, v ? '1' : '0');
  } catch {
    /* ignore */
  }
}

function stageTone(value) {
  if (value == null) return 'info';
  if (value >= 70) return 'healthy';
  if (value >= 40) return 'attention';
  return 'critical';
}

export function Sidebar({
  C,
  mode,
  active,
  onNavigate,
  session,
  badges = {},
  stageValues = {},
  onStagePress,
  onAttentionPress,
  attention = {},
  ready,
  live,
  wide,
  isAdmin = false,
  isSuperAdmin = false,
  collapsed: collapsedProp,
  onCollapsedChange,
}) {
  const [internalCollapsed, setInternalCollapsed] = useState(loadCollapsed);
  const collapsed = collapsedProp ?? internalCollapsed;

  const setCollapsed = useCallback(
    (next) => {
      const value = typeof next === 'function' ? next(collapsed) : next;
      if (onCollapsedChange) onCollapsedChange(value);
      else setInternalCollapsed(value);
      saveCollapsed(value);
    },
    [collapsed, onCollapsedChange],
  );

  useEffect(() => {
    if (collapsedProp != null) saveCollapsed(collapsedProp);
  }, [collapsedProp]);

  if (!wide) return null;

  const navItems = getSubnavItems(isAdmin, isSuperAdmin);
  const tenantName = session?.tenant || session?.tenant_id || session?.username || 'tenant';
  const region = session?.region || session?.environment || 'edge';
  const initial = String(tenantName).charAt(0).toUpperCase();
  const liveOn = live === 'live' || live === 'on' || live === true;
  const readyOk = ready?.status === 'ready' || ready?.status === 'ok' || ready?.ok;
  const width = collapsed ? SIDEBAR_W_COLLAPSED : SIDEBAR_W;

  return (
    <View
      style={{
        width,
        flexShrink: 0,
        borderRightWidth: 1,
        borderColor: C.navBorder,
        height: '100%',
        ...glassSection(C, mode === 'dark'),
        backgroundColor: mode === 'dark' ? 'rgba(10,13,21,0.72)' : C.glassBg,
        ...MOTION.base,
      }}
    >
      {/* Brand + collapse toggle */}
      <View
        style={{
          paddingHorizontal: collapsed ? 10 : 16,
          paddingTop: 20,
          paddingBottom: 12,
          flexDirection: collapsed ? 'column' : 'row',
          alignItems: 'center',
          gap: 8,
        }}
      >
        <View
          style={{
            width: 36,
            height: 36,
            borderRadius: 12,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: C.panel,
            borderWidth: 1,
            borderColor: C.line,
            position: 'relative',
            className: 'aurora-ring',
          }}
          accessibilityLabel="Zyvor Relay"
        >
          <Text style={{ color: C.text, fontWeight: '700', fontSize: 13, fontFamily: FONT.mono }}>R</Text>
        </View>
        {!collapsed ? (
          <View style={{ flex: 1, minWidth: 0 }}>
            <Text style={{ color: C.text, fontWeight: '600', fontSize: 14, fontFamily: FONT.display }}>zyvor / relay</Text>
            <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '600', letterSpacing: 1.2, marginTop: 2, fontFamily: FONT.body }}>
              RELIABILITY CONTROL PLANE
            </Text>
          </View>
        ) : null}
        <Pressable
          onPress={() => setCollapsed(!collapsed)}
          accessibilityLabel={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          accessibilityRole="button"
          title={collapsed ? 'Expand ([)' : 'Collapse (])'}
          style={({ hovered }) => ({
            width: 28,
            height: 28,
            borderRadius: 8,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: hovered ? C.navHover : 'transparent',
            borderWidth: 1,
            borderColor: C.hairline,
            ...MOTION.fast,
          })}
        >
          <Feather name={collapsed ? 'chevrons-right' : 'chevrons-left'} size={14} color={C.muted} />
        </Pressable>
      </View>

      {/* Tenant */}
      {!collapsed ? (
        <View
          style={{
            marginHorizontal: 12,
            marginBottom: 12,
            padding: 12,
            borderRadius: R.lg,
            borderWidth: 1,
            borderColor: C.hairline,
            backgroundColor: C.surface1,
            flexDirection: 'row',
            alignItems: 'center',
            gap: 10,
          }}
        >
          <View
            style={{
              width: 32,
              height: 32,
              borderRadius: 16,
              backgroundColor: C.accentTint,
              alignItems: 'center',
              justifyContent: 'center',
            }}
          >
            <Text style={{ color: C.accent, fontWeight: '700', fontSize: 13, fontFamily: FONT.mono }}>{initial}</Text>
          </View>
          <View style={{ flex: 1, minWidth: 0 }}>
            <Text numberOfLines={1} style={{ color: C.text, fontWeight: '600', fontSize: 13, fontFamily: FONT.body }}>
              {tenantName}
            </Text>
            <Text numberOfLines={1} style={{ color: C.muted2, fontSize: 11, marginTop: 1 }}>
              tenant · {region}
            </Text>
          </View>
        </View>
      ) : (
        <View style={{ alignItems: 'center', marginBottom: 8 }}>
          <View
            style={{
              width: 32,
              height: 32,
              borderRadius: 16,
              backgroundColor: C.accentTint,
              alignItems: 'center',
              justifyContent: 'center',
            }}
            accessibilityLabel={tenantName}
          >
            <Text style={{ color: C.accent, fontWeight: '700', fontSize: 12, fontFamily: FONT.mono }}>{initial}</Text>
          </View>
        </View>
      )}

      <ScrollView style={{ flex: 1 }} contentContainerStyle={{ paddingHorizontal: collapsed ? 8 : 10, paddingBottom: 16 }}>
        {!collapsed ? (
          <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '700', letterSpacing: 1.4, paddingHorizontal: 10, marginBottom: 8 }}>
            NAVIGATE
          </Text>
        ) : (
          <View style={{ height: 8 }} />
        )}
        {navItems.map((item) => {
          const isActive = active === item.id || (active === 'event-detail' && item.id === 'events');
          const badge = badges[item.id];
          return (
            <NavRow
              key={item.id}
              C={C}
              label={item.label}
              icon={NAV_ICONS[item.id] || 'circle'}
              active={isActive}
              badge={badge}
              collapsed={collapsed}
              onPress={() => onNavigate(item.id)}
            />
          );
        })}

        {!isSuperAdmin && (
          <>
            {!collapsed ? (
              <Text
                style={{
                  color: C.muted2,
                  fontSize: 10,
                  fontWeight: '700',
                  letterSpacing: 1.4,
                  paddingHorizontal: 10,
                  marginTop: 18,
                  marginBottom: 8,
                }}
              >
                CONTROL LOOP
              </Text>
            ) : (
              <View style={{ height: 1, backgroundColor: C.hairline, marginVertical: 10, marginHorizontal: 6 }} />
            )}
            {CONTROL_LOOP_STAGES.map((stage, i) => {
              const value = stageValues[stage.id];
              const tone = stageTone(value);
              const colors = statusToneColors(C, tone);
              if (collapsed) {
                return (
                  <IconBtn
                    key={stage.id}
                    C={C}
                    icon={stage.icon}
                    color={colors.text}
                    title={`${stage.label}${value != null ? ` ${Math.round(value)}%` : ''}`}
                    onPress={() => onStagePress?.(stage.filter)}
                  />
                );
              }
              return (
                <Pressable
                  key={stage.id}
                  onPress={() => onStagePress?.(stage.filter)}
                  style={({ hovered, pressed }) => ({
                    flexDirection: 'row',
                    alignItems: 'center',
                    gap: 10,
                    paddingVertical: 8,
                    paddingHorizontal: 10,
                    borderRadius: R.md,
                    backgroundColor: hovered || pressed ? C.navHover : 'transparent',
                    ...MOTION.fast,
                  })}
                >
                  <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.mono, width: 20 }}>
                    {String(i + 1).padStart(2, '0')}
                  </Text>
                  <View style={{ width: 8, height: 8, borderRadius: 4, backgroundColor: colors.text }} />
                  <Text style={{ color: C.text, fontSize: 13, fontWeight: '500', flex: 1, fontFamily: FONT.body }}>{stage.label}</Text>
                  <Text style={{ color: colors.text, fontSize: 11, fontWeight: '600', fontFamily: FONT.mono }}>
                    {value == null ? '—' : `${Math.round(value)}%`}
                  </Text>
                </Pressable>
              );
            })}
          </>
        )}

        {(attention.total > 0 || attention.dlq > 0) && (
          <>
            {!collapsed ? (
              <Text
                style={{
                  color: C.muted2,
                  fontSize: 10,
                  fontWeight: '700',
                  letterSpacing: 1.4,
                  paddingHorizontal: 10,
                  marginTop: 18,
                  marginBottom: 8,
                }}
              >
                ATTENTION
              </Text>
            ) : (
              <View style={{ height: 1, backgroundColor: C.hairline, marginVertical: 10, marginHorizontal: 6 }} />
            )}
            {ATTENTION_RAIL_ITEMS.map((item) => {
              const count = attention[item.countKey] || 0;
              if (!count) return null;
              if (collapsed) {
                return (
                  <IconBtn
                    key={item.id}
                    C={C}
                    icon={item.icon}
                    color={item.id === 'dlq' ? C.red : C.amber}
                    badge={count}
                    title={item.label}
                    onPress={() => onAttentionPress?.(item.target)}
                  />
                );
              }
              return (
                <AttentionRow
                  key={item.id}
                  C={C}
                  label={item.id === 'dlq' ? `${count} jobs in DLQ` : `${count} attention`}
                  priority={item.id === 'dlq' ? 'P1' : 'P2'}
                  tone={item.id === 'dlq' ? 'critical' : 'escalated'}
                  onPress={() => onAttentionPress?.(item.target)}
                />
              );
            })}
          </>
        )}
      </ScrollView>

      <View
        style={{
          borderTopWidth: 1,
          borderColor: C.navBorder,
          paddingHorizontal: collapsed ? 8 : 14,
          paddingVertical: 12,
          flexDirection: collapsed ? 'column' : 'row',
          alignItems: 'center',
          gap: 8,
        }}
      >
        <Dot tone={liveOn ? 'green' : 'amber'} pulse={liveOn} size={7} label="live" />
        {!collapsed ? (
          <>
            <Text style={{ color: C.muted, fontSize: 11, fontWeight: '600', flex: 1, fontFamily: FONT.mono }}>
              {liveOn ? 'LIVE' : live === 'poll' ? 'POLL' : 'IDLE'} · {readyOk ? 'SYSTEM READY' : String(ready?.status || 'UNKNOWN').toUpperCase()}
            </Text>
            <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.display }}>relay</Text>
          </>
        ) : null}
      </View>
    </View>
  );
}

function NavRow({ C, label, icon, active, badge, collapsed, onPress }) {
  const [hover, setHover] = useState(false);
  if (collapsed) {
    return (
      <IconBtn
        C={C}
        icon={icon}
        color={active ? C.accent : C.muted}
        active={active}
        badge={badge}
        title={label}
        onPress={onPress}
      />
    );
  }
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityLabel={label}
      style={{
        flexDirection: 'row',
        alignItems: 'center',
        gap: 10,
        paddingVertical: 10,
        paddingHorizontal: 10,
        borderRadius: R.md,
        backgroundColor: active ? C.surface2 : hover ? C.navHover : 'transparent',
        borderLeftWidth: active ? 2 : 0,
        borderLeftColor: C.accent,
        marginBottom: 2,
        ...MOTION.fast,
      }}
    >
      <Feather name={icon} size={16} color={active ? C.accent : C.muted} />
      <Text style={{ color: active ? C.text : C.muted, fontSize: 13, fontWeight: active ? '600' : '500', flex: 1, fontFamily: FONT.body }}>
        {label}
      </Text>
      {badge > 0 ? (
        <View
          style={{
            backgroundColor: C.amberSoft,
            borderRadius: 99,
            paddingHorizontal: 7,
            paddingVertical: 2,
            borderWidth: 1,
            borderColor: C.amber + '44',
          }}
        >
          <Text style={{ color: C.amber, fontSize: 10, fontWeight: '700' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function IconBtn({ C, icon, color, active, badge, title, onPress }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityLabel={title}
      title={title}
      style={{
        width: 44,
        height: 44,
        borderRadius: 12,
        alignItems: 'center',
        justifyContent: 'center',
        alignSelf: 'center',
        marginBottom: 4,
        backgroundColor: active ? C.surface2 : hover ? C.navHover : 'transparent',
        borderWidth: active ? 1 : 0,
        borderColor: active ? C.accent + '55' : 'transparent',
        position: 'relative',
        ...MOTION.fast,
      }}
    >
      <Feather name={icon} size={18} color={color || C.muted} />
      {badge > 0 ? (
        <View
          style={{
            position: 'absolute',
            top: 4,
            right: 4,
            minWidth: 16,
            height: 16,
            borderRadius: 8,
            backgroundColor: C.amber,
            alignItems: 'center',
            justifyContent: 'center',
            paddingHorizontal: 3,
          }}
        >
          <Text style={{ color: '#04060F', fontSize: 9, fontWeight: '800' }}>{badge > 99 ? '99+' : badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function AttentionRow({ C, label, priority, tone, onPress }) {
  const colors = statusToneColors(C, tone);
  return (
    <Pressable
      onPress={onPress}
      style={({ hovered }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        gap: 8,
        paddingVertical: 8,
        paddingHorizontal: 10,
        borderRadius: R.md,
        backgroundColor: hovered ? C.navHover : 'transparent',
        ...MOTION.fast,
      })}
    >
      <Text style={{ color: colors.text, fontSize: 12, flex: 1 }} numberOfLines={1}>
        {label}
      </Text>
      <Text style={{ color: colors.text, fontSize: 10, fontWeight: '800', fontFamily: FONT.mono }}>{priority}</Text>
    </Pressable>
  );
}

export function MobileNavStrip({ C, active, onNavigate, badges = {}, isAdmin, isSuperAdmin }) {
  const items = useMemo(() => getSubnavItems(isAdmin, isSuperAdmin), [isAdmin, isSuperAdmin]);
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      style={{ borderBottomWidth: 1, borderColor: C.navBorder, maxHeight: 52 }}
      contentContainerStyle={{ paddingHorizontal: 12, paddingVertical: 8, gap: 6, alignItems: 'center' }}
    >
      {items.map((item) => {
        const isActive = active === item.id;
        return (
          <Pressable
            key={item.id}
            onPress={() => onNavigate(item.id)}
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              gap: 6,
              paddingHorizontal: 12,
              paddingVertical: 8,
              borderRadius: R.md,
              backgroundColor: isActive ? C.accentTint : C.surface1,
              borderWidth: 1,
              borderColor: isActive ? C.accent + '55' : C.hairline,
            }}
          >
            <Feather name={NAV_ICONS[item.id] || 'circle'} size={14} color={isActive ? C.accent : C.muted} />
            <Text style={{ color: isActive ? C.accent : C.muted, fontSize: 12, fontWeight: '600' }}>{item.label}</Text>
            {badges[item.id] > 0 ? (
              <Text style={{ color: C.amber, fontSize: 10, fontWeight: '700' }}>{badges[item.id]}</Text>
            ) : null}
          </Pressable>
        );
      })}
    </ScrollView>
  );
}

/** Hook for Shell: collapsed state + [ / ] shortcuts. */
export function useSidebarCollapse() {
  const [collapsed, setCollapsed] = useState(loadCollapsed);
  const collapse = useCallback(() => {
    setCollapsed(true);
    saveCollapsed(true);
  }, []);
  const expand = useCallback(() => {
    setCollapsed(false);
    saveCollapsed(false);
  }, []);
  const toggle = useCallback(() => {
    setCollapsed((v) => {
      saveCollapsed(!v);
      return !v;
    });
  }, []);
  return { collapsed, setCollapsed, collapse, expand, toggle };
}
