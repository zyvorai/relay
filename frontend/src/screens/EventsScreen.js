// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { MOTION, S, staggerIn } from '../theme';
import { useApp } from '../state/AppContext';
import { EventCard } from '../components/EventCard';
import { Empty, SectionTitle, SkeletonCard } from '../components/UI';
import { filterEvents } from '../utils/reliability.mjs';

const FILTERS = [
  ['all', 'All'],
  ['attention', 'Attention'],
  ['critical', 'Critical'],
  ['awaiting_ack', 'Awaiting ACK'],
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
  const cols = width > 1200 ? 3 : width > 760 ? 2 : 1;

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <SectionTitle
        eyebrow="Reliability ledger"
        title="Events"
        right={
          <Text style={{ color: C.muted, fontSize: 11 }}>
            {shown.length} shown · {live === 'live' ? 'live' : 'poll'}
          </Text>
        }
      />
      <TextInput
        value={q}
        onChangeText={setQ}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
        placeholder="Search type, source, id, policy…"
        placeholderTextColor={C.muted2}
        style={{
          height: 44,
          borderRadius: 12,
          borderWidth: 1,
          borderColor: focused ? C.accent : C.line,
          backgroundColor: C.panel,
          color: C.text,
          paddingHorizontal: S[3] + 2,
          fontSize: 13,
          marginBottom: S[3] + 2,
          ...MOTION.fast,
        }}
      />
      <View style={{ flexDirection: 'row', gap: S[2], flexWrap: 'wrap', marginBottom: S[4] + 2 }}>
        {FILTERS.map(([id, label]) => (
          <FilterChip key={id} active={eventFilter === id} label={label} onPress={() => setEventFilter(id)} />
        ))}
      </View>
      {loading && !shown.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -6 }}>
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <View key={i} style={{ width: `${100 / cols}%`, padding: 6 }}>
              <SkeletonCard style={staggerIn(i)} />
            </View>
          ))}
        </View>
      ) : shown.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -6 }}>
          {shown.map((e, i) => (
            <View key={e.id} style={{ width: `${100 / cols}%`, padding: 6 }}>
              <EventCard event={e} onPress={() => openEvent(e.id)} style={staggerIn(i)} />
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

function FilterChip({ active, label, onPress }) {
  const { C } = useApp();
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={{
        paddingHorizontal: S[3],
        paddingVertical: S[2],
        borderRadius: 99,
        backgroundColor: active ? C.accent : hover ? C.panel3 : C.panel,
        borderWidth: 1,
        borderColor: active ? C.accent : C.line,
        ...MOTION.fast,
      }}
    >
      <Text style={{ color: active ? '#FFFFFF' : C.muted, fontWeight: '800', fontSize: 11 }}>{label.toUpperCase()}</Text>
    </Pressable>
  );
}
