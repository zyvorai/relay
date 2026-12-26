// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import { parseGroupBy } from '../utils/silences.mjs';
import { formatEscalations, formatTargets, parseEscalations, parseTargets } from '../utils/oncall.mjs';
import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Empty, Field, Toggle } from '../components/UI';
import { Panel } from '../components/Calm';
import { Section } from '../components/Section';
import { PageHeader } from '../components/PageHeader';
import { parseSchemaText, schemaToText } from '../utils/policyschema.mjs';
import { buildCompensation, compensationFields } from '../utils/compensation.mjs';
import { describeDeadline, parseDeadlineSeconds } from '../utils/verification.mjs';
import { APPROVAL_TIERS, tierOf, validateTier } from '../utils/approval.mjs';
import { Choice } from '../components/Choice';

export function PoliciesScreen() {
  const { width } = useWindowDimensions();
  const { C, policies, putPolicy, isAdmin, loading } = useApp();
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
        <Panel style={{ paddingVertical: S[2] }}>
          {policies.map((p, i) => (
            <Section
              key={p.id}
              first={i === 0}
              title={p.name || p.id}
              sub={summary(p)}
              right={<Text style={{ color: p.enabled ? C.muted : C.red, fontSize: 15 }}>{p.enabled ? 'On' : 'Off'}</Text>}
            >
              {p.description ? <Text style={{ color: C.muted, fontSize: 15, lineHeight: 22 }}>{p.description}</Text> : null}
              <Label>Matches</Label>
              <View style={{ flexDirection: 'row', gap: 6, flexWrap: 'wrap' }}>
                {[
                  ...(p.event_types || []),
                  ...(p.severities || []),
                  tierOf(p) !== 'none' ? `approval: ${tierOf(p)}` : null,
                  p.verify_deadline_seconds ? `verify within ${describeDeadline(p.verify_deadline_seconds)}` : null,
                  p.compensation ? `rollback: ${p.compensation.command}` : null,
                  p.payload_schema ? 'payload schema' : null,
                ]
                  .filter(Boolean)
                  .map((x) => (
                    <View key={x} style={{ paddingHorizontal: 10, paddingVertical: 5, borderRadius: 999, backgroundColor: C.surface1 }}>
                      <Text style={{ color: C.muted, fontSize: 12 }}>{x}</Text>
                    </View>
                  ))}
              </View>
              <Label>What happens</Label>
              <Step title={`Notify by ${(p.initial_channels || []).join(' and ') || 'no channel'}`} body={p.initial_targets?.length ? `To ${formatTargets(p.initial_targets)}` : null} />
              <Step title={p.ack_required ? `Wait ${p.ack_timeout_seconds}s for someone to answer` : 'No answer needed'} />
              {(p.escalations || []).map((e, n) => (
                <Step key={n} title={`Then ${e.channel} after ${e.after_seconds}s`} body={e.targets?.length ? `To ${formatTargets(e.targets)}` : null} />
              ))}
              <Step title={p.require_approval ? 'Ask for approval' : 'Carry on without approval'} body={p.verify_action ? 'The outcome must be verified' : 'Notification only'} />
              {isAdmin ? (
                <View style={{ flexDirection: 'row', gap: 8, marginTop: 16 }}>
                  <Button title="Edit" kind="secondary" compact onPress={() => setEditing(p)} />
                  <Button title={p.enabled ? 'Disable' : 'Enable'} kind="secondary" compact disabled={loading} onPress={() => putPolicy({ ...p, enabled: !p.enabled })} />
                </View>
              ) : null}
            </Section>
          ))}
        </Panel>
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
      <Text style={{ color: C.muted, fontSize: 11, fontWeight: '600', marginTop: 16, marginBottom: 8 }}>APPROVAL BEFORE ACTING</Text>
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
      <Toggle label="Enabled" value={enabled} onValueChange={setEnabled} />
      <View style={{ marginTop: 12 }}>
      <Section
        title="Advanced"
        sub="Grouping, limits, payload schema and rollback"
        forceOpen={!!(groupError || deadlineError || schemaError || rbError)}
      >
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
      </Section>
      </View>
      <View style={{ marginTop: 16 }}>
        <Button title="Save policy" disabled={loading || !name.trim() || !parseCsv(eventTypes).length} onPress={save} />
      </View>
    </Card>
  );
}

/** The one-line version of a policy, shown on its closed row. */
function summary(p) {
  const steps = p.escalations?.length || 0;
  return [
    (p.initial_channels || []).join(' + '),
    p.ack_required ? `answer within ${p.ack_timeout_seconds}s` : 'no answer needed',
    steps ? `${steps} escalation${steps === 1 ? '' : 's'}` : null,
    p.require_approval ? 'needs approval' : null,
    p.verify_action ? 'outcome verified' : null,
  ]
    .filter(Boolean)
    .join(' · ');
}

function Label({ children }) {
  const { C } = useApp();
  return <Text style={{ color: C.text, fontSize: 13, fontWeight: '600', marginTop: S[4], marginBottom: S[2] }}>{children}</Text>;
}

function Step({ title, body }) {
  const { C } = useApp();
  return (
    <View style={{ paddingVertical: 5 }}>
      <Text style={{ color: C.text, fontSize: 15 }}>{title}</Text>
      {body ? <Text style={{ color: C.muted, fontSize: 13, marginTop: 1 }}>{body}</Text> : null}
    </View>
  );
}
