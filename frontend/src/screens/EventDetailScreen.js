// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, Field, SkeletonCard } from '../components/UI';
import { copyText } from '../utils/download';
import { impactSections } from '../utils/impact.mjs';
import { approvalProgressLine, approvalState, approveButtonLabel, tierOf } from '../utils/approval.mjs';
import { proofChain } from '../utils/proof.mjs';
import { suppressionReason } from '../utils/silences.mjs';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { FlowProgress } from '../components/FlowProgress';
import { Timeline } from '../components/Timeline';

export function EventDetailScreen() {
  const { width } = useWindowDimensions();
  const { selectedEvent: x, loading } = useApp();
  if (!x && loading) {
    // Deep link or open in flight: show structure instead of a misleading empty state.
    return (
      <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: width > 980 ? S[6] : S[4] + 2 }} accessibilityLabel="Loading event">
        <SkeletonCard style={{ marginBottom: S[4] }} />
        <SkeletonCard />
      </ScrollView>
    );
  }
  if (!x) {
    return (
      <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: 28 }}>
        <Empty icon="inbox" title="No event selected" body="Open an event from the ledger or run a simulator scenario." />
      </ScrollView>
    );
  }
  const wide = width > 980;
  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: wide ? S[6] : S[4] + 2, paddingBottom: 110 }}>
      <EventDetailConsole />
    </ScrollView>
  );
}

