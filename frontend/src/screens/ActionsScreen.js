// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, gridCols, staggerIn, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, SkeletonCard } from '../components/UI';
import { GlassChip } from '../components/GlassKit';
import { PageHeader } from '../components/PageHeader';
import { ReviewQueue } from '../components/ReviewQueue';
import { ago } from '../utils/reliability.mjs';
import { actionKindLabel, countByState, effectiveActionState, isVerifiableAction } from '../utils/events.mjs';

/** Cross-event list of action intents, with manual verification for operators. */
export function ActionsScreen() {
  const { width } = useWindowDimensions();
  const { C, api, events, openEvent, setError, showToast, confirm, isAdmin } = useApp();
  const [items, setItems] = useState([]);
  const [loaded, setLoaded] = useState(false);
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState(null);
  const cols = gridCols(width, [
    [1400, 3],
    [900, 2],
  ]);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const d = await api.actions();
      setItems(d.items || []);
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

  // The action row keeps state `executed`; verification is recorded on its event.
  const eventStates = useMemo(() => Object.fromEntries((events || []).map((e) => [e.id, e.state])), [events]);
  const rows = useMemo(
    () => items.map((a) => ({ ...a, state: effectiveActionState(a, eventStates[a.event_id]) })),
    [items, eventStates],
  );
  const counts = useMemo(() => countByState(rows), [rows]);

  const verify = async (a, state) => {
    const ok = await confirm(
      state === 'verified' ? 'Mark outcome as verified?' : 'Record verification failure?',
      state === 'verified'
        ? `You are confirming that "${a.command}" on ${a.target} had the expected effect. The event will be marked verified.`
        : `You are recording that "${a.command}" on ${a.target} did not have the expected effect.`,
    );
    if (!ok) return;
    setBusyId(a.id);
    try {
      await api.verifyAction(a.id, state, { source: 'operator-console' });
      await load();
      showToast?.(state === 'verified' ? 'Outcome verified' : 'Failure recorded', state === 'verified' ? 'green' : 'amber');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Safe execution"
        title="Actions"
        sub="Every action intent across events. Outcomes are only final once verified."
        right={<Button title={loading ? '…' : 'Refresh'} kind="secondary" compact onPress={load} />}
      />
      <ReviewQueue />
      {items.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: S[4] }}>
          <GlassChip label={`${items.length} actions`} tone="muted" />
          {Object.entries(counts).map(([state, n]) => (
            <GlassChip key={state} label={`${n} ${state.replaceAll('_', ' ')}`} tone={state === 'verified' ? 'healthy' : state === 'failed' ? 'critical' : state === 'rolled_back' || state === 'rolling_back' ? 'warning' : 'muted'} />
          ))}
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
        <Empty icon="zap" title="No actions yet" body="Approve and execute an action from an event to see it here." />
      ) : (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {rows.map((a, i) => (
            <View key={a.id} style={{ width: `${100 / cols}%`, padding: 7, ...staggerIn(i) }}>
              <Card elevated style={{ height: '100%' }}>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start', gap: 8 }}>
                  <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display, flex: 1 }} numberOfLines={2}>
                    {a.command}
                  </Text>
                  <Badge state={a.state === 'rolled_back' ? 'compensated' : a.state === 'rolling_back' ? 'compensating' : a.state} label={(a.state || 'unknown').replaceAll('_', ' ')} />
                </View>
                {actionKindLabel(a) ? (
                  <Text style={{ color: C.amber, fontSize: 12, fontWeight: '700', marginTop: 4, fontFamily: FONT.body }}>
                    {actionKindLabel(a)} of {a.compensates_action_id}
                  </Text>
                ) : null}
                <Text style={{ color: C.muted, fontSize: 13, marginTop: 4, fontFamily: FONT.body }} numberOfLines={1}>
                  Target: {a.target || '—'}
                </Text>
                <Text style={{ color: C.muted2, fontSize: 12, marginTop: 2, fontFamily: FONT.mono }} numberOfLines={1}>
                  {a.id} · {a.created_at ? ago(a.created_at) : ''}
                </Text>
                {a.error ? <Text style={{ color: C.red, fontSize: 12, marginTop: 6 }}>{a.error}</Text> : null}
                <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[2] + 2, marginTop: S[3] }}>
                  {a.event_id ? <Button title="Open event" icon="external-link" kind="secondary" compact onPress={() => openEvent(a.event_id)} /> : null}
                  {isAdmin && isVerifiableAction(a) ? (
                    <>
                      <Button title="Mark verified" icon="check" compact disabled={busyId === a.id} onPress={() => verify(a, 'verified')} />
                      <Button title="Record failure" icon="x" kind="danger" compact disabled={busyId === a.id} onPress={() => verify(a, 'failed')} />
                    </>
                  ) : null}
                </View>
              </Card>
            </View>
          ))}
        </View>
      )}
    </ScrollView>
  );
}
