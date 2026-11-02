// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, S, gridCols } from '../theme';
import { useApp } from '../state/AppContext';
import { EventCard } from '../components/EventCard';
import { Empty, SkeletonCard } from '../components/UI';
import { PageHeader } from '../components/PageHeader';
import { filterEvents } from '../utils/reliability.mjs';

const FILTERS = [
  ['all', 'All'],
  ['attention', 'Attention'],
  ['critical', 'Critical'],
  ['awaiting_ack', 'Awaiting Ack'],
  ['escalated', 'Escalated'],
  ['failed', 'Failed'],
  ['verified', 'Verified'],
];

export function EventsScreen() {
  const { width } = useWindowDimensions();
  const { C, events, openEvent, eventFilter, setEventFilter, live, loading } = useApp();
  const [q, setQ] = useState('');
  const [focused, setFocused] = useState(false);
  const shown = useMemo(() => filterEvents(events, eventFilter, q), [events, eventFilter, q]);
  const cols = gridCols(width, [
    [1800, 4],
    [1200, 3],
    [760, 2],
  ]);

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Event ledger"
        title="Events"
        sub={`${shown.length} shown · ${live === 'live' ? 'live stream' : 'polling'}`}
      />
      <View
        style={{
          flexDirection: 'row',
          flexWrap: 'wrap',
          alignItems: 'center',
          gap: 10,
          marginBottom: S[4],
        }}
      >
        <View
          style={{
            flex: 1,
            minWidth: 200,
            maxWidth: 360,
            flexDirection: 'row',
            alignItems: 'center',
            gap: 8,
            height: 40,
            borderRadius: 12,
            borderWidth: 1,
            borderColor: focused ? C.accent + '88' : C.line,
            backgroundColor: C.panel,
            paddingHorizontal: 12,
            ...(focused ? { boxShadow: `0 0 0 3px ${C.accent}18` } : {}),
            ...MOTION.fast,
          }}
        >
          <Feather name="search" size={13} color={C.muted2} />
          <TextInput
            accessibilityLabel="Search events"
            value={q}
            onChangeText={setQ}
            onFocus={() => setFocused(true)}
            onBlur={() => setFocused(false)}
            placeholder="Search events…"
            placeholderTextColor={C.muted2}
            style={{
              flex: 1,
              height: 38,
              borderWidth: 0,
              backgroundColor: 'transparent',
              color: C.text,
              fontSize: 13,
              outlineStyle: 'none',
              fontFamily: FONT.body,
            }}
          />
        </View>
        <View
          style={{
            flexDirection: 'row',
            flexWrap: 'wrap',
            gap: 2,
            padding: 3,
            borderRadius: 12,
            backgroundColor: C.surface1,
            borderWidth: 1,
            borderColor: C.line,
          }}
        >
          {FILTERS.map(([id, label]) => (
            <FilterChip key={id} id={id} active={eventFilter === id} label={label} onPress={() => setEventFilter(id)} />
          ))}
        </View>
      </View>
      {loading && !shown.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -6 }}>
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <View key={i} style={{ width: `${100 / cols}%`, padding: 6 }}>
              <SkeletonCard />
            </View>
          ))}
        </View>
      ) : shown.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -6 }}>
          {shown.map((e) => (
            <View key={e.id} style={{ width: `${100 / cols}%`, padding: 6 }}>
              <EventCard event={e} onPress={() => openEvent(e.id)} />
            </View>
          ))}
        </View>
      ) : (
        <Empty
          icon={q ? 'search' : 'list'}
          title="Nothing in this view"
          body={
            q
              ? 'No events match your search.'
              : 'Adjust filters or run a simulator scenario to populate the ledger.'
          }
        />
      )}
    </ScrollView>
  );
}

function FilterChip({ id, active, label, onPress }) {
  const { C } = useApp();
  const [hover, setHover] = useState(false);
  const isAttention = id === 'attention';
  const fg = active && isAttention ? C.amber : active ? C.text : hover ? C.text : C.muted;
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      accessibilityRole="button"
      accessibilityLabel={label}
      accessibilityState={{ selected: !!active }}
      style={{
        paddingHorizontal: 12,
        paddingVertical: 7,
        borderRadius: 9,
        backgroundColor: active ? C.panel : 'transparent',
        ...(active ? { boxShadow: '0 2px 8px rgba(0,0,0,0.06)' } : {}),
        ...MOTION.fast,
      }}
    >
      <Text style={{ color: fg, fontWeight: active ? '600' : '500', fontSize: 12, fontFamily: FONT.body }}>{label}</Text>
    </Pressable>
  );
}
