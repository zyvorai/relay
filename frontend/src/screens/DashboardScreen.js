// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, R, S, theatreEnter } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Dot, Empty, SectionTitle, SkeletonCard } from '../components/UI';
import { GlassPanel } from '../components/GlassKit';
import { EventCard } from '../components/EventCard';
import { ControlLoopRings, dashboardRingsFromData } from '../components/dashboard/ControlLoopRings';
import { DashboardHero, PriorityActionCard, StatusRibbon } from '../components/dashboard/DashboardHero';
import { EventCapsuleStrip, MetricTile, ProviderHealthRow, SignalBar } from '../components/dashboard/DashboardMetrics';
import { integrityScore, pct } from '../utils/reliability.mjs';

export function DashboardScreen() {
  const { width } = useWindowDimensions();
  const { C, mode, dashboard: d, openEvent, simulate, loading, goEvents, attention, scenarios, isAdmin, setScreen, live, ready } =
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

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <StatusRibbon
        attention={attention}
        live={live}
        ready={ready}
        integrityLine={integrityLine}
        onChipPress={openEventsFilter}
      />

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[4] + 2 }}>
        <View style={{ flex: wide ? 1.55 : 1, position: 'relative' }}>
          <View
            style={{
              position: 'absolute',
              top: -20,
              left: -40,
              width: 280,
              height: 280,
              borderRadius: 140,
              backgroundColor: C.mistBlueSoft,
              opacity: mode === 'dark' ? 0.08 : 0.5,
              filter: 'blur(60px)',
              pointerEvents: 'none',
            }}
          />
          <View
            style={{
              position: 'absolute',
              bottom: -30,
              right: -20,
              width: 200,
              height: 200,
              borderRadius: 100,
              backgroundColor: C.lavenderSoft,
              opacity: mode === 'dark' ? 0.06 : 0.45,
              filter: 'blur(50px)',
              pointerEvents: 'none',
            }}
          />
          <DashboardHero score={score} attention={attention} wide={wide}>
            <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start' }}>
              <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
                <Dot tone={attention.total ? 'amber' : 'green'} pulse={!attention.total} />
                <Text style={{ color: C.accent, fontWeight: '900', fontSize: 10, letterSpacing: 1.3 }}>
                  CONTROL LOOP {attention.total ? 'NEEDS ATTENTION' : 'HEALTHY'}
                </Text>
              </View>
              <Badge state={attention.total ? 'awaiting_ack' : 'verified'} label={attention.total ? 'ATTENTION' : 'LIVE'} />
            </View>
            <Text
              style={{
                color: C.text,
                fontSize: wide ? 34 : 28,
                fontWeight: '700',
                letterSpacing: -1.2,
                maxWidth: 620,
                marginTop: S[4],
                fontFamily: FONT.display,
              }}
            >
              Reliability you can prove, not just hope for.
            </Text>
            <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 560, marginTop: S[2] }}>
              Every event tracked from acceptance through verification — with live control-loop telemetry.
            </Text>
            <View style={{ flexDirection: 'row', gap: 10, marginTop: S[4], flexWrap: 'wrap' }}>
              {primaryScenario ? (
                <Button
                  title={`SIMULATE: ${primaryScenario.label.toUpperCase()}`}
                  onPress={() => simulate(primaryScenario.id)}
                  disabled={loading}
                />
              ) : isAdmin ? (
                <Button title="SET UP YOUR FIRST EVENT TYPE" onPress={() => setScreen('onboarding')} />
              ) : (
                <Text style={{ color: C.muted, fontSize: 12 }}>No scenarios configured yet — ask an admin.</Text>
              )}
              {secondaryScenario ? (
                <Button
                  title={`SIMULATE: ${secondaryScenario.label.toUpperCase()}`}
                  kind="secondary"
                  tone="mistBlue"
                  onPress={() => simulate(secondaryScenario.id)}
                  disabled={loading}
                />
              ) : null}
            </View>
          </DashboardHero>
        </View>

        <GlassPanel elevated style={{ flex: 1, minHeight: 280, ...theatreEnter(1) }}>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: S[2] }}>
            <View>
              <Text style={{ color: C.muted, fontSize: 10, fontWeight: '900', letterSpacing: 1 }}>CONTROL LOOP PULSE</Text>
              <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', marginTop: 4, fontFamily: FONT.display }}>
                Stage headroom rings
              </Text>
            </View>
            <Feather name="activity" size={20} color={C.accent} />
          </View>
          {d ? (
            <ControlLoopRings
              C={C}
              rings={rings}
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

      {attention.dlq > 0 ? (
        <PriorityActionCard
          C={C}
          priority={1}
          icon="archive"
          title={`${attention.dlq} job${attention.dlq > 1 ? 's' : ''} in DLQ`}
          body="Dead-lettered jobs need replay or resolution before the loop can recover."
          actionLabel="Open DLQ"
          onPress={() => setScreen('dlq')}
        />
      ) : null}
      {attention.ack > 0 ? (
        <PriorityActionCard
          C={C}
          priority={2}
          icon="check-circle"
          title={`${attention.ack} event${attention.ack > 1 ? 's' : ''} awaiting ACK`}
          body="Operators must acknowledge before the control loop can advance to action."
          actionLabel="Open ACK queue"
          onPress={() => goEvents('awaiting_ack')}
        />
      ) : null}
      {attention.esc > 0 ? (
        <PriorityActionCard
          C={C}
          priority={2}
          icon="alert-triangle"
          title={`${attention.esc} escalated event${attention.esc > 1 ? 's' : ''}`}
          body="Escalated events bypass normal ACK windows — review immediately."
          actionLabel="View escalated"
          onPress={() => goEvents('escalated')}
        />
      ) : null}

      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12, marginTop: S[5] }}>
        {d == null ? (
          [0, 1, 2, 3].map((i) => <SkeletonCard key={i} style={{ flex: 1, minWidth: 150 }} />)
        ) : (
          <>
            <MetricTile label="Accepted" value={d.accepted_events ?? 0} sub="durably tracked" tone="blue" index={0} />
            <MetricTile
              label="Awaiting ACK"
              value={d.awaiting_ack ?? 0}
              sub="operator attention"
              tone={(d.awaiting_ack || 0) > 0 ? 'amber' : 'green'}
              index={1}
            />
            <MetricTile label="Verified" value={d.verified_actions ?? 0} sub="closed loop" tone="sage" index={2} />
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

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: 18, marginTop: 24 }}>
        <View style={{ flex: 1.45 }}>
          <SectionTitle
            eyebrow="Live estate"
            title="Recent reliability events"
            right={<Text style={{ color: C.muted, fontSize: 11 }}>{d?.active_events || 0} active</Text>}
          />
          {d && events.length ? <EventCapsuleStrip C={C} events={events} onOpen={openEvent} /> : null}
          {d == null ? (
            <View style={{ gap: 10 }}>
              {[0, 1, 2].map((i) => (
                <SkeletonCard key={i} />
              ))}
            </View>
          ) : events.length ? (
            <View style={{ gap: 10 }}>
              {events.map((e) => (
                <EventCard key={e.id} event={e} onPress={() => openEvent(e.id)} />
              ))}
            </View>
          ) : (
            <Empty title="No events yet" body="Run a simulator scenario to exercise Accept → Notify → Ack → Act → Verify." />
          )}
        </View>
        <View style={{ flex: 1 }}>
          <SectionTitle eyebrow="Delivery" title="Provider health" />
          <GlassPanel>
            {(d?.providers || []).length ? (
              d.providers.map((p, i) => (
                <ProviderHealthRow key={`${p.id}-${i}`} C={C} provider={p} index={i} total={d.providers.length} />
              ))
            ) : (
              <Text style={{ color: C.muted, fontSize: 12 }}>Providers load with the dashboard.</Text>
            )}
          </GlassPanel>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Reliability signals" title="What matters" />
            <GlassPanel style={{ paddingVertical: S[2] }}>
              <SignalBar
                C={C}
                label="Notification provider acceptance"
                value={pct(d?.notification_success || 0)}
                numeric={(d?.notification_success || 0) * 100}
                tone="mistBlue"
              />
              <SignalBar
                C={C}
                label="Event acknowledgement rate"
                value={pct(d?.ack_rate || 0)}
                numeric={d?.ack_rate || 0}
                tone={(d?.ack_rate || 0) > 70 ? 'lavender' : 'amber'}
              />
              <SignalBar
                C={C}
                label="Duplicate events suppressed"
                value={String(d?.duplicate_suppressed || 0)}
                numeric={Math.min(100, (d?.duplicate_suppressed || 0) * 5)}
                tone="blue"
              />
              <SignalBar
                C={C}
                label="Escalated events"
                value={String(d?.escalated || 0)}
                numeric={Math.min(100, (d?.escalated || 0) * 20)}
                tone={(d?.escalated || 0) ? 'amber' : 'green'}
                last
              />
            </GlassPanel>
          </View>
        </View>
      </View>
    </ScrollView>
  );
}
