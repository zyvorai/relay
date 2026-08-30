// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, S, theatreEnter } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Empty, SkeletonCard } from '../components/UI';
import { GlassPanel } from '../components/GlassKit';
import { EventCard } from '../components/EventCard';
import { ControlLoopRings, dashboardRingsFromData } from '../components/dashboard/ControlLoopRings';
import { PriorityActionCard, StatusRibbon } from '../components/dashboard/DashboardHero';
import { EventCapsuleStrip, MetricTile, ProviderHealthRow, SignalBar } from '../components/dashboard/DashboardMetrics';
import { PageHeader } from '../components/PageHeader';
import { integrityScore, pct } from '../utils/reliability.mjs';

export function DashboardScreen() {
  const { width } = useWindowDimensions();
  const { C, dashboard: d, openEvent, simulate, loading, goEvents, attention, scenarios, isAdmin, setScreen, live, ready } =
    useApp();
  const wide = width > 1050;
  const events = d?.recent_events || [];
  const score = d ? integrityScore(d) : null;
  const rings = useMemo(() => (d ? dashboardRingsFromData(d, C) : []), [d, C]);
  const enabledScenarios = scenarios.filter((s) => s.enabled);
  const primaryScenario = enabledScenarios[0];
  const secondaryScenario =
    enabledScenarios.find((s) => s.tag === 'PROVIDER FAILURE') ||
    enabledScenarios.find((s) => s.id !== primaryScenario?.id);

  const ringFilterMap = {
    accept: 'all',
    notify: 'attention',
    ack: 'awaiting_ack',
    act: 'critical',
    verify: 'verified',
    queue: 'failed',
  };

  const integrityLine =
    score != null
      ? `Integrity ${Math.round(score)}% — ${attention.total ? 'attention items open' : 'loop within tolerance'}.`
      : undefined;

  function openEventsFilter(filter) {
    goEvents(filter);
    setScreen('events');
  }

  const simulateActions = (
    <>
      {primaryScenario ? (
        <Button
          title={`simulate: ${primaryScenario.label}`}
          onPress={() => simulate(primaryScenario.id)}
          disabled={loading}
          compact
        />
      ) : isAdmin ? (
        <Button title="Set up first event type" onPress={() => setScreen('onboarding')} compact />
      ) : null}
      {secondaryScenario ? (
        <Button
          title={`simulate: ${secondaryScenario.label}`}
          kind="secondary"
          onPress={() => simulate(secondaryScenario.id)}
          disabled={loading}
          compact
        />
      ) : null}
    </>
  );

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <StatusRibbon
        attention={attention}
        live={live}
        ready={ready}
        integrityLine={integrityLine}
        onChipPress={openEventsFilter}
        actions={simulateActions}
      />

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[3], marginBottom: S[2] }}>
        {attention.esc > 0 ? (
          <PriorityActionCard
            C={C}
            priority={2}
            tone="escalated"
            icon="alert-triangle"
            title={`${attention.esc} escalated event${attention.esc > 1 ? 's' : ''}`}
            body="Escalated events bypass normal ACK windows — review immediately."
            actionLabel="View escalated"
            onPress={() => goEvents('escalated')}
          />
        ) : null}
        {attention.dlq > 0 ? (
          <PriorityActionCard
            C={C}
            priority={1}
            tone="critical"
            icon="archive"
            title={`${attention.dlq} job${attention.dlq > 1 ? 's' : ''} in DLQ`}
            body="Dead-lettered jobs need replay or resolution before the loop can recover."
            actionLabel="Open DLQ"
            onPress={() => setScreen('dlq')}
          />
        ) : null}
        {attention.ack > 0 && !attention.esc ? (
          <PriorityActionCard
            C={C}
            priority={2}
            tone="attention"
            icon="check-circle"
            title={`${attention.ack} event${attention.ack > 1 ? 's' : ''} awaiting ACK`}
            body="Operators must acknowledge before the control loop can advance to action."
            actionLabel="Open ACK queue"
            onPress={() => goEvents('awaiting_ack')}
          />
        ) : null}
      </View>

      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[3], marginTop: S[4] }}>
        {d == null ? (
          [0, 1, 2, 3].map((i) => <SkeletonCard key={i} style={{ flex: 1, minWidth: 150 }} />)
        ) : (
          <>
            <MetricTile label="Accepted" value={d.accepted_events ?? 0} sub="durably tracked" tone="green" index={0} />
            <MetricTile
              label="Awaiting ACK"
              value={d.awaiting_ack ?? 0}
              sub="operator attention"
              tone={(d.awaiting_ack || 0) > 0 ? 'amber' : 'green'}
              index={1}
            />
            <MetricTile label="Verified" value={d.verified_actions ?? 0} sub="closed loop" tone="blue" index={2} />
            <MetricTile
              label="DLQ"
              value={d.dlq ?? 0}
              sub={(d.dlq || 0) ? 'investigate' : 'clear'}
              tone={(d.dlq || 0) ? 'red' : 'green'}
              index={3}
            />
          </>
        )}
      </View>

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[4] + 2, marginTop: S[5] + 2 }}>
        <View style={{ flex: 1 }}>
          <PageHeader eyebrow="Reliability signals" title="What matters" style={{ marginBottom: S[3] }} />
          <GlassPanel style={{ paddingVertical: S[2], ...theatreEnter(0) }}>
            <SignalBar
              C={C}
              label="Notification provider acceptance"
              value={pct(d?.notification_success || 0)}
              numeric={(d?.notification_success || 0) * 100}
              tone="blue"
            />
            <SignalBar
              C={C}
              label="Event acknowledgement rate"
              value={pct(d?.ack_rate || 0)}
              numeric={d?.ack_rate || 0}
              tone={(d?.ack_rate || 0) > 70 ? 'green' : 'amber'}
            />
            <SignalBar
              C={C}
              label="Duplicate events suppressed"
              value={String(d?.duplicate_suppressed || 0)}
              numeric={Math.min(100, (d?.duplicate_suppressed || 0) * 5)}
              tone="mistBlue"
            />
            <SignalBar
              C={C}
              label="Escalated events"
              value={String(d?.escalated || 0)}
              numeric={Math.min(100, (d?.escalated || 0) * 20)}
              tone={(d?.escalated || 0) ? 'lavender' : 'green'}
              last
            />
          </GlassPanel>
        </View>

        <GlassPanel elevated style={{ flex: 1, minHeight: 280, ...theatreEnter(1) }}>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: S[2] }}>
            <View>
              <Text style={{ color: C.muted, fontSize: 10, fontWeight: '900', letterSpacing: 1 }}>CONTROL LOOP PULSE</Text>
              <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', marginTop: 4, fontFamily: FONT.display }}>
                Integrity {score != null ? `${Math.round(score)}%` : '—'}
              </Text>
            </View>
            <Feather name="activity" size={20} color={C.accent} />
          </View>
          {d ? (
            <ControlLoopRings
              C={C}
              rings={rings.filter((r) => r.id !== 'queue')}
              score={score}
              onRingPress={(ring) => {
                const filter = ringFilterMap[ring.id] || 'all';
                openEventsFilter(filter);
              }}
            />
          ) : (
            <View style={{ height: 200, alignItems: 'center', justifyContent: 'center' }}>
              <Text style={{ color: C.muted }}>Loading telemetry…</Text>
            </View>
          )}
        </GlassPanel>
      </View>

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[4] + 2, marginTop: S[5] + 2 }}>
        <View style={{ flex: 1.45 }}>
          <PageHeader
            eyebrow="Live estate"
            title="Recent reliability events"
            sub={`${d?.active_events || 0} active`}
            style={{ marginBottom: S[3] }}
          />
          {d && events.length ? <EventCapsuleStrip C={C} events={events} onOpen={openEvent} /> : null}
          {d == null ? (
            <View style={{ gap: S[2] + 2 }}>
              {[0, 1, 2].map((i) => (
                <SkeletonCard key={i} />
              ))}
            </View>
          ) : events.length ? (
            <View style={{ gap: S[2] + 2 }}>
              {events.map((e) => (
                <EventCard key={e.id} event={e} onPress={() => openEvent(e.id)} />
              ))}
            </View>
          ) : (
            <Empty title="No events yet" body="Run a simulator scenario to exercise Accept → Notify → Ack → Act → Verify." />
          )}
        </View>
        <View style={{ flex: 1 }}>
          <PageHeader eyebrow="Delivery" title="Provider health" style={{ marginBottom: S[3] }} />
          <GlassPanel>
            {(d?.providers || []).length ? (
              d.providers.map((p, i) => (
                <ProviderHealthRow key={`${p.id}-${i}`} C={C} provider={p} index={i} total={d.providers.length} />
              ))
            ) : (
              <Text style={{ color: C.muted, fontSize: 12 }}>Providers load with the dashboard.</Text>
            )}
          </GlassPanel>
        </View>
      </View>
    </ScrollView>
  );
}
