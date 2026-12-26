// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { Pressable, ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, S, gridCols, staggerIn, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Empty, SkeletonCard } from '../components/UI';
import { PageHeader } from '../components/PageHeader';
import { DLQStoreCard } from '../components/StoreCard';
import { filterDlq, pruneSelection, selectionState, toggleAll, toggleId } from '../utils/events.mjs';

export function DLQScreen() {
  const { width } = useWindowDimensions();
  const { C, api, setError, showToast, confirm } = useApp();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [busyId, setBusyId] = useState(null);
  const [bulkBusy, setBulkBusy] = useState(false);
  const [q, setQ] = useState('');
  const [selected, setSelected] = useState([]);
  const wide = width > 900;
  const cols = gridCols(width);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const d = await api.dlq();
      const next = d.items || [];
      setItems(next);
      setSelected((sel) => pruneSelection(sel, next.map((j) => j.id)));
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setLoading(false);
      setLoaded(true);
    }
  }, [api, setError]);

  useEffect(() => {
    load();
  }, [load]);

  const shown = useMemo(() => filterDlq(items, q), [items, q]);
  const shownIds = useMemo(() => shown.map((j) => j.id), [shown]);
  const allState = selectionState(selected, shownIds);

  const replay = async (id) => {
    setBusyId(id);
    try {
      await api.replayDLQ(id);
      await load();
      showToast?.('Job queued for replay', 'blue');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setBusyId(null);
    }
  };
  const resolve = async (id) => {
    if (!(await confirm('Resolve job?', 'This drops it from the dead letter queue without retrying.'))) return;
    setBusyId(id);
    try {
      await api.resolveDLQ(id);
      await load();
      showToast?.('Job resolved', 'green');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setBusyId(null);
    }
  };

  // Bulk actions run one at a time so a single failure doesn't hide the rest.
  const bulk = async (kind) => {
    const ids = selected.filter((id) => shownIds.includes(id));
    if (!ids.length) return;
    if (kind === 'resolve') {
      const ok = await confirm(
        `Resolve ${ids.length} job${ids.length === 1 ? '' : 's'}?`,
        'This drops them from the dead letter queue without retrying. It cannot be undone.',
      );
      if (!ok) return;
    }
    setBulkBusy(true);
    let done = 0;
    let failed = 0;
    for (const id of ids) {
      try {
        if (kind === 'replay') await api.replayDLQ(id);
        else await api.resolveDLQ(id);
        done += 1;
      } catch (e) {
        failed += 1;
      }
    }
    await load();
    setBulkBusy(false);
    const verb = kind === 'replay' ? 'queued for replay' : 'resolved';
    showToast?.(failed ? `${done} ${verb}, ${failed} failed` : `${done} job${done === 1 ? '' : 's'} ${verb}`, failed ? 'amber' : kind === 'replay' ? 'blue' : 'green');
  };

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: wide ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Recovery queue"
        title="DLQ"
        sub="Dead-lettered jobs need replay or resolution before the loop can recover."
        right={<Button title={loading ? '…' : 'Refresh'} kind="secondary" compact onPress={load} />}
      />
      {items.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', gap: 10, marginBottom: S[4] }}>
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
              borderColor: C.line,
              backgroundColor: C.panel,
              paddingHorizontal: 12,
            }}
          >
            <Feather name="search" size={13} color={C.muted2} />
            <TextInput
              accessibilityLabel="Search dead-lettered jobs"
              value={q}
              onChangeText={setQ}
              placeholder="Search jobs, errors, events…"
              placeholderTextColor={C.muted2}
              style={{ flex: 1, height: 38, borderWidth: 0, backgroundColor: 'transparent', color: C.text, fontSize: 13, outlineStyle: 'none', fontFamily: FONT.body }}
            />
          </View>
          <Pressable
            onPress={() => setSelected(toggleAll(selected, shownIds))}
            accessibilityRole="checkbox"
            accessibilityLabel="Select all shown jobs"
            aria-checked={allState === 'all' ? 'true' : allState === 'some' ? 'mixed' : 'false'}
            style={{ flexDirection: 'row', alignItems: 'center', gap: 8, paddingHorizontal: 8, height: 40, ...MOTION.fast }}
          >
            <Feather name={allState === 'all' ? 'check-square' : allState === 'some' ? 'minus-square' : 'square'} size={16} color={allState === 'none' ? C.muted : C.accent} />
            <Text style={{ color: C.text, fontSize: 13, fontFamily: FONT.body }}>
              {selected.length ? `${selected.length} selected` : 'Select all'}
            </Text>
          </Pressable>
          {selected.length ? (
            <View style={{ flexDirection: 'row', gap: 8 }}>
              <Button title="Replay selected" icon="refresh-cw" compact disabled={bulkBusy} onPress={() => bulk('replay')} />
              <Button title="Resolve selected" icon="check" kind="danger" compact disabled={bulkBusy} onPress={() => bulk('resolve')} />
            </View>
          ) : null}
        </View>
      ) : null}
      {!loaded ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {[0, 1, 2].map((i) => (
            <View key={i} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <SkeletonCard />
            </View>
          ))}
        </View>
      ) : !items.length ? (
        <Empty icon="archive" title="DLQ empty" body="No dead-lettered jobs for this tenant." />
      ) : !shown.length ? (
        <Empty icon="search" title="No matching jobs" body="No dead-lettered jobs match your search." />
      ) : (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {shown.map((j, i) => {
            const on = selected.includes(j.id);
            return (
              <View key={j.id} style={{ width: `${100 / cols}%`, padding: 7, ...staggerIn(i) }}>
                <DLQStoreCard job={j} style={{ height: '100%' }}>
                  <Pressable
                    onPress={() => setSelected(toggleId(selected, j.id))}
                    accessibilityRole="checkbox"
                    accessibilityLabel={`Select job ${j.id}`}
                    accessibilityState={{ checked: on }}
                    style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginBottom: S[2] + 2 }}
                  >
                    <Feather name={on ? 'check-square' : 'square'} size={15} color={on ? C.accent : C.muted} />
                    <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }}>{on ? 'Selected' : 'Select'}</Text>
                  </Pressable>
                  <View style={{ flexDirection: 'row', gap: S[2] + 2 }}>
                    <Button title="Replay" icon="refresh-cw" compact disabled={busyId === j.id || bulkBusy} onPress={() => replay(j.id)} />
                    <Button title="Resolve" icon="check" kind="danger" compact disabled={busyId === j.id || bulkBusy} onPress={() => resolve(j.id)} />
                  </View>
                </DLQStoreCard>
              </View>
            );
          })}
        </View>
      )}
    </ScrollView>
  );
}
