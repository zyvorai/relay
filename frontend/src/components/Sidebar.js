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
  actions: 'zap',
  categories: 'layers',
  policies: 'shield',
  oncall: 'phone-call',
  silences: 'volume-x',
  providers: 'share-2',
  simulator: 'activity',
  onboarding: 'rocket',
  settings: 'settings',
  tenants: 'users',
};

const COLLAPSE_KEY = 'relay-sidebar-collapsed';
const NARROW_MQ = 1080;

function loadCollapsed() {
  if (typeof localStorage === 'undefined') return true;
  try {
    const saved = localStorage.getItem(COLLAPSE_KEY);
    if (typeof window !== 'undefined' && window.matchMedia(`(max-width:${NARROW_MQ}px)`).matches) return true;
    return saved === '1' || saved == null;
  } catch {
    return true;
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

  useEffect(() => {
    if (typeof window === 'undefined') return undefined;
    const mq = window.matchMedia(`(max-width:${NARROW_MQ}px)`);
    const onChange = () => {
      if (mq.matches) setCollapsed(true);
    };
    mq.addEventListener?.('change', onChange);
    return () => mq.removeEventListener?.('change', onChange);
  }, [setCollapsed]);

  if (!wide) return null;

  const navItems = getSubnavItems(isAdmin, isSuperAdmin);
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
        ...glassSection(C),
        backgroundColor: C.bg2,
        paddingTop: 16,
        paddingBottom: 16,
        paddingHorizontal: collapsed ? 8 : 8,
        overflow: 'visible',
        zIndex: 12,
        ...MOTION.base,
      }}
    >
      <View
        style={{
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: collapsed ? 'center' : 'flex-start',
          paddingHorizontal: collapsed ? 0 : 6,
          marginBottom: collapsed ? 14 : 16,
          minHeight: 32,
        }}
      >
        <Pressable
          onPress={() => setCollapsed(!collapsed)}
          accessibilityLabel={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
          accessibilityRole="button"
          accessibilityState={{ expanded: !collapsed }}
          title={collapsed ? 'Expand ([)' : 'Collapse (])'}
          style={({ hovered }) => ({
            height: 28,
            paddingHorizontal: collapsed ? 0 : 8,
            width: collapsed ? 28 : undefined,
            borderRadius: 8,
            alignItems: 'center',
            justifyContent: 'center',
            flexDirection: 'row',
            gap: 6,
            backgroundColor: hovered ? C.navHover : 'transparent',
            ...MOTION.fast,
          })}
        >
          <Feather
            name={collapsed ? 'sidebar' : 'sidebar'}
            size={14}
            color={C.muted}
          />
          {!collapsed ? (
            <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body, fontWeight: '500' }}>Collapse</Text>
          ) : null}
        </Pressable>
      </View>

      <ScrollView style={{ flex: 1, overflow: 'visible' }} contentContainerStyle={{ paddingBottom: 12, gap: 2 }}>
        {navItems.map((item) => {
          const isActive = active === item.id || (active === 'event-detail' && item.id === 'events');
          return (
            <NavRow
              key={item.id}
              C={C}
              label={item.label}
              icon={NAV_ICONS[item.id] || 'circle'}
              active={isActive}
              badge={badges[item.id]}
              collapsed={collapsed}
              onPress={() => onNavigate(item.id)}
            />
          );
        })}

        {!isSuperAdmin ? (
          <>
            {collapsed ? (
              <View style={{ height: 1, backgroundColor: C.hairline, marginVertical: 10, marginHorizontal: 6 }} />
            ) : (
              <Text
                style={{
                  color: C.muted2,
                  fontSize: 10,
                  fontWeight: '700',
                  letterSpacing: 1.2,
                  paddingHorizontal: 12,
                  marginTop: 16,
                  marginBottom: 6,
                  fontFamily: FONT.body,
                }}
              >
                CONTROL LOOP
              </Text>
            )}
            {CONTROL_LOOP_STAGES.map((stage, i) => {
              const value = stageValues[stage.id];
              const displayValue = value == null ? null : Math.min(100, Math.max(0, value));
              const colors = statusToneColors(C, stageTone(value));
              if (collapsed) {
                return (
                  <IconBtn
                    key={stage.id}
                    C={C}
                    icon={stage.icon}
                    color={colors.text}
                    title={`${stage.label}${displayValue != null ? ` ${Math.round(displayValue)}%` : ''}`}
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
                    paddingHorizontal: 12,
                    borderRadius: 10,
                    backgroundColor: hovered || pressed ? C.navHover : 'transparent',
                    ...MOTION.fast,
                  })}
                >
                  <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.mono, width: 20 }}>
                    {String(i + 1).padStart(2, '0')}
                  </Text>
                  <View style={{ width: 7, height: 7, borderRadius: 4, backgroundColor: colors.text }} />
                  <Text style={{ color: C.text, fontSize: 13, fontWeight: '500', flex: 1, fontFamily: FONT.body }}>
                    {stage.label}
                  </Text>
                  <Text style={{ color: colors.text, fontSize: 11, fontWeight: '600', fontFamily: FONT.mono }}>
                    {displayValue == null ? '—' : `${Math.round(displayValue)}%`}
                  </Text>
                </Pressable>
              );
            })}
          </>
        ) : null}

        {(attention.total > 0 || attention.dlq > 0) && (
          <>
            {collapsed ? (
              <View style={{ height: 1, backgroundColor: C.hairline, marginVertical: 10, marginHorizontal: 6 }} />
            ) : (
              <Text
                style={{
                  color: C.muted2,
                  fontSize: 10,
                  fontWeight: '700',
                  letterSpacing: 1.2,
                  paddingHorizontal: 12,
                  marginTop: 16,
                  marginBottom: 6,
                  fontFamily: FONT.body,
                }}
              >
                ATTENTION
              </Text>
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
                <Pressable
                  key={item.id}
                  onPress={() => onAttentionPress?.(item.target)}
                  style={({ hovered }) => ({
                    flexDirection: 'row',
                    alignItems: 'center',
                    gap: 8,
                    paddingVertical: 8,
                    paddingHorizontal: 12,
                    borderRadius: 10,
                    backgroundColor: hovered ? C.navHover : 'transparent',
                    ...MOTION.fast,
                  })}
                >
                  <Text
                    style={{ color: item.id === 'dlq' ? C.red : C.amber, fontSize: 12, flex: 1, fontFamily: FONT.body }}
                    numberOfLines={1}
                  >
                    {item.id === 'dlq' ? `${count} jobs in DLQ` : `${count} attention`}
                  </Text>
                </Pressable>
              );
            })}
          </>
        )}
      </ScrollView>

      <View
        style={{
          marginTop: 'auto',
          paddingHorizontal: collapsed ? 0 : 8,
          paddingTop: 10,
          alignItems: collapsed ? 'center' : 'stretch',
        }}
      >
        <View
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            justifyContent: collapsed ? 'center' : 'flex-start',
            gap: collapsed ? 0 : 10,
            paddingVertical: collapsed ? 8 : 10,
            paddingHorizontal: collapsed ? 0 : 8,
          }}
        >
          <Dot tone={liveOn ? 'green' : 'amber'} pulse={liveOn} size={8} label="live" />
          {!collapsed ? (
            <View style={{ flex: 1, minWidth: 0 }}>
              <Text style={{ color: C.text, fontSize: 11, fontWeight: '600', fontFamily: FONT.body }}>
                {liveOn ? 'Live' : live === 'poll' ? 'Polling' : 'Idle'}
              </Text>
              <Text style={{ color: C.muted2, fontSize: 10, fontFamily: FONT.body }} numberOfLines={1}>
                {readyOk ? 'System ready' : String(ready?.status || 'Unknown')}
                {session?.tenant || session?.tenant_id ? ` · ${session.tenant || session.tenant_id}` : ''}
              </Text>
            </View>
          ) : null}
        </View>
      </View>
    </View>
  );
}

