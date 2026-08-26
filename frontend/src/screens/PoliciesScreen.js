// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S, staggerIn } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, Field, SectionTitle, Toggle, tagColor } from '../components/UI';

export function PoliciesScreen() {
  const { width } = useWindowDimensions();
  const { C, policies, putPolicy, isAdmin, loading } = useApp();
  const cols = width > 1000 ? 2 : 1;
  const [editing, setEditing] = useState(null); // null = closed, {} = new, policy = edit

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <SectionTitle
        eyebrow="Policy as reliability"
        title="Control-loop policies"
        right={
          isAdmin ? (
            <Button
              title={editing ? 'CANCEL' : '+ NEW POLICY'}
              kind="secondary"
              compact
              onPress={() => setEditing((v) => (v ? null : {}))}
            />
          ) : null
        }
      />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 720, marginTop: -6, marginBottom: 20 }}>
        Policies decide what must be durable, which channel goes first, when to escalate, whether human approval is
        mandatory, and whether an action may close without verification.
      </Text>

      {isAdmin && editing ? (
        <View style={{ marginBottom: 20 }}>
          <PolicyForm policy={editing} putPolicy={putPolicy} loading={loading} onSaved={() => setEditing(null)} />
        </View>
      ) : null}

      {policies.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {policies.map((p, i) => (
            <View key={p.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <Card style={staggerIn(i)}>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 12 }}>
                  <View style={{ flex: 1 }}>
                    <Text style={{ color: C.text, fontSize: 18, fontWeight: '900' }}>{p.name}</Text>
                    <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginTop: 6 }}>{p.description}</Text>
                  </View>
                  <Badge state={p.enabled ? 'verified' : 'failed'} label={p.enabled ? 'ENABLED' : 'DISABLED'} />
                </View>
                <Text style={cap(C)}>MATCH</Text>
                <View style={{ flexDirection: 'row', gap: 6, flexWrap: 'wrap' }}>
                  {[...(p.event_types || []), ...(p.severities || [])].map((x) => {
                    const t = tagColor(C, x);
                    return (
                      <View key={x} style={[chip(C), { borderColor: t.fg + '55' }]}>
                        <Text style={[chipText(C), { color: t.fg }]}>{x}</Text>
                      </View>
                    );
                  })}
                </View>
                <Text style={cap(C)}>DELIVERY CONTRACT</Text>
                <Step n="01" title={(p.initial_channels || []).join(' + ') || 'none'} body="Initial notification" />
                <Step
                  n="02"
                  title={p.ack_required ? `ACK within ${p.ack_timeout_seconds}s` : 'No ACK required'}
                  body="Human reliability boundary"
                />
                {(p.escalations || []).map((e, i) => (
                  <Step
                    key={i}
                    n={String(i + 3).padStart(2, '0')}
                    title={`${String(e.channel).toUpperCase()} escalation`}
                    body={`after ${e.after_seconds}s`}
                  />
                ))}
                <Step
                  n="→"
                  title={p.require_approval ? 'Approval required' : 'Automatic workflow'}
                  body={p.verify_action ? 'Action must be verified' : 'Notification-only policy'}
                />
                {isAdmin ? (
                  <View style={{ flexDirection: 'row', gap: 8, marginTop: 16 }}>
                    <Button title="EDIT" kind="secondary" compact onPress={() => setEditing(p)} />
                    <Button
                      title={p.enabled ? 'DISABLE' : 'ENABLE'}
                      kind="secondary"
                      compact
                      disabled={loading}
                      onPress={() => putPolicy({ ...p, enabled: !p.enabled })}
                    />
                  </View>
                ) : null}
              </Card>
            </View>
          ))}
        </View>
      ) : (
        <Empty title="No policies loaded" body="Policies appear after sign-in when the Relay API is reachable." />
      )}
    </ScrollView>
  );
}

function csv(list) {
  return (list || []).join(', ');
}
function parseCsv(s) {
  return s
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean);
}

