// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, SectionTitle } from '../components/UI';
import { FlowProgress } from '../components/FlowProgress';
import { Timeline } from '../components/Timeline';

export function EventDetailScreen() {
  const { width } = useWindowDimensions();
  const { C, selectedEvent: x, setScreen, ack, execute, confirm, loading } = useApp();
  if (!x) {
    return (
      <ScrollView contentContainerStyle={{ padding: 28 }}>
        <Empty title="No event selected" body="Open an event from the ledger or run a simulator scenario." />
      </ScrollView>
    );
  }
  const e = x.event;
  const wide = width > 980;
  const canAck = ['awaiting_ack', 'notifying', 'accepted'].includes(e.state);
  const canAct = e.state === 'acknowledged';
  const terminal = ['verified', 'failed', 'escalated'].includes(e.state);

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 110 }}>
      <Button title="← BACK TO EVENTS" kind="secondary" compact onPress={() => setScreen('events')} />
      <View style={{ marginTop: S[5], flexDirection: wide ? 'row' : 'column', gap: S[4] + 2 }}>
        <View style={{ flex: 1.5 }}>
          <Card elevated style={{ padding: S[6] - 4 }}>
            <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12 }}>
              <View style={{ flex: 1 }}>
                <Text style={{ color: C.green, fontSize: 10, fontWeight: '900', letterSpacing: 1.4 }}>
                  EVENT · {e.id}
                </Text>
                <Text style={{ color: C.text, fontSize: 30, fontWeight: '900', letterSpacing: -1, marginTop: 9 }}>
                  {e.type}
                </Text>
                <Text style={{ color: C.muted, fontSize: 13, marginTop: 7 }}>{e.source}</Text>
              </View>
              <Badge state={e.state} />
            </View>
            <View style={{ marginTop: 28 }}>
              <FlowProgress state={e.state} />
            </View>
            {terminal ? (
              <Text style={{ color: C.muted, fontSize: 12, marginTop: 20, lineHeight: 18 }}>
                {e.state === 'verified'
                  ? 'Control loop closed with verification evidence. No further operator action required.'
                  : e.state === 'failed'
                    ? 'Terminal failure or rejection. Inspect the timeline and delivery attempts.'
                    : 'Escalation path completed without timely acknowledgement.'}
              </Text>
            ) : (
              <View style={{ flexDirection: 'row', gap: 10, marginTop: 26, flexWrap: 'wrap' }}>
                {canAck ? (
                  <Button
                    title="ACKNOWLEDGE"
                    icon="check-circle"
                    kind="secondary"
                    disabled={loading}
                    onPress={() => ack(e.id, 'acknowledge')}
                  />
                ) : null}
                {canAck ? (
                  <Button title="APPROVE & EXECUTE" icon="play" disabled={loading} onPress={() => ack(e.id, 'approve')} />
                ) : null}
                {canAck ? (
                  <Button
                    title="REJECT"
                    icon="x-circle"
                    kind="danger"
                    disabled={loading}
                    onPress={async () => {
                      if (await confirm('Reject event?', `${e.type} will be marked failed. This cannot be undone.`)) {
                        ack(e.id, 'reject');
                      }
                    }}
                  />
                ) : null}
                {canAct ? (
                  <Button title="EXECUTE RECOMMENDED ACTION" icon="zap" disabled={loading} onPress={() => execute(e.id)} />
                ) : null}
              </View>
            )}
          </Card>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Forensic trail" title="Immutable timeline" />
            <Card>
              {(x.timeline || []).length ? (
                <Timeline items={x.timeline || []} />
              ) : (
                <Text style={{ color: C.muted, fontSize: 12 }}>No audit entries yet.</Text>
              )}
            </Card>
          </View>
        </View>
        <View style={{ flex: 1 }}>
          <SectionTitle eyebrow="Event contract" title="Evidence" />
          <Card>
            <KV k="Severity" v={e.severity} />
            <KV k="Policy" v={e.policy_id || 'unmatched'} />
            <KV k="Correlation" v={e.correlation_id || e.id} />
            <KV k="Idempotency" v={e.idempotency_key} last />
          </Card>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Delivery" title="Notification attempts" />
            <Card>
              {(x.notifications || []).length ? (
                (x.notifications || []).map((n, i) => (
                  <View
                    key={n.id}
                    style={{
                      paddingVertical: 10,
                      borderBottomWidth: i < x.notifications.length - 1 ? 1 : 0,
                      borderColor: C.line,
                    }}
                  >
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                      <Text style={{ color: C.text, fontWeight: '800' }}>{String(n.channel).toUpperCase()}</Text>
                      <Badge state={n.state} />
                    </View>
                    <Text style={{ color: C.muted, fontSize: 10, marginTop: 6 }}>
                      {n.provider_id || n.error || 'queued'} · attempt {n.attempt || 1}
                    </Text>
                  </View>
                ))
              ) : (
                <Text style={{ color: C.muted, fontSize: 12 }}>No delivery attempts yet.</Text>
              )}
            </Card>
          </View>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Safe execution" title="Actions" />
            <Card>
              {(x.actions || []).length ? (
                (x.actions || []).map((a) => (
                  <View key={a.id} style={{ marginBottom: 10 }}>
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 8 }}>
                      <View style={{ flex: 1 }}>
                        <Text style={{ color: C.text, fontWeight: '800' }}>{a.command}</Text>
                        <Text style={{ color: C.muted, fontSize: 10, marginTop: 4 }}>{a.target}</Text>
                      </View>
                      <Badge state={a.state} />
                    </View>
                  </View>
                ))
              ) : (
                <Text style={{ color: C.muted, fontSize: 12 }}>No action intent created.</Text>
              )}
            </Card>
          </View>
          <View style={{ marginTop: 18 }}>
            <SectionTitle eyebrow="Closed loop" title="Verification" />
            <Card>
              {(x.verifications || []).length ? (
                (x.verifications || []).map((v, i) => (
                  <View
                    key={v.id || i}
                    style={{
                      paddingVertical: 10,
                      borderBottomWidth: i < x.verifications.length - 1 ? 1 : 0,
                      borderColor: C.line,
                    }}
                  >
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                      <Text style={{ color: C.text, fontWeight: '800' }}>{v.verifier || 'verifier'}</Text>
                      <Badge state={v.state} />
                    </View>
                    <Text style={{ color: C.muted, fontSize: 10, marginTop: 6 }}>
                      {v.evidence ? JSON.stringify(v.evidence) : 'evidence recorded'}
                    </Text>
                  </View>
                ))
              ) : (
                <Text style={{ color: C.muted, fontSize: 12 }}>
                  No verification yet — Relay will not mark success without evidence.
                </Text>
              )}
            </Card>
          </View>
        </View>
      </View>
    </ScrollView>
  );
}

function KV({ k, v, last }) {
  const { C } = useApp();
  return (
    <View style={{ paddingVertical: 11, borderBottomWidth: last ? 0 : 1, borderColor: C.line }}>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1 }}>{k.toUpperCase()}</Text>
      <Text selectable style={{ color: C.text, fontSize: 12, fontWeight: '700', marginTop: 5 }}>
        {String(v)}
      </Text>
    </View>
  );
}
