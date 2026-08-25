import React, { useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { C } from '../theme';
import { useApp } from '../state/AppContext';
import { EventCard } from '../components/EventCard';
import { Empty, SectionTitle } from '../components/UI';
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
  const { events, openEvent, eventFilter, setEventFilter, live } = useApp();
  const [q, setQ] = useState('');
  const shown = useMemo(() => filterEvents(events, eventFilter, q), [events, eventFilter, q]);
  const cols = width > 1200 ? 3 : width > 760 ? 2 : 1;

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? 28 : 18, paddingBottom: 100 }}>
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
        placeholder="Search type, source, id, policy…"
        placeholderTextColor={C.muted2}
        style={{
          height: 44,
          borderRadius: 12,
          borderWidth: 1,
          borderColor: C.line,
          backgroundColor: C.panel,
          color: C.text,
          paddingHorizontal: 14,
          fontSize: 13,
          marginBottom: 14,
        }}
      />
      <View style={{ flexDirection: 'row', gap: 8, flexWrap: 'wrap', marginBottom: 18 }}>
        {FILTERS.map(([id, label]) => {
          const on = eventFilter === id;
          return (
            <Pressable
              key={id}
              onPress={() => setEventFilter(id)}
              style={{
                paddingHorizontal: 12,
                paddingVertical: 8,
                borderRadius: 99,
                backgroundColor: on ? C.green : C.panel,
                borderWidth: 1,
                borderColor: on ? C.green : C.line,
              }}
            >
              <Text style={{ color: on ? C.black : C.muted, fontWeight: '800', fontSize: 11 }}>
                {label.toUpperCase()}
              </Text>
            </Pressable>
          );
        })}
      </View>
      {shown.length ? (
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
