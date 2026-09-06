// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, gridCols } from '../theme';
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
        title="Events."
        sub={`${shown.length} shown · ${live === 'live' ? 'live stream' : 'polling'}`}
      />
      <View style={{ position: 'relative', justifyContent: 'center', marginBottom: S[3] + 2 }}>
        <Feather
          name="search"
          size={15}
          color={C.muted2}
          style={{ position: 'absolute', left: S[4], zIndex: 1 }}
        />
        <TextInput
          value={q}
          onChangeText={setQ}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
          placeholder="Search type, source, id, policy…"
          placeholderTextColor={C.muted2}
          style={{
            height: 48,
            borderRadius: R.pill,
            borderWidth: 1,
            borderColor: focused ? C.accent : C.line,
            backgroundColor: C.surface1,
            color: C.text,
            paddingLeft: S[4] + 22,
            paddingRight: S[4],
            fontSize: 13,
            ...MOTION.fast,
          }}
        />
      </View>
      <View style={{ flexDirection: 'row', gap: S[2], flexWrap: 'wrap', marginBottom: S[4] + 2 }}>
        {FILTERS.map(([id, label]) => (
          <FilterChip key={id} id={id} active={eventFilter === id} label={label} onPress={() => setEventFilter(id)} />
        ))}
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
  const fg = active && isAttention ? C.amber : active ? C.accent : C.muted;
  const bg = active && isAttention ? C.amberSoft : active ? C.accentTint : hover ? C.navHover : 'transparent';
  const border = active && isAttention ? C.amber + '55' : active ? C.accent + '44' : 'transparent';
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{
        paddingHorizontal: S[3],
        paddingVertical: S[2],
        borderRadius: R.pill,
        backgroundColor: bg,
        borderWidth: active ? 1 : 0,
        borderColor: border,
        ...MOTION.fast,
      }}
    >
      <Text style={{ color: fg, fontWeight: '700', fontSize: 11, letterSpacing: 0.3 }}>{label.toUpperCase()}</Text>
    </Pressable>
  );
}
