// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Field, SectionTitle, tagColor } from '../components/UI';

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
      <SectionTitle
        eyebrow="Chaos without damage"
        title="Failure simulator"
        right={
          isAdmin ? (
            <Button
              title={showNew ? 'CANCEL' : '+ NEW SCENARIO'}
              kind="secondary"
              compact
              onPress={() => setShowNew((v) => !v)}
            />
          ) : null
        }
      />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 760, marginTop: -6, marginBottom: 22 }}>
        Scenarios are admin-editable event templates — pick which ones matter for your control loop and add your
        own from Onboarding, here, or the Policies screen.
      </Text>

      {isAdmin && showNew ? (
        <View style={{ marginBottom: 20 }}>
          <NewScenarioForm
            onSaved={() => setShowNew(false)}
            putScenario={putScenario}
            loading={loading}
          />
        </View>
      ) : null}

      {scenarios.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {scenarios.map((s) => (
            <View key={s.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <Card style={{ minHeight: 210, opacity: s.enabled ? 1 : 0.5 }}>
                <Text style={{ color: tagColor(C, s.tag || s.type).fg, fontSize: 9, fontWeight: '900', letterSpacing: 1.2 }}>
                  {s.tag || s.type}
                </Text>
                <Text style={{ color: C.text, fontSize: 21, fontWeight: '900', letterSpacing: -0.5, marginTop: 9 }}>
                  {s.label}
                </Text>
                <Text style={{ color: C.muted, fontSize: 12, lineHeight: 19, marginTop: 8, flex: 1 }}>
                  {s.description || s.type}
                </Text>
                <View style={{ marginTop: 18, flexDirection: 'row', gap: 8 }}>
                  <Button
                    title="RUN SCENARIO"
                    icon="play"
                    compact
                    disabled={loading || !s.enabled}
                    onPress={() => simulate(s.id)}
                  />
                  {isAdmin ? (
                    <Button
                      title="DELETE"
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
          ))}
        </View>
      ) : (
        <Card style={{ alignItems: 'center', paddingVertical: 28 }}>
          <Text style={{ color: C.text, fontSize: 14, fontWeight: '800' }}>No scenarios yet</Text>
          <Text style={{ color: C.muted, fontSize: 12, marginTop: 6 }}>
            {isAdmin ? 'Add one above, or use Onboarding to set up your first event type.' : 'Ask an admin to add one.'}
          </Text>
        </Card>
      )}

      <View style={{ marginTop: 28 }}>
        <SectionTitle eyebrow="Manual intake" title="Accept a custom event" />
        <Card>
          <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: 14 }}>
            Posts through the same durable accept path as Pub/Sub push — including idempotency suppression.
          </Text>
          <Field label="TYPE" value={type} onChangeText={setType} />
          <Field label="SEVERITY" value={severity} onChangeText={setSeverity} />
          <Field label="SOURCE" value={source} onChangeText={setSource} />
          <Field label="IDEMPOTENCY KEY" value={key} onChangeText={setKey} />
          <View style={{ marginTop: 16 }}>
            <Button
              title="ACCEPT EVENT"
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
      <Text style={{ color: C.text, fontSize: 14, fontWeight: '900' }}>New scenario</Text>
      <Field label="LABEL" value={label} onChangeText={setLabel} placeholder="Pump pressure low" />
      <Field label="EVENT TYPE" value={type} onChangeText={setType} placeholder="pump.pressure.low" />
      <Field label="SEVERITY" value={severity} onChangeText={setSeverity} placeholder="critical" />
      <Field label="TAG" value={tag} onChangeText={setTag} placeholder="CUSTOM" />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <View style={{ marginTop: 16 }}>
        <Button title="SAVE SCENARIO" disabled={loading || !label.trim() || !type.trim()} onPress={save} />
      </View>
    </Card>
  );
}
