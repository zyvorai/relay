// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Overview: is anything waiting for a person, how quickly it is being handled, what just happened.

import React from 'react';
import { Pressable, ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Hero, Nudge, Panel, PanelTitle, calmColumn } from '../components/Calm';
import { InsightsPanel } from '../components/dashboard/InsightsPanel';
import { Button } from '../components/UI';
import { ago } from '../utils/reliability.mjs';

const plural = (n, one, many) => (n === 1 ? `1 ${one}` : `${n} ${many}`);

export function DashboardScreen() {
  const { width } = useWindowDimensions();
  const { C, dashboard: d, openEvent, simulate, loading, goEvents, attention, scenarios, isAdmin, setScreen } = useApp();
  const events = (d?.recent_events || []).slice(0, 6);
  const providers = d?.providers || [];
  const unhealthy = providers.filter((p) => p.state !== 'healthy');
  const scenario = scenarios.find((s) => s.enabled);

  // Most urgent first; only one is shown.
  const next = attention.dlq
    ? { title: `${plural(attention.dlq, 'job has', 'jobs have')} stopped retrying.`, body: 'Replay or resolve them so their events can finish.', action: 'Open DLQ', go: () => setScreen('dlq') }
    : attention.esc
      ? { title: `${plural(attention.esc, 'event has', 'events have')} escalated.`, body: 'Nobody answered in time.', action: 'View escalated', go: () => goEvents('escalated') }
      : attention.ack
        ? { title: `${plural(attention.ack, 'event is', 'events are')} waiting for an answer.`, body: 'Acknowledge them before anything can act.', action: 'Open them', go: () => goEvents('awaiting_ack') }
        : null;

  return (
    <ScrollView contentContainerStyle={calmColumn(width > 1050 ? S[6] : S[4] + 2)}>
      <Hero
        status={d == null ? 'Loading' : next ? 'Someone is needed' : 'Nothing is waiting'}
        tone={d == null || next ? 'amber' : 'green'}
        title="Overview"
        sub={d == null ? undefined : `${plural(d.accepted_events ?? 0, 'event', 'events')} accepted. ${plural(d.verified_actions ?? 0, 'action', 'actions')} proven to have worked.`}
      />

      {next ? <Nudge title={next.title} body={next.body} action={next.action} onPress={next.go} /> : null}

      <InsightsPanel />

      <Panel accessibilityLabel="Latest events">
        <PanelTitle>Latest events</PanelTitle>
        {d != null && !events.length ? (
          <Text style={{ color: C.muted, fontSize: 16 }}>Nothing yet. Send an event and it will appear here.</Text>
        ) : null}
        {events.map((e) => (
          <Pressable
            key={e.id}
            onPress={() => openEvent(e.id)}
            accessibilityRole="button"
            accessibilityLabel={`Open event ${e.type}`}
            style={{ flexDirection: 'row', alignItems: 'center', gap: S[4], paddingVertical: S[4], borderTopWidth: 1, borderTopColor: C.line }}
          >
            <View style={{ flex: 1, minWidth: 0 }}>
              <Text numberOfLines={1} style={{ color: C.text, fontSize: 17, fontFamily: FONT.body }}>{e.type}</Text>
              <Text numberOfLines={1} style={{ color: C.muted, fontSize: 13, marginTop: 2 }}>{[e.source, e.created_at ? ago(e.created_at) : ''].filter(Boolean).join(' · ')}</Text>
            </View>
            <Text style={{ color: C.muted, fontSize: 15 }}>{(e.state || '').replaceAll('_', ' ')}</Text>
          </Pressable>
        ))}
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[2], marginTop: S[3] }}>
          {events.length ? <Button title="All events" kind="secondary" compact onPress={() => setScreen('events')} /> : null}
          {scenario ? (
            <Button title="Send a test event" kind="secondary" compact disabled={loading} onPress={() => simulate(scenario.id)} />
          ) : isAdmin ? (
            <Button title="Set up first event type" compact onPress={() => setScreen('onboarding')} />
          ) : null}
        </View>
      </Panel>

      {providers.length ? (
        <Text style={{ color: unhealthy.length ? C.amber : C.muted, fontSize: 14, textAlign: 'center', marginTop: S[2] }}>
          {unhealthy.length
            ? `Delivery problem: ${unhealthy.map((p) => p.id).join(', ')}`
            : `All ${providers.length} delivery providers are healthy.`}
        </Text>
      ) : null}
    </ScrollView>
  );
}