function NavRow({ C, label, icon, active, badge, collapsed, onPress }) {
  const [hover, setHover] = useState(false);
  if (collapsed) {
    return (
      <IconBtn C={C} icon={icon} color={active ? C.accent : C.muted} active={active} badge={badge} title={label} onPress={onPress} />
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
        paddingHorizontal: 12,
        borderRadius: 10,
        backgroundColor: active ? C.accentTint : hover ? C.navHover : 'transparent',
        marginBottom: 0,
        ...MOTION.fast,
      }}
    >
      <Feather name={icon} size={18} color={active ? C.accent : hover ? C.text : C.muted} />
      <Text
        style={{
          color: active ? C.accent : hover ? C.text : C.muted,
          fontSize: 13,
          fontWeight: active ? '600' : '500',
          flex: 1,
          fontFamily: FONT.body,
        }}
      >
        {label}
      </Text>
      {badge > 0 ? (
        <View
          style={{
            minWidth: 16,
            height: 16,
            borderRadius: 8,
            paddingHorizontal: 4,
            backgroundColor: C.accent,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Text style={{ color: '#fff', fontSize: 9, fontWeight: '700' }}>{badge > 99 ? '99+' : badge}</Text>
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
        width: '100%',
        height: 44,
        borderRadius: 10,
        alignItems: 'center',
        justifyContent: 'center',
        marginBottom: 2,
        backgroundColor: active ? C.accentTint : hover ? C.navHover : 'transparent',
        position: 'relative',
        overflow: 'visible',
        ...MOTION.fast,
      }}
    >
      <Feather name={icon} size={22} color={color || C.muted} />
      {badge > 0 ? (
        <View
          style={{
            position: 'absolute',
            top: 4,
            right: 8,
            minWidth: 14,
            height: 14,
            borderRadius: 7,
            backgroundColor: C.accent,
            alignItems: 'center',
            justifyContent: 'center',
            paddingHorizontal: 3,
            zIndex: 2,
          }}
        >
          <Text style={{ color: '#fff', fontSize: 8, fontWeight: '700' }}>{badge > 99 ? '99+' : badge}</Text>
        </View>
      ) : null}
      {hover ? (
        <View
          style={{
            position: 'absolute',
            left: '100%',
            marginLeft: 10,
            top: '50%',
            transform: [{ translateY: -12 }],
            paddingHorizontal: 10,
            paddingVertical: 5,
            borderRadius: 8,
            backgroundColor: C.panel,
            borderWidth: 1,
            borderColor: C.line,
            boxShadow: '0 4px 14px rgba(26,35,50,0.08)',
            zIndex: 40,
            whiteSpace: 'nowrap',
          }}
          pointerEvents="none"
        >
          <Text style={{ color: C.text, fontSize: 12, fontWeight: '500', fontFamily: FONT.body }}>{title}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

export function MobileNavStrip({ C, active, onNavigate, badges = {}, isAdmin, isSuperAdmin }) {
  const items = useMemo(() => getSubnavItems(isAdmin, isSuperAdmin), [isAdmin, isSuperAdmin]);
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      style={{ borderBottomWidth: 1, borderColor: C.navBorder, maxHeight: 48 }}
      contentContainerStyle={{ paddingHorizontal: 12, paddingVertical: 8, gap: 4, alignItems: 'center' }}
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
              paddingHorizontal: 10,
              paddingVertical: 7,
              borderRadius: 10,
              backgroundColor: isActive ? C.accentTint : 'transparent',
            }}
          >
            <Feather name={NAV_ICONS[item.id] || 'circle'} size={14} color={isActive ? C.accent : C.muted} />
            <Text style={{ color: isActive ? C.accent : C.muted, fontSize: 12, fontWeight: isActive ? '600' : '500' }}>
              {item.label}
            </Text>
            {badges[item.id] > 0 ? (
              <Text style={{ color: C.accent, fontSize: 10, fontWeight: '700' }}>{badges[item.id]}</Text>
            ) : null}
          </Pressable>
        );
      })}
    </ScrollView>
  );
}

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