export function PolicyForm({ policy, putPolicy, loading, onSaved }) {
  const { C } = useApp();
  const isNew = !policy?.id;
  const [id, setId] = useState(policy?.id || '');
  const [name, setName] = useState(policy?.name || '');
  const [description, setDescription] = useState(policy?.description || '');
  const [eventTypes, setEventTypes] = useState(csv(policy?.event_types));
  const [severities, setSeverities] = useState(csv(policy?.severities) || 'critical, high');
  const [channels, setChannels] = useState(csv(policy?.initial_channels) || 'fcm');
  const [ackRequired, setAckRequired] = useState(policy?.ack_required ?? true);
  const [ackTimeout, setAckTimeout] = useState(String(policy?.ack_timeout_seconds ?? 300));
  const [requireApproval, setRequireApproval] = useState(policy?.require_approval ?? false);
  const [verifyAction, setVerifyAction] = useState(policy?.verify_action ?? false);
  const [enabled, setEnabled] = useState(policy?.enabled ?? true);

  const save = () => {
    const policyId = isNew
      ? (id || name)
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, '-')
          .replace(/(^-|-$)/g, '')
      : policy.id;
    if (!policyId || !name.trim() || !parseCsv(eventTypes).length) return;
    putPolicy({
      ...policy,
      id: policyId,
      name: name.trim(),
      description: description.trim(),
      event_types: parseCsv(eventTypes),
      severities: parseCsv(severities),
      initial_channels: parseCsv(channels),
      ack_required: ackRequired,
      ack_timeout_seconds: parseInt(ackTimeout, 10) || 0,
      escalations: policy?.escalations || [],
      require_approval: requireApproval,
      verify_action: verifyAction,
      verification_ttl_seconds: policy?.verification_ttl_seconds || 60,
      max_attempts: policy?.max_attempts || 5,
      enabled,
    }).then(() => onSaved?.());
  };

  return (
    <Card>
      <Text style={{ color: C.text, fontSize: 14, fontWeight: '900' }}>{isNew ? 'New policy' : `Edit ${policy.id}`}</Text>
      {isNew ? <Field label="ID (optional, derived from name)" value={id} onChangeText={setId} /> : null}
      <Field label="NAME" value={name} onChangeText={setName} placeholder="Critical HVAC action" />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <Field label="EVENT TYPES (comma-separated)" value={eventTypes} onChangeText={setEventTypes} placeholder="hvac.filter.dirty, hvac.temp.critical" />
      <Field label="SEVERITIES (comma-separated)" value={severities} onChangeText={setSeverities} />
      <Field label="INITIAL CHANNELS (comma-separated)" value={channels} onChangeText={setChannels} />
      <Toggle label="ACK required" value={ackRequired} onValueChange={setAckRequired} />
      <Field label="ACK TIMEOUT (seconds)" value={ackTimeout} onChangeText={setAckTimeout} />
      <Toggle label="Require human approval before acting" value={requireApproval} onValueChange={setRequireApproval} />
      <Toggle label="Verify action outcome" value={verifyAction} onValueChange={setVerifyAction} />
      <Toggle label="Enabled" value={enabled} onValueChange={setEnabled} />
      <View style={{ marginTop: 16 }}>
        <Button
          title="SAVE POLICY"
          disabled={loading || !name.trim() || !parseCsv(eventTypes).length}
          onPress={save}
        />
      </View>
    </Card>
  );
}

const cap = (C) => ({
  color: C.muted2,
  fontSize: 9,
  fontWeight: '900',
  letterSpacing: 1.2,
  marginTop: 18,
  marginBottom: 9,
});
const chip = (C) => ({
  paddingHorizontal: 9,
  paddingVertical: 6,
  borderRadius: 8,
  backgroundColor: C.panel3,
  borderWidth: 1,
  borderColor: C.line,
});
const chipText = (C) => ({ color: C.muted, fontSize: 10, fontWeight: '700' });

function Step({ n, title, body }) {
  const { C } = useApp();
  return (
    <View style={{ flexDirection: 'row', gap: 10, paddingVertical: 8 }}>
      <View
        style={{
          width: 27,
          height: 27,
          borderRadius: 8,
          backgroundColor: C.mistBlueSoft,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Text style={{ color: C.mistBlue, fontSize: 9, fontWeight: '900' }}>{n}</Text>
      </View>
      <View>
        <Text style={{ color: C.text, fontSize: 12, fontWeight: '800' }}>{title}</Text>
        <Text style={{ color: C.muted, fontSize: 10, marginTop: 2 }}>{body}</Text>
      </View>
    </View>
  );
}
