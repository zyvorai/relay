// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, S, gridCols, staggerIn } from '../theme';
import { useApp } from '../state/AppContext';
import { EventCard } from '../components/EventCard';
import { Button, Empty, SkeletonCard } from '../components/UI';
import { PageHeader } from '../components/PageHeader';
import { filterEvents } from '../utils/reliability.mjs';
import {
  SEVERITIES,
  SORTS,
  eventsToCsv,
  eventsToJson,
  exportFilename,
  filterBySeverity,
  moveIndex,
  sortEvents,
} from '../utils/events.mjs';
import { downloadText } from '../utils/download';
import { useKeyboardShortcut } from '../hooks/useKeyboardShortcut';

const FILTERS = [
  ['all', 'All'],
  ['attention', 'Attention'],
  ['critical', 'Critical'],
  ['awaiting_ack', 'Awaiting Ack'],
  ['escalated', 'Escalated'],
  ['suppressed', 'Suppressed'],
  ['failed', 'Failed'],
  ['verified', 'Verified'],
];

export function EventsScreen() {
  const { width } = useWindowDimensions();
  const { C, api, events, openEvent, eventFilter, setEventFilter, live, loading, showToast, setError } = useApp();
  const [q, setQ] = useState('');
  const [focused, setFocused] = useState(false);
  const [severity, setSeverity] = useState('all');
  const [sort, setSort] = useState('newest');
  const [limit, setLimit] = useState(100);
  const [extended, setExtended] = useState(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [hi, setHi] = useState(-1);
  const searchRef = useRef(null);

  // Beyond the live window (100), fetch a larger page on demand.
  const base = limit > 100 && extended ? extended : events;
  const shown = useMemo(
    () => sortEvents(filterBySeverity(filterEvents(base, eventFilter, q), severity), sort),
    [base, eventFilter, q, severity, sort],
  );
  const mayHaveMore = base.length >= limit;

  const loadMore = useCallback(async () => {
    const next = limit + 100;
    setLoadingMore(true);
    try {
      const d = await api.events(next);
      setExtended(d.items || []);
      setLimit(next);
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setLoadingMore(false);
    }
  }, [api, limit, setError]);

  const [exportingAll, setExportingAll] = useState(false);
  const exportAll = useCallback(async () => {
    setExportingAll(true);
    try {
      const { text, filename, count } = await api.exportEvents({ format: 'csv', severity });
      const ok = downloadText(filename, text, 'text/csv');
      showToast?.(ok ? `Exported ${count || 'all'} events as CSV` : 'Export is only available in the browser', ok ? 'green' : 'amber');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setExportingAll(false);
    }
  }, [api, severity, showToast, setError]);

  const exportAs = useCallback(
    (kind) => {
      if (!shown.length) return;
      const ok =
        kind === 'csv'
          ? downloadText(exportFilename('revati-events', 'csv'), eventsToCsv(shown), 'text/csv')
          : downloadText(exportFilename('revati-events', 'json'), eventsToJson(shown), 'application/json');
      showToast?.(ok ? `Exported ${shown.length} events as ${kind.toUpperCase()}` : 'Export is only available in the browser', ok ? 'green' : 'amber');
    },
    [shown, showToast],
  );

  // Keyboard: "/" focuses search, j/k move the highlighted card, Enter opens it.
  const focusSearch = useCallback(() => searchRef.current?.focus?.(), []);
  const down = useCallback(() => setHi((i) => moveIndex(i, shown.length, 1)), [shown.length]);
  const up = useCallback(() => setHi((i) => moveIndex(i, shown.length, -1)), [shown.length]);
  const openHi = useCallback(() => {
    // Don't hijack Enter while a button/link has focus (it activates that control).
    const el = typeof document !== 'undefined' ? document.activeElement : null;
    if (el && el !== document.body && el.closest?.('[role=button],[role=link],a,button')) return;
    if (hi >= 0 && shown[hi]) openEvent(shown[hi].id);
  }, [hi, shown, openEvent]);
  useKeyboardShortcut({ key: '/', handler: focusSearch });
  useKeyboardShortcut({ key: 'j', handler: down });
  useKeyboardShortcut({ key: 'k', handler: up });
  useKeyboardShortcut({ key: 'Enter', handler: openHi });
  useEffect(() => {
    setHi(-1);
  }, [eventFilter, q, severity, sort]);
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
        sub={`${shown.length} shown · ${live === 'live' ? 'live stream' : 'polling'} · press / to search, j/k to move`}
        right={
          <View style={{ flexDirection: 'row', gap: 8 }}>
            <Button title={exportingAll ? 'Exporting…' : 'Export all'} icon="download" kind="secondary" compact disabled={exportingAll} onPress={exportAll} />
            <Button title="Export CSV" icon="download" kind="secondary" compact disabled={!shown.length} onPress={() => exportAs('csv')} />
            <Button title="JSON" icon="download" kind="secondary" compact disabled={!shown.length} onPress={() => exportAs('json')} />
          </View>
        }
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
            ref={searchRef}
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
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 14, marginBottom: S[4] }}>
        <ChipGroup
          label="Severity"
          options={[['all', 'Any'], ...SEVERITIES.map((s) => [s, s[0].toUpperCase() + s.slice(1)])]}
          value={severity}
          onChange={setSeverity}
        />
        <ChipGroup label="Sort" options={SORTS} value={sort} onChange={setSort} />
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
          {shown.map((e, i) => (
            <View
              key={e.id}
              style={{
                width: `${100 / cols}%`,
                padding: 6,
                ...staggerIn(i),
              }}
            >
              <View style={{ borderRadius: 20, borderWidth: 2, borderColor: i === hi ? C.accent : 'transparent' }}>
                <EventCard event={e} onPress={() => openEvent(e.id)} />
              </View>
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
      {shown.length && mayHaveMore ? (
        <View style={{ alignItems: 'center', marginTop: S[5] }}>
          <Button title={loadingMore ? 'Loading…' : `Load more (showing ${base.length})`} kind="secondary" disabled={loadingMore} onPress={loadMore} />
        </View>
      ) : null}
    </ScrollView>
  );
}

/** Small labelled single-select chip row (used for severity and sort). */
function ChipGroup({ label, options, value, onChange }) {
  const { C } = useApp();
  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
      <Text style={{ color: C.muted, fontSize: 12, fontWeight: '600', fontFamily: FONT.body }}>{label}</Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 2, padding: 3, borderRadius: 12, backgroundColor: C.surface1, borderWidth: 1, borderColor: C.line }}>
        {options.map(([id, text]) => (
          <FilterChip key={id} id={id} active={value === id} label={text} onPress={() => onChange(id)} />
        ))}
      </View>
    </View>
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
