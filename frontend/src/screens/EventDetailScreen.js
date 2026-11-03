// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, SkeletonCard } from '../components/UI';
import { copyText } from '../utils/download';
import { impactSections } from '../utils/impact.mjs';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { FlowProgress } from '../components/FlowProgress';
import { Timeline } from '../components/Timeline';

export function EventDetailScreen() {
  const { width } = useWindowDimensions();
  const { selectedEvent: x, loading } = useApp();
  if (!x && loading) {
    // Deep link or open in flight: show structure instead of a misleading empty state.
    return (
      <ScrollView contentContainerStyle={{ padding: width > 980 ? S[6] : S[4] + 2 }} accessibilityLabel="Loading event">
        <SkeletonCard style={{ marginBottom: S[4] }} />
        <SkeletonCard />
      </ScrollView>
    );
  }
  if (!x) {
    return (
      <ScrollView contentContainerStyle={{ padding: 28 }}>
        <Empty icon="inbox" title="No event selected" body="Open an event from the ledger or run a simulator scenario." />
      </ScrollView>
    );
  }
  const wide = width > 980;
  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 110 }}>
      <EventDetailConsole />
    </ScrollView>
  );
}

export function EventDetailConsole() {
  const { width } = useWindowDimensions();
  const { C, api, selectedEvent: x, setScreen, ack, execute, confirm, loading, showToast, setError } = useApp();
  const [impact, setImpact] = useState(null);
  const [impactBusy, setImpactBusy] = useState(false);
  const reviewImpact = async () => {
    setImpactBusy(true);
    try {
      setImpact(await api.previewAction(x.event.id));
    } catch (err) {
      setError?.(String(err.message || err));
    } finally {
      setImpactBusy(false);
    }
  };
  const copyJson = async () => {
    const ok = await copyText(JSON.stringify(x, null, 2));
    showToast?.(ok ? 'Event JSON copied' : 'Copy is not available in this browser', ok ? 'green' : 'amber');
  };
  const e = x.event;
  const wide = width > 980;
  const canAck = ['awaiting_ack', 'notifying', 'accepted'].includes(e.state);
  const canAct = e.state === 'acknowledged';
  const terminal = ['verified', 'failed', 'escalated', 'compensated'].includes(e.state);

  return (
    <>
      <PageHeader
        eyebrow="Event detail"
        title={e.type}
        sub={`${e.source} · ${e.id}`}
        right={
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
            <Badge state={e.state} />
            <Button title="Copy JSON" icon="copy" kind="secondary" compact onPress={copyJson} />
            <Button title="Back" kind="secondary" compact onPress={() => setScreen('events')} />
          </View>
        }
      />

      <View style={{ flexDirection: wide ? 'row' : 'column', gap: S[4] + 2 }}>
        <View style={{ flex: 1.5 }}>
          <Card elevated style={{ padding: S[6] - 4 }}>
            <View style={{ marginTop: 4 }}>
              <FlowProgress state={e.state} />
            </View>
            {terminal ? (
              <Text style={{ color: C.muted, fontSize: 12, marginTop: 20, lineHeight: 18 }}>
                {e.state === 'verified'
                  ? 'Control loop closed with verification evidence. No further operator action required.'
                  : e.state === 'failed'
                    ? 'Terminal failure or rejection. Inspect the timeline and delivery attempts.'
                    : e.state === 'compensated'
                      ? 'Verification failed and the action was rolled back. The timeline has the evidence and the rollback.'
                      : 'Escalation path completed without timely acknowledgement.'}
              </Text>
            ) : (
              <View style={{ flexDirection: 'row', gap: 10, marginTop: 26, flexWrap: 'wrap' }}>
                {e.state === 'compensating' ? (
                  <Text style={{ color: C.amber, fontSize: 12, fontWeight: '700', alignSelf: 'center' }}>Rolling back the action…</Text>
                ) : null}
                {canAck || canAct ? (
                  <Button title={impactBusy ? 'Checking…' : 'Review impact'} icon="eye" kind="secondary" disabled={impactBusy} onPress={reviewImpact} />
                ) : null}
                {canAck ? (
                  <Button
                    title="Acknowledge"
                    icon="check-circle"
                    kind="secondary"
                    disabled={loading}
                    onPress={() => ack(e.id, 'acknowledge')}
                  />
                ) : null}
                {canAck ? (
                  <Button title="Approve & execute" icon="play" disabled={loading} onPress={() => ack(e.id, 'approve')} />
                ) : null}
                {canAck ? (
                  <Button
                    title="Reject"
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
                  <Button title="Execute recommended action" icon="zap" disabled={loading} onPress={() => execute(e.id)} />
                ) : null}
              </View>
            )}
            {impact ? <ImpactPanel preview={impact} onClose={() => setImpact(null)} /> : null}
          </Card>

          <View style={{ marginTop: 22 }}>
            <PageHeader eyebrow="Audit" title="Timeline" sub="Immutable audit trail for this event." style={{ marginBottom: S[3] }} />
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
          <PageHeader eyebrow="Proof" title="Evidence" sub="Contract fields and verification proof." style={{ marginBottom: S[3] }} />
          <Card>
            <KV k="Severity" v={e.severity} />
            <KV k="Policy" v={e.policy_id || 'unmatched'} />
            <KV k="Correlation" v={e.correlation_id || e.id} />
            <KV k="Idempotency" v={e.idempotency_key} last />
          </Card>

          <View style={{ marginTop: 22 }}>
            <PanelLabel>Delivery · notification attempts</PanelLabel>
            <Card>
              {(x.notifications || []).length ? (
                (x.notifications || []).map((n, i) => (
                  <View
                    key={n.id}
                    style={{
                      paddingVertical: 10,
                      borderBottomWidth: i < x.notifications.length - 1 ? 1 : 0,
                      borderColor: C.hairline,
                    }}
                  >
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                      <Text style={{ color: C.text, fontWeight: '700', fontFamily: FONT.mono }}>
                        {String(n.channel).toUpperCase()}
                      </Text>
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
            <PanelLabel>Safe execution · actions</PanelLabel>
            <Card>
              {(x.actions || []).length ? (
                (x.actions || []).map((a) => (
                  <View key={a.id} style={{ marginBottom: 10 }}>
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 8 }}>
                      <View style={{ flex: 1 }}>
                        <Text style={{ color: C.text, fontWeight: '700' }}>{a.command}</Text>
                        <Text style={{ color: C.muted, fontSize: 10, marginTop: 4, fontFamily: FONT.mono }}>{a.target}</Text>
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
            <PanelLabel>Closed loop · verification</PanelLabel>
            <Card>
              {(x.verifications || []).length ? (
                (x.verifications || []).map((v, i) => (
                  <View
                    key={v.id || i}
                    style={{
                      paddingVertical: 10,
                      borderBottomWidth: i < x.verifications.length - 1 ? 1 : 0,
                      borderColor: C.hairline,
                    }}
                  >
                    <View style={{ flexDirection: 'row', justifyContent: 'space-between' }}>
                      <Text style={{ color: C.text, fontWeight: '700' }}>{v.verifier || 'verifier'}</Text>
                      <Badge state={v.state} />
                    </View>
                    <Text style={{ color: C.muted, fontSize: 10, marginTop: 6, fontFamily: FONT.mono }}>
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
    </>
  );
}

function KV({ k, v, last }) {
  const { C } = useApp();
  return (
    <View style={{ paddingVertical: 11, borderBottomWidth: last ? 0 : 1, borderColor: C.hairline }}>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '800', letterSpacing: 1, fontFamily: FONT.mono }}>
        {k.toUpperCase()}
      </Text>
      <Text selectable style={{ color: C.text, fontSize: 12, fontWeight: '600', marginTop: 5, fontFamily: FONT.body }}>
        {String(v)}
      </Text>
    </View>
  );
}

// "Review impact": what approving would do, laid out for a quick, informed decision.
function ImpactPanel({ preview, onClose }) {
  const { C } = useApp();
  const sections = impactSections(preview);
  const tone = (t) => (t === 'warn' ? C.amber : t === 'good' ? C.green : C.muted);
  return (
    <View accessibilityLabel="Impact review" style={{ marginTop: S[4], padding: S[4], borderRadius: 14, borderWidth: 1, borderColor: C.line, backgroundColor: C.panel2 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: S[2] }}>
        <Text style={{ color: C.text, fontSize: 14, fontWeight: '700', fontFamily: FONT.display }}>Before you approve</Text>
        <Button title="Close" kind="secondary" compact onPress={onClose} />
      </View>
      {sections.map((sec) => (
        <View key={sec.title} style={{ marginTop: S[3] }}>
          <Text style={{ color: tone(sec.tone), fontSize: 10, fontWeight: '900', letterSpacing: 1, marginBottom: 3 }}>{sec.title.toUpperCase()}</Text>
          {sec.lines.map((l, i) => (
            <Text key={i} selectable style={{ color: C.text, fontSize: 13, lineHeight: 19, fontFamily: i === 1 && sec.title === 'What will run' ? FONT.mono : FONT.body }}>
              {l}
            </Text>
          ))}
        </View>
      ))}
    </View>
  );
}
