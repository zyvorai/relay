// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, staggerIn } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Dot, Empty, Metric, SectionTitle, SkeletonCard } from '../components/UI';
import { EventCard } from '../components/EventCard';
import { integrityScore, pct } from '../utils/reliability.mjs';

export function DashboardScreen() {
  const { width } = useWindowDimensions();
  const { C, dashboard: d, openEvent, simulate, loading, goEvents, attention, scenarios, isAdmin, setScreen } = useApp();
  const wide = width > 1050;
  const events = d?.recent_events || [];
  const score = d ? integrityScore(d) : null;
  const enabledScenarios = scenarios.filter((s) => s.enabled);
  const primaryScenario = enabledScenarios[0];
  const secondaryScenario =
    enabledScenarios.find((s) => s.tag === 'PROVIDER FAILURE') ||
    enabledScenarios.find((s) => s.id !== primaryScenario?.id);

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[4] + 2 }}>
        <Card elevated style={{ flex: 1.6, minHeight: 245, padding: S[6] - 4 }}>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start' }}>
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
              <Dot tone={attention.total ? 'amber' : 'green'} />
              <Text style={{ color: C.accent, fontWeight: '900', fontSize: 10, letterSpacing: 1.3 }}>
                CONTROL LOOP {attention.total ? 'NEEDS ATTENTION' : 'HEALTHY'}
              </Text>
            </View>
            <Badge state={attention.total ? 'awaiting_ack' : 'verified'} label={attention.total ? 'ATTENTION' : 'LIVE'} />
          </View>
          <Text
            style={{
              color: C.text,
              fontSize: wide ? 37 : 30,
              fontWeight: '700',
              letterSpacing: -1.3,
              maxWidth: 650,
              marginTop: 28,
              fontFamily: FONT.display,
            }}
          >
            Reliability you can prove, not just hope for.
          </Text>
          <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 620, marginTop: 12 }}>
            Relay follows every event from durable acceptance through notification, acknowledgement, action and
            verification.
          </Text>
          <View style={{ flexDirection: 'row', gap: 10, marginTop: 24, flexWrap: 'wrap' }}>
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
                onPress={() => simulate(secondaryScenario.id)}
                disabled={loading}
              />
            ) : null}
          </View>
        </Card>
        <Card style={{ flex: 1, minHeight: 245 }}>
          <Text style={{ color: C.muted, fontSize: 10, fontWeight: '900', letterSpacing: 1 }}>
            CONTROL LOOP INTEGRITY
          </Text>
          <Text style={{ color: C.text, fontSize: 58, fontWeight: '800', letterSpacing: -3, marginTop: 14, fontFamily: FONT.display }}>
            {score == null ? '—' : score.toFixed(1)}
            <Text style={{ fontSize: 22, color: C.green }}>%</Text>
          </Text>
          <Text style={{ color: C.muted, fontSize: 12, marginTop: 3 }}>
            Based on accepted events, DLQ and verified outcomes
          </Text>
          <View style={{ height: 8, borderRadius: 8, backgroundColor: C.line, marginTop: 28, overflow: 'hidden' }}>
            <View
              style={{
                height: '100%',
                width: `${score == null ? 0 : Math.max(4, score)}%`,
                backgroundColor: score != null && score < 95 ? C.amber : C.green,
                borderRadius: 8,
                transitionProperty: 'width, background-color',
                transitionDuration: '400ms',
                transitionTimingFunction: 'cubic-bezier(.4,0,.2,1)',
              }}
            />
          </View>
          <View style={{ flexDirection: 'row', justifyContent: 'space-between', marginTop: 10 }}>
            <Text style={{ color: C.muted2, fontSize: 10 }}>DEGRADED</Text>
            <Text style={{ color: C.green, fontSize: 10, fontWeight: '800' }}>VERIFIABLE</Text>
          </View>
        </Card>
      </View>

      {attention.total > 0 ? (
        <Card style={{ marginTop: 18, backgroundColor: C.amberSoft, borderColor: C.amber + '44' }}>
          <Text style={{ color: C.amber, fontSize: 10, fontWeight: '900', letterSpacing: 1.2 }}>NEEDS ATTENTION</Text>
          <Text style={{ color: C.text, fontSize: 16, fontWeight: '800', marginTop: 8 }}>
            {attention.ack} awaiting ACK · {attention.esc} escalated · {attention.dlq} DLQ
          </Text>
          <View style={{ flexDirection: 'row', gap: 10, marginTop: 14, flexWrap: 'wrap' }}>
            {attention.ack > 0 ? (
              <Button title="OPEN ACK QUEUE" kind="secondary" compact onPress={() => goEvents('awaiting_ack')} />
            ) : null}
            {attention.esc > 0 ? (
              <Button title="ESCALATED" kind="secondary" compact onPress={() => goEvents('escalated')} />
            ) : null}
            {attention.dlq > 0 ? (
              <Button title="DLQ / FAILED" kind="secondary" compact onPress={() => goEvents('failed')} />
            ) : null}
          </View>
        </Card>
      ) : null}

      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 12, marginTop: 18 }}>
        {d == null ? (
          [0, 1, 2, 3].map((i) => <SkeletonCard key={i} style={[{ flex: 1, minWidth: 150 }, staggerIn(i)]} />)
        ) : (
          <>
            <Metric label="Accepted events" value={d?.accepted_events ?? '—'} sub="durably tracked" style={staggerIn(0)} />
            <Metric
              label="Awaiting ACK"
              value={d?.awaiting_ack ?? '—'}
              sub="operator attention"
              tone={(d?.awaiting_ack || 0) > 0 ? 'amber' : 'green'}
              style={staggerIn(1)}
            />
            <Metric label="Verified actions" value={d?.verified_actions ?? '—'} sub="closed loop" style={staggerIn(2)} />
            <Metric
              label="DLQ"
              value={d?.dlq ?? '—'}
              sub={(d?.dlq || 0) ? 'investigate' : 'clear'}
              tone={(d?.dlq || 0) ? 'red' : 'green'}
              style={staggerIn(3)}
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
          {d == null ? (
            <View style={{ gap: 10 }}>
              {[0, 1, 2].map((i) => (
                <SkeletonCard key={i} style={staggerIn(i)} />
              ))}
            </View>
          ) : events.length ? (
            <View style={{ gap: 10 }}>
              {events.map((e, i) => (
                <EventCard key={e.id} event={e} onPress={() => openEvent(e.id)} style={staggerIn(i)} />
              ))}
            </View>
          ) : (
            <Empty
              title="No events yet"
              body="Run a simulator scenario to exercise Accept → Notify → Ack → Act → Verify."
            />
          )}
        </View>
        <View style={{ flex: 1 }}>
          <SectionTitle eyebrow="Delivery" title="Provider health" />
          <Card>
            {(d?.providers || []).length ? (
              (d.providers || []).map((p, i) => (
                <View
                  key={`${p.id}-${i}`}
                  style={{
                    flexDirection: 'row',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    paddingVertical: 11,
                    borderBottomWidth: i < d.providers.length - 1 ? 1 : 0,
                    borderColor: C.line,
                  }}
                >
                  <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
                    <Dot tone={p.state === 'healthy' ? 'green' : p.state === 'unconfigured' ? 'amber' : 'red'} />
                    <View>
                      <Text style={{ color: C.text, fontWeight: '800', fontSize: 12 }}>{p.id}</Text>
                      <Text style={{ color: C.muted, fontSize: 10, marginTop: 2 }}>{p.type}</Text>
                    </View>
                  </View>
                  <Text
                    style={{
                      color: p.state === 'healthy' ? C.green : C.amber,
                      fontWeight: '800',
                      fontSize: 11,
                    }}
                  >
                    {String(p.state || '').toUpperCase()}
                  </Text>
                </View>
              ))
            ) : (
              <Text style={{ color: C.muted, fontSize: 12 }}>Providers load with the dashboard.</Text>
            )}
          </Card>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Reliability signals" title="What matters" />
            <Card>
              <Signal label="Notification provider acceptance" value={pct(d?.notification_success || 0)} tone="green" />
              <Signal
                label="Event acknowledgement rate"
                value={pct(d?.ack_rate || 0)}
                tone={(d?.ack_rate || 0) > 70 ? 'green' : 'amber'}
              />
              <Signal label="Duplicate events suppressed" value={String(d?.duplicate_suppressed || 0)} tone="blue" />
              <Signal
                label="Escalated events"
                value={String(d?.escalated || 0)}
                tone={(d?.escalated || 0) ? 'amber' : 'green'}
                last
              />
            </Card>
          </View>
        </View>
      </View>
    </ScrollView>
  );
}

function Signal({ label, value, tone, last }) {
  const { C } = useApp();
  const color = tone === 'green' ? C.green : tone === 'amber' ? C.amber : C.blue;
  return (
    <View
      style={{
        flexDirection: 'row',
        justifyContent: 'space-between',
        alignItems: 'center',
        paddingVertical: 12,
        borderBottomWidth: last ? 0 : 1,
        borderColor: C.line,
      }}
    >
      <Text style={{ color: C.muted, fontSize: 12 }}>{label}</Text>
      <Text style={{ color, fontWeight: '900', fontSize: 13 }}>{value}</Text>
    </View>
  );
}
