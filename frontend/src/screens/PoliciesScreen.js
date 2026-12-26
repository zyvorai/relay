// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import { parseGroupBy } from '../utils/silences.mjs';
import { formatEscalations, formatTargets, parseEscalations, parseTargets } from '../utils/oncall.mjs';
import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, gridCols, staggerIn, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Empty, Field, Toggle, tagColor } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { PolicyStoreCard } from '../components/StoreCard';
import { parseSchemaText, schemaToText } from '../utils/policyschema.mjs';
import { buildCompensation, compensationFields } from '../utils/compensation.mjs';
import { describeDeadline, parseDeadlineSeconds } from '../utils/verification.mjs';
import { APPROVAL_TIERS, tierOf, validateTier } from '../utils/approval.mjs';
import { Choice } from '../components/Choice';

export function PoliciesScreen() {
  const { width } = useWindowDimensions();
  const { C, policies, putPolicy, isAdmin, loading } = useApp();
  const cols = gridCols(width);
  const [editing, setEditing] = useState(null);

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Reliability contracts"
        title="Policies"
        sub="Decide what must be durable, which channel goes first, when to escalate, and whether actions need approval or verification."
        right={
          isAdmin ? (
            <Button
              title={editing ? 'Cancel' : '+ New policy'}
              kind="secondary"
              compact
              onPress={() => setEditing((v) => (v ? null : {}))}
            />
          ) : null
        }
      />

      {isAdmin && editing ? (
        <View style={{ marginBottom: 20 }}>
          <PolicyForm policy={editing} putPolicy={putPolicy} loading={loading} onSaved={() => setEditing(null)} />
        </View>
      ) : null}

      {policies.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {policies.map((p, i) => (
            <View key={p.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <PolicyStoreCard policy={p} style={staggerIn(i)}>
                <PanelLabel>Match</PanelLabel>
                <View style={{ flexDirection: 'row', gap: 6, flexWrap: 'wrap' }}>
                  {[...(p.event_types || []), ...(p.severities || [])].map((x) => {
                    const t = tagColor(C, x);
                    return (
                      <View key={x} style={[chip(C), { borderColor: t.fg + '55', backgroundColor: t.bg }]}>
                        <Text style={[chipText(C), { color: t.fg }]}>{x}</Text>
                      </View>
                    );
                  })}
                  {tierOf(p) !== 'none' ? (
                    <View key="approval" style={chip(C)}>
                      <Text style={chipText(C)}>approval: {tierOf(p)}</Text>
                    </View>
                  ) : null}
                  {p.verify_deadline_seconds ? (
                    <View key="deadline" style={chip(C)}>
                      <Text style={chipText(C)}>verify within {describeDeadline(p.verify_deadline_seconds)}</Text>
                    </View>
                  ) : null}
                  {p.compensation ? (
                    <View key="rollback" style={chip(C)}>
                      <Text style={chipText(C)}>rollback: {p.compensation.command}</Text>
                    </View>
                  ) : null}
                  {p.payload_schema ? (
                    <View key="payload-schema" style={chip(C)}>
                      <Text style={chipText(C)}>payload schema</Text>
                    </View>
                  ) : null}
                </View>
                <PanelLabel>Delivery contract</PanelLabel>
                <Step n="01" title={(p.initial_channels || []).join(' + ') || 'none'} body={`Initial notification${p.initial_targets?.length ? ' to ' + formatTargets(p.initial_targets) : ''}`} />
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
                    body={`after ${e.after_seconds}s${e.targets?.length ? ' to ' + formatTargets(e.targets) : ''}`}
                  />
                ))}
                <Step
                  n="→"
                  title={p.require_approval ? 'Approval required' : 'Automatic workflow'}
                  body={p.verify_action ? 'Action must be verified' : 'Notification-only policy'}
                />
                {isAdmin ? (
                  <View style={{ flexDirection: 'row', gap: 8, marginTop: 16 }}>
                    <Button title="Edit" kind="secondary" compact onPress={() => setEditing(p)} />
                    <Button
                      title={p.enabled ? 'Disable' : 'Enable'}
                      kind="secondary"
                      compact
                      disabled={loading}
                      onPress={() => putPolicy({ ...p, enabled: !p.enabled })}
                    />
                  </View>
                ) : null}
              </PolicyStoreCard>
            </View>
          ))}
        </View>
      ) : (
        <Empty icon="shield" title="No policies loaded" body="Policies appear after sign-in when the Revati API is reachable." />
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
  const [escalations, setEscalations] = useState(
    formatEscalations(policy?.escalations),
  );
  const [initialTargets, setInitialTargets] = useState(formatTargets(policy?.initial_targets));
  const [targetError, setTargetError] = useState('');
  const [groupBy, setGroupBy] = useState((policy?.group_by || []).join(', '));
  const [groupWindow, setGroupWindow] = useState(String(policy?.group_window_seconds || ''));
  const [groupError, setGroupError] = useState('');
  const [decisionBackend, setDecisionBackend] = useState(policy?.decision_backend || 'native');
  const [verifyTTL, setVerifyTTL] = useState(String(policy?.verification_ttl_seconds ?? 60));
  const [maxAttempts, setMaxAttempts] = useState(String(policy?.max_attempts ?? 5));
  const [tier, setTier] = useState(tierOf(policy));
  const [tierError, setTierError] = useState('');
  const [reviewPct, setReviewPct] = useState(policy?.labels?.review_sample_percent || '');
  const [verifyAction, setVerifyAction] = useState(policy?.verify_action ?? false);
  const [enabled, setEnabled] = useState(policy?.enabled ?? true);
  const [schemaText, setSchemaText] = useState(schemaToText(policy?.payload_schema));
  const [schemaError, setSchemaError] = useState('');
  const initialComp = compensationFields(policy?.compensation);
  const [rbCommand, setRbCommand] = useState(initialComp.command);
  const [rbTarget, setRbTarget] = useState(initialComp.target);
  const [rbPayload, setRbPayload] = useState(initialComp.payloadText);
  const [rbError, setRbError] = useState('');
  const [deadline, setDeadline] = useState(String(policy?.verify_deadline_seconds || ''));
  const [deadlineError, setDeadlineError] = useState('');

  const save = () => {
    const policyId = isNew
      ? (id || name)
          .trim()
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, '-')
          .replace(/(^-|-$)/g, '')
      : policy.id;
    if (!policyId || !name.trim() || !parseCsv(eventTypes).length) return;
    const tierProblem = validateTier({ tier, severities: parseCsv(severities) });
    if (tierProblem) {
      setTierError(tierProblem);
      return;
    }
    setTierError('');
    const pct = String(reviewPct).trim();
    if (tier === 'auto' && pct && !(/^\d{1,3}$/.test(pct) && Number(pct) <= 100)) {
      setTierError('The share to review is a whole number from 0 to 100, or blank for none.');
      return;
    }
    const labels = { ...(policy?.labels || {}) };
    if (pct && Number(pct) > 0) labels.review_sample_percent = pct;
    else delete labels.review_sample_percent;
    const parsedSchema = parseSchemaText(schemaText);
    if (parsedSchema.error) {
      setSchemaError(parsedSchema.error);
      return;
    }
    setSchemaError('');
    const rollback = buildCompensation({ command: rbCommand, target: rbTarget, payloadText: rbPayload });
    if (rollback.error) {
      setRbError(rollback.error);
      return;
    }
    setRbError('');
    const parsedDeadline = parseDeadlineSeconds(deadline);
    if (parsedDeadline.error) {
      setDeadlineError(parsedDeadline.error);
      return;
    }
    setDeadlineError('');
    const parsedEsc = parseEscalations(escalations, policy?.escalations);
    const parsedTargets = parseTargets(initialTargets);
    if (parsedEsc.error || parsedTargets.error) {
      setTargetError(parsedEsc.error || parsedTargets.error);
      return;
    }
    setTargetError('');
    const parsedGroup = parseGroupBy(groupBy);
    const gw = groupWindow.trim() === '' ? 0 : Number(groupWindow);
    if (parsedGroup.error || !Number.isInteger(gw) || (gw !== 0 && (gw < 10 || gw > 86400))) {
      setGroupError(parsedGroup.error || 'The grouping window is a whole number of seconds from 10 to 86400, or blank for 5 minutes.');
      return;
    }
    setGroupError('');
    const esc = parsedEsc.steps;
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
      escalations: esc,
      // undefined drops the key, which clears any targets.
      initial_targets: parsedTargets.targets.length ? parsedTargets.targets : undefined,
      // undefined drops the keys, which turns grouping off.
      group_by: parsedGroup.keys.length ? parsedGroup.keys : undefined,
      group_window_seconds: parsedGroup.keys.length && gw ? gw : undefined,
      decision_backend: decisionBackend.trim() || 'native',
      approval: tier,
      labels: Object.keys(labels).length ? labels : undefined,
      require_approval: tier === 'single' || tier === 'dual',
      verify_action: verifyAction,
      verification_ttl_seconds: parseInt(verifyTTL, 10) || 60,
      max_attempts: parseInt(maxAttempts, 10) || 5,
      enabled,
      // undefined (blank editor) drops the key, which clears any existing schema.
      payload_schema: parsedSchema.schema,
      // undefined (all rollback fields blank) drops the key, which removes any existing rollback.
      compensation: rollback.compensation,
      verify_deadline_seconds: parsedDeadline.seconds,
    }).then(() => onSaved?.());
  };

  return (
    <Card>
      <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display }}>
        {isNew ? 'New policy' : `Edit ${policy.id}`}
      </Text>
      {isNew ? <Field label="ID (optional, derived from name)" value={id} onChangeText={setId} mono /> : null}
      <Field label="NAME" value={name} onChangeText={setName} placeholder="Critical HVAC action" />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <Field label="EVENT TYPES (comma-separated)" value={eventTypes} onChangeText={setEventTypes} placeholder="hvac.filter.dirty, hvac.temp.critical" mono />
      <Field label="SEVERITIES (comma-separated)" value={severities} onChangeText={setSeverities} mono />
      <Field label="INITIAL CHANNELS (comma-separated)" value={channels} onChangeText={setChannels} mono />
      <Toggle label="ACK required" value={ackRequired} onValueChange={setAckRequired} />
      <Field label="ACK TIMEOUT (seconds)" value={ackTimeout} onChangeText={setAckTimeout} mono />
      <Field
        label="NOTIFY FIRST (optional: schedule/ID, team/ID, contact/ID)"
        value={initialTargets}
        onChangeText={setInitialTargets}
        placeholder="schedule/primary"
        mono
      />
      <Field
        label="ESCALATIONS (channel:seconds, then > who)"
        value={escalations}
        onChangeText={setEscalations}
        placeholder="sms:300>schedule/primary, email:900>team/ops"
        mono
      />
      {targetError ? <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 8 }}>{targetError}</Text> : null}
      <Field
        label="FOLD REPEATS (optional: group by, e.g. type, tag.site)"
        value={groupBy}
        onChangeText={setGroupBy}
        placeholder="type, tag.site"
        mono
      />
      <Field label="GROUPING WINDOW (seconds, blank = 300)" value={groupWindow} onChangeText={setGroupWindow} placeholder="300" mono />
      {groupError ? <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 8 }}>{groupError}</Text> : null}
      <Field label="DECISION BACKEND (native|forge)" value={decisionBackend} onChangeText={setDecisionBackend} mono />
      <Field label="VERIFICATION TTL (seconds)" value={verifyTTL} onChangeText={setVerifyTTL} mono />
      <Field label="MAX ATTEMPTS" value={maxAttempts} onChangeText={setMaxAttempts} mono />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: 16, marginBottom: 8 }}>APPROVAL BEFORE ACTING</Text>
      <View accessibilityRole="radiogroup" accessibilityLabel="Approval tier" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {APPROVAL_TIERS.map((t) => (
          <Choice
            key={t.id}
            label={t.label}
            help={t.help}
            checked={tier === t.id}
            onPress={() => {
              setTier(t.id);
              if (tierError) setTierError('');
            }}
          />
        ))}
      </View>
      <Text style={{ color: C.muted, fontSize: 12, marginTop: 6 }}>{APPROVAL_TIERS.find((t) => t.id === tier)?.help}</Text>
      {tier === 'auto' ? <Field label="PERCENT OF AUTOMATIC APPROVALS TO REVIEW (BLANK FOR NONE)" value={String(reviewPct)} onChangeText={setReviewPct} placeholder="10" /> : null}
      {tierError ? (
        <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 6 }}>
          {tierError}
        </Text>
      ) : null}
      <Toggle label="Verify action outcome" value={verifyAction} onValueChange={setVerifyAction} />
      <Field
        label="VERIFICATION DEADLINE (seconds after the action runs; blank = none — unverified past it counts as failed)"
        value={deadline}
        onChangeText={(v) => {
          setDeadline(v);
          if (deadlineError) setDeadlineError('');
        }}
        placeholder="120"
        mono
      />
      {deadlineError ? (
        <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 6 }}>
          {deadlineError}
        </Text>
      ) : null}
      <Field
        label="PAYLOAD SCHEMA (optional JSON — events whose data does not match are rejected with 422)"
        value={schemaText}
        onChangeText={(v) => {
          setSchemaText(v);
          if (schemaError) setSchemaError('');
        }}
        placeholder='{"type":"object","required":["zone"],"properties":{"zone":{"type":"string"}}}'
        multiline
        mono
      />
      {schemaError ? (
        <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 6 }}>
          {schemaError}
        </Text>
      ) : null}
      <Field label="ROLLBACK COMMAND (optional — runs automatically if verification fails)" value={rbCommand} onChangeText={(v) => { setRbCommand(v); if (rbError) setRbError(''); }} placeholder="irrigation.stop" mono />
      <Field label="ROLLBACK TARGET (optional — defaults to the action's target)" value={rbTarget} onChangeText={setRbTarget} mono />
      <Field label="ROLLBACK PAYLOAD (optional JSON)" value={rbPayload} onChangeText={setRbPayload} placeholder='{"zone":"A4"}' multiline mono />
      {rbError ? (
        <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: 6 }}>
          {rbError}
        </Text>
      ) : null}
      <Toggle label="Enabled" value={enabled} onValueChange={setEnabled} />
      <View style={{ marginTop: 16 }}>
        <Button title="Save policy" disabled={loading || !name.trim() || !parseCsv(eventTypes).length} onPress={save} />
      </View>
    </Card>
  );
}

const chip = (C) => ({
  paddingHorizontal: 9,
  paddingVertical: 6,
  borderRadius: 8,
  backgroundColor: C.surface1,
  borderWidth: 1,
  borderColor: C.line,
});
const chipText = (C) => ({ color: C.muted, fontSize: 10, fontWeight: '700', fontFamily: FONT.mono });

function Step({ n, title, body }) {
  const { C } = useApp();
  return (
    <View style={{ flexDirection: 'row', gap: 10, paddingVertical: 8 }}>
      <View
        style={{
          width: 28,
          height: 28,
          borderRadius: 8,
          backgroundColor: C.accentTint,
          alignItems: 'center',
          justifyContent: 'center',
          borderWidth: 1,
          borderColor: C.accent + '33',
        }}
      >
        <Text style={{ color: C.accent, fontSize: 9, fontWeight: '900', fontFamily: FONT.mono }}>{n}</Text>
      </View>
      <View style={{ flex: 1 }}>
        <Text style={{ color: C.text, fontSize: 12, fontWeight: '700' }}>{title}</Text>
        <Text style={{ color: C.muted, fontSize: 10, marginTop: 2 }}>{body}</Text>
      </View>
    </View>
  );
}
