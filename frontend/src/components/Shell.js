import React from 'react';
import { Pressable, SafeAreaView, Text, View, useWindowDimensions } from 'react-native';
import { C } from '../theme';
import { useApp } from '../state/AppContext';
import { Dot } from './UI';

const baseNav = [
  ['dashboard', 'Overview', '01'],
  ['events', 'Events', '02'],
  ['dlq', 'DLQ', '03'],
  ['policies', 'Policies', '04'],
  ['providers', 'Providers', '05'],
  ['simulator', 'Simulator', '06'],
];

export function Shell({ children }) {
  const { width } = useWindowDimensions();
  const { screen, setScreen, session, logout, error, setError, ready, live, attention, isAdmin } = useApp();
  const wide = width >= 900;
  const active = screen === 'event-detail' ? 'events' : screen;
  const nav = isAdmin ? [...baseNav, ['onboarding', 'Onboarding', '07']] : baseNav;
  const health =
    ready?.status === 'ready'
      ? { label: 'SYSTEM READY', tone: 'green' }
      : ready?.status === 'unready'
        ? { label: 'STORE DEGRADED', tone: 'amber' }
        : { label: 'REACHING…', tone: 'blue' };
  const liveLabel = live === 'live' ? 'LIVE' : live === 'poll' ? 'POLL' : live === 'connecting' ? '…' : 'IDLE';

  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: C.bg }}>
      <View style={{ flex: 1, flexDirection: 'row' }}>
        {wide ? (
          <View
            style={{
              width: 220,
              borderRightWidth: 1,
              borderColor: C.line,
              backgroundColor: '#080C10',
              padding: 18,
            }}
          >
            <Brand />
            <View style={{ marginTop: 36, gap: 7, flex: 1 }}>
              {nav.map(([id, label, n]) => (
                <NavItem
                  key={id}
                  active={active === id}
                  label={label}
                  n={n}
                  badge={
                    id === 'events' && attention.total > 0
                      ? attention.total
                      : id === 'dlq' && attention.dlq > 0
                        ? attention.dlq
                        : 0
                  }
                  onPress={() => setScreen(id)}
                />
              ))}
            </View>
            <User session={session} logout={logout} />
          </View>
        ) : null}
        <View style={{ flex: 1 }}>
          <View
            style={{
              height: 60,
              borderBottomWidth: 1,
              borderColor: C.line,
              flexDirection: 'row',
              alignItems: 'center',
              justifyContent: 'space-between',
              paddingHorizontal: wide ? 28 : 18,
            }}
          >
            {wide ? (
              <Text style={{ color: C.muted, fontSize: 11, fontWeight: '800', letterSpacing: 0.8 }}>
                RELIABILITY COMMAND CENTER{session?.tenant ? ` · ${session.tenant.toUpperCase()}` : ''}
              </Text>
            ) : (
              <Brand compact />
            )}
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 14 }}>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 6 }}>
                <Dot tone={live === 'live' ? 'green' : live === 'poll' ? 'blue' : 'muted'} size={6} />
                <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '800' }}>{liveLabel}</Text>
              </View>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
                <Dot tone={health.tone} />
                <Text style={{ color: C.muted, fontSize: 10, fontWeight: '800' }}>{health.label}</Text>
              </View>
            </View>
          </View>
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
              <Text style={{ color: C.red, fontSize: 11, fontWeight: '700' }}>
                {error} · tap to dismiss
              </Text>
            </Pressable>
          ) : null}
          <View style={{ flex: 1 }}>{children}</View>
          {!wide ? (
            <View
              style={{
                position: 'absolute',
                left: 12,
                right: 12,
                bottom: 12,
                height: 62,
                backgroundColor: '#0B1015EE',
                borderWidth: 1,
                borderColor: C.line,
                borderRadius: 18,
                flexDirection: 'row',
                padding: 5,
              }}
            >
              {nav.map(([id, label, n]) => (
                <Pressable
                  key={id}
                  onPress={() => setScreen(id)}
                  style={{
                    flex: 1,
                    alignItems: 'center',
                    justifyContent: 'center',
                    borderRadius: 13,
                    backgroundColor: active === id ? C.panel3 : 'transparent',
                  }}
                >
                  <Text
                    style={{
                      color: active === id ? C.green : C.muted2,
                      fontSize: 9,
                      fontWeight: '900',
                    }}
                  >
                    {n}
                    {id === 'events' && attention.total > 0 ? ` · ${attention.total}` : ''}
                  </Text>
                  <Text
                    style={{
                      color: active === id ? C.text : C.muted,
                      fontSize: 9,
                      fontWeight: '700',
                      marginTop: 3,
                    }}
                  >
                    {label}
                  </Text>
                </Pressable>
              ))}
            </View>
          ) : null}
        </View>
      </View>
    </SafeAreaView>
  );
}

function Brand({ compact = false }) {
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 9 }}>
      <View
        style={{
          width: compact ? 29 : 34,
          height: compact ? 29 : 34,
          borderRadius: 10,
          backgroundColor: C.green,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Text style={{ color: C.black, fontWeight: '900', fontSize: compact ? 13 : 15 }}>R</Text>
      </View>
      <View>
        <Text style={{ color: C.text, fontSize: compact ? 13 : 15, fontWeight: '900', letterSpacing: 0.2 }}>
          ZYVOR RELAY
        </Text>
        {compact ? null : (
          <Text style={{ color: C.muted2, fontSize: 8, letterSpacing: 1 }}>CONTROL PLANE</Text>
        )}
      </View>
    </View>
  );
}

function NavItem({ active, label, n, badge, onPress }) {
  return (
    <Pressable
      onPress={onPress}
      style={({ pressed }) => ({
        height: 46,
        borderRadius: 12,
        paddingHorizontal: 12,
        flexDirection: 'row',
        alignItems: 'center',
        gap: 11,
        backgroundColor: active ? C.panel3 : 'transparent',
        opacity: pressed ? 0.7 : 1,
        borderWidth: 1,
        borderColor: active ? C.line : 'transparent',
      })}
    >
      <Text style={{ color: active ? C.green : C.muted2, fontSize: 9, fontWeight: '900' }}>{n}</Text>
      <Text
        style={{
          color: active ? C.text : C.muted,
          fontSize: 12,
          fontWeight: active ? '900' : '700',
          flex: 1,
        }}
      >
        {label}
      </Text>
      {badge > 0 ? (
        <View
          style={{
            minWidth: 20,
            paddingHorizontal: 6,
            height: 18,
            borderRadius: 9,
            backgroundColor: C.amberSoft,
            borderWidth: 1,
            borderColor: C.amber + '55',
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <Text style={{ color: C.amber, fontSize: 9, fontWeight: '900' }}>{badge}</Text>
        </View>
      ) : null}
    </Pressable>
  );
}

function User({ session, logout }) {
  return (
    <View style={{ borderTopWidth: 1, borderColor: C.line, paddingTop: 16 }}>
      <Text style={{ color: C.text, fontSize: 11, fontWeight: '800' }}>{session?.name || 'Operator'}</Text>
      <Text style={{ color: C.muted2, fontSize: 9, marginTop: 3 }}>{session?.role || ''}</Text>
      <Pressable onPress={logout}>
        <Text style={{ color: C.muted, fontSize: 10, fontWeight: '700', marginTop: 12 }}>Sign out →</Text>
      </Pressable>
    </View>
  );
}