export function EventDetailConsole() {
  const { width } = useWindowDimensions();
  const { C, api, selectedEvent: x, setScreen, openEvent, ack, execute, confirm, loading, showToast, setError, policies, session } = useApp();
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
  const tier = tierOf((policies || []).find((p) => p.id === e.policy_id));
  const ap = approvalState({ tier, approvals: x.approvals || [], user: session?.username });
  const apLine = approvalProgressLine(ap);
  const wide = width > 980;
  const canAck = ['awaiting_ack', 'notifying', 'accepted'].includes(e.state);
  // Once someone has acknowledged (or given the first of two approvals) the event is `acknowledged`,
  // but the approval it is waiting for can still be given, and an approver can still reject it.
  const awaitingApproval = ap.needed > 0 && !ap.complete && e.state === 'acknowledged';
  const canDecide = canAck || awaitingApproval;
  // Under dual approval the action cannot be run by hand until two different people have approved.
  const canAct = e.state === 'acknowledged' && !(tier === 'dual' && !ap.complete);
  const terminal = ['verified', 'failed', 'escalated', 'compensated'].includes(e.state);
  const [replayReason, setReplayReason] = useState('');
  const [replayBusy, setReplayBusy] = useState(false);
  const replay = async (stage) => {
    if (!replayReason.trim()) {
      setError?.('Say why you are replaying this event. It is recorded in the audit trail.');
      return;
    }
    setReplayBusy(true);
    try {
      const res = await api.replayEvent(e.id, stage, replayReason.trim());
      showToast?.(stage === 'restart' ? 'Event restarted as a new event' : 'Notification sent again', 'green');
      setReplayReason('');
      if (stage === 'restart' && res.new_event?.id) openEvent?.(res.new_event.id);
    } catch (err) {
      setError?.(String(err.message || err));
    } finally {
      setReplayBusy(false);
    }
  };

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
            {e.state === 'suppressed' ? (
              <View accessibilityLabel="Why nobody was paged" style={{ marginTop: 20, padding: S[3], borderRadius: 12, borderWidth: 1, borderColor: C.line }}>
                <Text style={{ color: C.text, fontSize: 13, fontWeight: '700', fontFamily: FONT.display }}>Nobody was paged for this event</Text>
                <Text style={{ color: C.muted, fontSize: 12, marginTop: 4, lineHeight: 18 }}>
                  {suppressionReason(x.timeline) || 'A silence, an earlier event, or a related open event covered it.'} It was still accepted and recorded. To page by hand, use "Send notification again" below.
                </Text>
              </View>
            ) : null}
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
                {canDecide || canAct ? (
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
                {canDecide ? (
                  <Button
                    title={approveButtonLabel(ap)}
                    icon="play"
                    disabled={loading || (tier === 'dual' && !ap.canApprove)}
                    onPress={() => ack(e.id, 'approve')}
                  />
                ) : null}
                {canDecide ? (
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
            {e.state !== 'compensating' ? (
              <View accessibilityLabel="Replay" style={{ marginTop: S[4], paddingTop: S[3], borderTopWidth: 1, borderTopColor: C.line }}>
                <Field label="REPLAY: WHY?" value={replayReason} onChangeText={setReplayReason} placeholder="e.g. the operator never got the page" />
                <View style={{ flexDirection: 'row', gap: 10, marginTop: S[2], flexWrap: 'wrap' }}>
                  <Button title="Send notification again" icon="bell" kind="secondary" compact disabled={replayBusy} onPress={() => replay('notify')} />
                  {terminal ? (
                    <Button title="Run again as new event" icon="repeat" kind="secondary" compact disabled={replayBusy} onPress={() => replay('restart')} />
                  ) : null}
                </View>
                <Text style={{ color: C.muted, fontSize: 11, marginTop: S[2], lineHeight: 16 }}>
                  Replays never run the action by themselves. A new event goes through the same approval as any other.
                </Text>
              </View>
            ) : null}
            {apLine ? (
              <Text accessibilityLabel="Approval progress" style={{ color: C.muted, fontSize: 12, marginTop: 12 }}>
                {apLine}
              </Text>
            ) : null}
            {impact ? <ImpactPanel preview={impact} onClose={() => setImpact(null)} /> : null}
          </Card>

          <View style={{ marginTop: 22 }}>
            <PageHeader section eyebrow="Audit" title="Timeline" sub="Immutable audit trail for this event." style={{ marginBottom: S[3] }} />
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
          <ProofCard detail={x} tier={tier} user={session?.username} />
          <PageHeader section eyebrow="Contract" title="Evidence" sub="Event fields and delivery." style={{ marginTop: 22, marginBottom: S[3] }} />
          <Card>
            <KV k="Severity" v={e.severity} />
            <KV k="Policy" v={e.policy_id || 'unmatched'} />
            <KV k="Correlation" v={e.correlation_id || e.id} />
            <KV k="Approvals" v={tier === 'none' ? 'not required' : ap.actors.length ? ap.actors.map((a) => (a === 'policy:auto' ? 'automatic (policy)' : a)).join(', ') : tier === 'auto' ? 'automatic' : 'none yet'} />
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
                  No verification yet — Revati will not mark success without evidence.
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

// One chain from approval to action to verification evidence to rollback: what happened, and
// whether the outcome is actually proven.
function ProofCard({ detail, tier, user }) {
  const { C } = useApp();
  const chain = proofChain(detail, { tier, user });
  const color = (st) => (st === 'ok' ? C.green : st === 'fail' ? C.red : st === 'warn' || st === 'pending' ? C.amber : C.muted);
  const headColor = chain.verdict === 'verified' ? C.green : chain.verdict === 'failed' ? C.red : chain.verdict === 'in_progress' ? C.muted : C.amber;
  return (
    <View accessibilityLabel="Proof of effect">
      <PageHeader section eyebrow="Proof" title="Proof of effect" sub="From approval to evidence." style={{ marginBottom: S[3] }} />
      <Card elevated>
        <Text style={{ color: headColor, fontSize: 13, fontWeight: '700', lineHeight: 19, fontFamily: FONT.body }}>{chain.headline}</Text>
        {chain.steps.map((st) => (
          <View key={st.key} accessibilityLabel={`${st.title}: ${st.status}`} style={{ flexDirection: 'row', gap: 10, marginTop: S[3] }}>
            <View style={{ width: 9, height: 9, borderRadius: 5, marginTop: 5, backgroundColor: color(st.status) }} />
            <View style={{ flex: 1 }}>
              <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1 }}>{st.title.toUpperCase()}</Text>
              {st.lines.map((l, i) => (
                <Text key={i} selectable style={{ color: C.text, fontSize: 12, lineHeight: 18, marginTop: i ? 1 : 3, fontFamily: i === 0 ? FONT.body : FONT.mono }}>
                  {l}
                </Text>
              ))}
            </View>
          </View>
        ))}
      </Card>
    </View>
  );
}
