// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Pressable, Text, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, NAV_TOTAL, R, S, finishTone, prefersReducedMotion } from '../theme';
import { ATTENTION_RAIL_ITEMS, CONTROL_LOOP_STAGES } from '../lib/nav';
import { Dot } from './UI';
import { useApp } from '../state/AppContext';
import { progressForState } from '../utils/reliability.mjs';

const STAGE_TONE = {
  accept: 'blue',
  notify: 'mistBlue',
  ack: 'lavender',
  act: 'amber',
  verify: 'sage',
};

function webTitle(label) {
  return typeof document !== 'undefined' ? { title: label } : {};
}

function RailItem({ C, icon, label, active, badge, collapsed, index, onPress, iconColor, stageId }) {
  const toneKey = stageId ? STAGE_TONE[stageId] : null;
  const tone = toneKey && finishTone(C, toneKey === 'amber' ? 'amber' : toneKey);
  const fg = iconColor || (active && tone ? tone.fg : active ? C.accent : C.text);
  return (
    <Pressable
      onPress={onPress}
      accessibilityLabel={badge ? `${label} (${badge})` : label}
      accessibilityRole="button"
      {...webTitle(badge ? `${label} (${badge})` : label)}
      style={({ hovered }) => ({
        flexDirection: 'row',
        alignItems: 'center',
        gap: collapsed ? 0 : 10,
        paddingHorizontal: collapsed ? 0 : 8,
        paddingVertical: 6,
        borderRadius: R.sm,
        backgroundColor: hovered ? C.panel : active ? (tone?.bg || C.accentTint) : 'transparent',
        justifyContent: collapsed ? 'center' : 'flex-start',
        width: collapsed ? 40 : '100%',
        minHeight: 36,
        position: 'relative',
        ...MOTION.fast,
      })}
    >
      {!collapsed && index != null ? (
        <Text style={{ fontFamily: FONT.mono, fontSize: 10, color: C.muted, width: 13 }}>
          {String(index + 1).padStart(2, '0')}
        </Text>
      ) : null}
      {collapsed || index == null ? <Feather name={icon} size={collapsed ? 16 : 15} color={fg} /> : null}
      {!collapsed ? (
        <Text style={{ color: active ? fg : C.text, fontSize: 13, flex: 1, opacity: 0.85 }} numberOfLines={1}>
          {label}
        </Text>
      ) : null}
      {!collapsed ? (
        <View
          style={{
            width: 6,
            height: 6,
            borderRadius: 3,
            backgroundColor: active ? fg : C.line,
          }}
        />
      ) : null}
      {badge > 0 ? (
        <View
          style={{
            position: collapsed ? 'absolute' : 'relative',
            top: collapsed ? 2 : undefined,
            right: collapsed ? 2 : undefined,
            minWidth: 16,
            height: 16,
            paddingHorizontal: 4,
            borderRadius: 8,
            backgroundColor: C.amberSoft,
            borderWidth: 1,
            borderColor: C.amber + '55',
            alignItems: 'center',
            justifyContent: 'center',
            marginLeft: collapsed ? 0 : 'auto',
          }}
        >
          <Text style={{ color: C.amber, fontSize: 9, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function useRailState(eventFilter, selectedEventState) {
  const activeStageIndex = selectedEventState != null ? progressForState(selectedEventState) - 1 : -1;
  const filteredStageIndex = CONTROL_LOOP_STAGES.findIndex((s) => s.filter === eventFilter);
  const isStageActive = (i) => activeStageIndex === i || (activeStageIndex < 0 && filteredStageIndex === i);
  return { isStageActive };
}

function RailStatusFooter({ C, collapsed, live, ready, mode = 'light' }) {
  const liveLabel = live === 'live' ? 'LIVE' : live === 'poll' ? 'POLL' : live === 'connecting' ? '…' : 'IDLE';
  const healthLabel =
    ready?.status === 'ready' ? 'SYSTEM READY' : ready?.status === 'unready' ? 'STORE DEGRADED' : 'REACHING…';
  const liveTone = live === 'live' ? 'green' : live === 'poll' ? 'blue' : 'muted';
  const healthTone = ready?.status === 'ready' ? 'green' : ready?.status === 'unready' ? 'amber' : 'blue';
  const statusLabel = `${liveLabel} · ${healthLabel}`;

  if (collapsed) {
    return (
      <View
        style={{
          marginTop: 'auto',
          paddingTop: 10,
          borderTopWidth: 1,
          borderColor: mode === 'dark' ? C.hairline : C.line,
          alignItems: 'center',
          paddingBottom: 4,
        }}
        accessibilityLabel={statusLabel}
        {...webTitle(statusLabel)}
      >
        <Dot tone={healthTone === 'green' && liveTone === 'green' ? 'green' : healthTone} size={8} pulse={live === 'live'} label={statusLabel} />
      </View>
    );
  }

  return (
    <View style={{ marginTop: 'auto', paddingTop: 10, borderTopWidth: 1, borderColor: mode === 'dark' ? C.hairline : C.line }}>
      <Text style={{ fontFamily: FONT.mono, fontSize: 10.5, color: C.muted, lineHeight: 16 }}>
        {liveLabel} · {healthLabel}
        {'\n'}relay
      </Text>
    </View>
  );
}

export function ConsoleRail({
  C,
  rail,
  session,
  eventFilter,
  selectedEventState,
  onStagePress,
  onAttentionPress,
  attention,
  ready,
  live,
  wide,
  mode = 'light',
}) {
  const collapsed = rail.collapsed;
  const tenant = session?.tenant || 'fasal-demo';
  const tenantInitial = tenant.charAt(0).toUpperCase();
  const { isStageActive } = useRailState(eventFilter, selectedEventState);
  const widthMotion = prefersReducedMotion() ? {} : { transitionProperty: 'width', ...MOTION.base };

  if (!wide) return null;

  const visibleAttention = ATTENTION_RAIL_ITEMS.filter((item) => (attention[item.countKey] || 0) > 0);

  return (
    <View
      style={{
        width: rail.effectiveWidth,
        position: 'sticky',
        top: NAV_TOTAL,
        height: `calc(100vh - ${NAV_TOTAL}px)`,
        borderRightWidth: 1,
        borderColor: mode === 'dark' ? C.hairline : C.line,
        backgroundColor: C.panel2,
        padding: collapsed ? 8 : 10,
        flexShrink: 0,
        alignItems: collapsed ? 'center' : 'stretch',
        ...widthMotion,
      }}
    >
      <View
        style={{
          flexDirection: collapsed ? 'column' : 'row',
          alignItems: 'center',
          gap: collapsed ? 4 : 10,
          padding: collapsed ? 0 : 8,
          borderRadius: R.sm,
          borderWidth: collapsed ? 0 : 1,
          borderColor: mode === 'dark' ? C.hairline : C.line,
          justifyContent: collapsed ? 'center' : 'flex-start',
          width: collapsed ? 40 : '100%',
          ...MOTION.fast,
        }}
      >
        <View
          style={{
            width: 26,
            height: 26,
            borderRadius: 7,
            backgroundColor: C.text,
            alignItems: 'center',
            justifyContent: 'center',
          }}
          accessibilityLabel={`Tenant ${tenant}`}
          {...webTitle(tenant)}
        >
          <Text style={{ color: C.bg, fontFamily: FONT.mono, fontSize: 12, fontWeight: '600' }}>{tenantInitial}</Text>
        </View>
        {!collapsed ? (
          <View style={{ minWidth: 0, flex: 1 }}>
            <Text style={{ color: C.text, fontSize: 13, fontWeight: '600' }} numberOfLines={1}>
              {tenant}
            </Text>
            <Text style={{ color: C.muted, fontFamily: FONT.mono, fontSize: 10 }}>tenant</Text>
          </View>
        ) : null}
        <Pressable
          onPress={rail.toggleCollapsed}
          accessibilityLabel={collapsed ? 'Expand rail' : 'Collapse rail'}
          style={({ hovered }) => ({
            width: 24,
            height: 24,
            alignItems: 'center',
            justifyContent: 'center',
            borderRadius: R.sm,
            backgroundColor: hovered ? C.navHover : 'transparent',
            ...MOTION.fast,
          })}
        >
          <Feather name={collapsed ? 'chevrons-right' : 'chevrons-left'} size={14} color={C.muted} />
        </Pressable>
      </View>

      {!collapsed ? (
        <>
          <Text
            style={{
              marginTop: S[4],
              marginBottom: 2,
              paddingHorizontal: 8,
              fontFamily: FONT.mono,
              fontSize: 9.5,
              letterSpacing: 1.5,
              textTransform: 'uppercase',
              color: C.muted,
            }}
          >
            Control loop
          </Text>
          <Text style={{ color: C.muted2, fontSize: 10, paddingHorizontal: 8, marginBottom: 6 }}>
            Filter events by stage
          </Text>
        </>
      ) : null}

      {CONTROL_LOOP_STAGES.map((stage, i) => (
        <RailItem
          key={stage.id}
          C={C}
          icon={stage.icon}
          label={stage.label}
          active={isStageActive(i)}
          collapsed={collapsed}
          index={i}
          stageId={stage.id}
          onPress={() => onStagePress(stage.filter)}
        />
      ))}

      {visibleAttention.length > 0 ? (
        <>
          {!collapsed ? (
            <Text
              style={{
                marginTop: S[4],
                marginBottom: 6,
                paddingHorizontal: 8,
                fontFamily: FONT.mono,
                fontSize: 9.5,
                letterSpacing: 1.5,
                textTransform: 'uppercase',
                color: C.muted,
              }}
            >
              Attention
            </Text>
          ) : null}
          {visibleAttention.map((item) => (
            <RailItem
              key={item.id}
              C={C}
              icon={item.icon}
              label={item.label}
              iconColor={C.amber}
              badge={attention[item.countKey]}
              collapsed={collapsed}
              onPress={() => onAttentionPress(item.target)}
            />
          ))}
        </>
      ) : null}

      <RailStatusFooter C={C} collapsed={collapsed} live={live} ready={ready} mode={mode} />

      {!collapsed ? (
        <Pressable
          onMouseDown={rail.onHandleMouseDown}
          accessibilityLabel="Resize rail; double-click to collapse"
          style={{
            position: 'absolute',
            top: 0,
            bottom: 0,
            right: 0,
            width: 4,
            cursor: 'col-resize',
          }}
        />
      ) : null}
    </View>
  );
}

/** Horizontal icon strip for viewports below the desktop rail breakpoint. */
export function MobileRailStrip({
  C,
  eventFilter,
  selectedEventState,
  onStagePress,
  onAttentionPress,
  attention,
}) {
  const { mode } = useApp();
  const { isStageActive } = useRailState(eventFilter, selectedEventState);
  const visibleAttention = ATTENTION_RAIL_ITEMS.filter((item) => (attention[item.countKey] || 0) > 0);

  return (
    <View
      style={{
        borderBottomWidth: 1,
        borderColor: mode === 'dark' ? C.hairline : C.line,
        backgroundColor: C.panel2,
        paddingVertical: S[2],
        paddingHorizontal: S[3],
      }}
    >
      <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[1], overflow: 'scroll' }}>
        {CONTROL_LOOP_STAGES.map((stage, i) => {
          const tone = finishTone(C, STAGE_TONE[stage.id] || 'blue');
          const activeStage = isStageActive(i);
          return (
          <Pressable
            key={stage.id}
            onPress={() => onStagePress(stage.filter)}
            accessibilityLabel={stage.label}
            {...webTitle(stage.label)}
            style={{
              width: 40,
              height: 40,
              borderRadius: R.sm,
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: activeStage ? tone.bg : C.panel,
              borderWidth: 1,
              borderColor: activeStage ? tone.fg + '44' : C.line,
              ...MOTION.fast,
            }}
          >
            <Feather name={stage.icon} size={16} color={activeStage ? tone.fg : C.muted} />
          </Pressable>
        );})}
        {visibleAttention.map((item) => (
          <Pressable
            key={item.id}
            onPress={() => onAttentionPress(item.target)}
            accessibilityLabel={`${item.label} (${attention[item.countKey]})`}
            {...webTitle(`${item.label} (${attention[item.countKey]})`)}
            style={{
              width: 40,
              height: 40,
              borderRadius: R.sm,
              alignItems: 'center',
              justifyContent: 'center',
              backgroundColor: C.amberSoft,
              borderWidth: 1,
              borderColor: C.amber + '44',
              position: 'relative',
              ...MOTION.fast,
            }}
          >
            <Feather name={item.icon} size={16} color={C.amber} />
            <View
              style={{
                position: 'absolute',
                top: 2,
                right: 2,
                minWidth: 14,
                height: 14,
                paddingHorizontal: 3,
                borderRadius: 7,
                backgroundColor: C.amber,
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <Text style={{ color: '#FFFFFF', fontSize: 8, fontWeight: '900' }}>{attention[item.countKey]}</Text>
            </View>
          </Pressable>
        ))}
      </View>
    </View>
  );
}
