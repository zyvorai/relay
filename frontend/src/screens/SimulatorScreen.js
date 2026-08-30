// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Field, tagColor } from '../components/UI';
import { PageHeader } from '../components/PageHeader';

export function SimulatorScreen() {
  const { width } = useWindowDimensions();
  const { C, scenarios, simulate, createEvent, putScenario, deleteScenario, confirm, isAdmin, loading } = useApp();
  const cols = width > 1000 ? 2 : 1;
  const [type, setType] = useState('crop.advisory');
  const [severity, setSeverity] = useState('info');
  const [source, setSource] = useState('console-intake');
  const [key, setKey] = useState(() => `manual-${Date.now()}`);
  const [showNew, setShowNew] = useState(false);

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Verification harness · L0–L11"
        title="Simulator"
        sub="Inject failures, floods, and forge freezes to prove the loop under duress. Scenarios are admin-editable event templates."
        right={
          isAdmin ? (
            <Button
              title={showNew ? 'Cancel' : '+ New scenario'}
              kind="secondary"
              compact
              onPress={() => setShowNew((v) => !v)}
            />
          ) : null
        }
      />

      {isAdmin && showNew ? (
        <View style={{ marginBottom: 20 }}>
          <NewScenarioForm onSaved={() => setShowNew(false)} putScenario={putScenario} loading={loading} />
        </View>
      ) : null}

      {scenarios.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {scenarios.map((s) => {
            const tone = tagColor(C, s.tag || s.type);
            return (
              <View key={s.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
                <Card style={{ minHeight: 210, opacity: s.enabled ? 1 : 0.5 }}>
                  <View
                    style={{
                      alignSelf: 'flex-start',
                      paddingHorizontal: 8,
                      paddingVertical: 4,
                      borderRadius: 8,
                      backgroundColor: tone.bg,
                      borderWidth: 1,
                      borderColor: tone.fg + '44',
                    }}
                  >
                    <Text style={{ color: tone.fg, fontSize: 9, fontWeight: '800', letterSpacing: 1.1, fontFamily: FONT.mono }}>
                      {(s.tag || s.type || 'SCENARIO').toUpperCase()}
                    </Text>
                  </View>
                  <Text style={{ color: C.text, fontSize: 20, fontWeight: '700', letterSpacing: -0.4, marginTop: 12, fontFamily: FONT.display }}>
                    {s.label}
                  </Text>
                  <Text style={{ color: C.muted, fontSize: 12, lineHeight: 19, marginTop: 8, flex: 1 }}>
                    {s.description || s.type}
                  </Text>
                  <View style={{ marginTop: 18, flexDirection: 'row', gap: 8 }}>
                    <Button
                      title="Run scenario"
                      icon="play"
                      compact
                      disabled={loading || !s.enabled}
                      onPress={() => simulate(s.id)}
                    />
                    {isAdmin ? (
                      <Button
                        title="Delete"
                        icon="trash-2"
                        kind="danger"
                        compact
                        disabled={loading}
                        onPress={async () => {
                          if (await confirm('Delete scenario?', `"${s.label}" will be removed permanently.`)) {
                            deleteScenario(s.id);
                          }
                        }}
                      />
                    ) : null}
                  </View>
                </Card>
              </View>
            );
          })}
        </View>
      ) : (
        <Card style={{ alignItems: 'center', paddingVertical: 28 }}>
          <Text style={{ color: C.text, fontSize: 15, fontWeight: '700', fontFamily: FONT.display }}>No scenarios yet</Text>
          <Text style={{ color: C.muted, fontSize: 12, marginTop: 6 }}>
            {isAdmin ? 'Add one above, or use Onboarding to set up your first event type.' : 'Ask an admin to add one.'}
          </Text>
        </Card>
      )}

      <View style={{ marginTop: 32 }}>
        <PageHeader
          eyebrow="Manual intake"
          title="Accept a custom event"
          sub="Posts through the same durable accept path as Pub/Sub push — including idempotency suppression."
          style={{ marginBottom: S[4] }}
        />
        <Card>
          <Field label="TYPE" value={type} onChangeText={setType} mono />
          <Field label="SEVERITY" value={severity} onChangeText={setSeverity} mono />
          <Field label="SOURCE" value={source} onChangeText={setSource} mono />
          <Field label="IDEMPOTENCY KEY" value={key} onChangeText={setKey} mono />
          <View style={{ marginTop: 16 }}>
            <Button
              title="Accept event"
              disabled={loading || !type.trim() || !key.trim()}
              onPress={() =>
                createEvent({
                  type: type.trim(),
                  source: source.trim() || 'console',
                  severity: severity.trim() || 'info',
                  idempotency_key: key.trim(),
                  data: { recipient: 'demo-device-token', origin: 'console' },
                }).then(() => setKey(`manual-${Date.now()}`))
              }
            />
          </View>
        </Card>
      </View>
    </ScrollView>
  );
}

export function NewScenarioForm({ onSaved, putScenario, loading }) {
  const { C } = useApp();
  const [label, setLabel] = useState('');
  const [type, setType] = useState('');
  const [severity, setSeverity] = useState('info');
  const [tag, setTag] = useState('CUSTOM');
  const [description, setDescription] = useState('');

  const save = () => {
    const id = label
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/(^-|-$)/g, '');
    if (!id || !type.trim()) return;
    putScenario({
      id,
      label: label.trim(),
      type: type.trim(),
      severity: severity.trim() || 'info',
      tag: tag.trim(),
      description: description.trim(),
      enabled: true,
      sample_data: { recipient: 'demo-device-token' },
    }).then(() => {
      setLabel('');
      setType('');
      setDescription('');
      onSaved?.();
    });
  };

  return (
    <Card>
      <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display }}>New scenario</Text>
      <Field label="LABEL" value={label} onChangeText={setLabel} placeholder="Pump pressure low" />
      <Field label="EVENT TYPE" value={type} onChangeText={setType} placeholder="pump.pressure.low" mono />
      <Field label="SEVERITY" value={severity} onChangeText={setSeverity} placeholder="critical" mono />
      <Field label="TAG" value={tag} onChangeText={setTag} placeholder="CUSTOM" mono />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <View style={{ marginTop: 16 }}>
        <Button title="Save scenario" disabled={loading || !label.trim() || !type.trim()} onPress={save} />
      </View>
    </Card>
  );
}
