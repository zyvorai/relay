import React, { useState } from 'react';
import { ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { C } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, SectionTitle } from '../components/UI';

const scenarios = [
  {
    id: 'irrigation-critical',
    title: 'Critical irrigation',
    tag: 'HAPPY PATH',
    body: 'Create a critical farm event, notify the operator, approve an idempotent action, then verify controller telemetry.',
  },
  {
    id: 'notification-failure',
    title: 'FCM failure & retry',
    tag: 'PROVIDER FAILURE',
    body: 'Force the initial FCM attempt to fail. The durable job is retried and can move to the DLQ if the provider never recovers.',
  },
  {
    id: 'verification-failure',
    title: 'Action verification timeout',
    tag: 'PHYSICAL OUTCOME',
    body: 'Execute the action but deliberately withhold verification. Relay refuses to mark the control loop successful.',
  },
  {
    id: 'disease-critical',
    title: 'Critical disease risk',
    tag: 'ALTERNATE WORKFLOW',
    body: 'Exercise the same reliability contract with a different event and action intent.',
  },
];

export function SimulatorScreen() {
  const { width } = useWindowDimensions();
  const { simulate, createEvent, loading } = useApp();
  const cols = width > 1000 ? 2 : 1;
  const [type, setType] = useState('crop.advisory');
  const [severity, setSeverity] = useState('info');
  const [source, setSource] = useState('console-intake');
  const [key, setKey] = useState(() => `manual-${Date.now()}`);

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? 28 : 18, paddingBottom: 100 }}>
      <SectionTitle eyebrow="Chaos without damage" title="Failure simulator" />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 760, marginTop: -6, marginBottom: 22 }}>
        Use these scenarios during a customer PoV. The demo shows failure recovery, idempotency and verification—not
        benchmark latency.
      </Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
        {scenarios.map((s) => (
          <View key={s.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
            <Card style={{ minHeight: 210 }}>
              <Text style={{ color: C.green, fontSize: 9, fontWeight: '900', letterSpacing: 1.2 }}>{s.tag}</Text>
              <Text style={{ color: C.text, fontSize: 21, fontWeight: '900', letterSpacing: -0.5, marginTop: 9 }}>
                {s.title}
              </Text>
              <Text style={{ color: C.muted, fontSize: 12, lineHeight: 19, marginTop: 8, flex: 1 }}>{s.body}</Text>
              <View style={{ marginTop: 18 }}>
                <Button title="RUN SCENARIO" disabled={loading} onPress={() => simulate(s.id)} />
              </View>
            </Card>
          </View>
        ))}
      </View>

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

function Field({ label, value, onChangeText }) {
  return (
    <View style={{ marginTop: 12 }}>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginBottom: 6 }}>
        {label}
      </Text>
      <TextInput
        value={value}
        onChangeText={onChangeText}
        autoCapitalize="none"
        placeholderTextColor={C.muted2}
        style={{
          height: 44,
          borderRadius: 12,
          borderWidth: 1,
          borderColor: C.line,
          backgroundColor: C.panel2,
          color: C.text,
          paddingHorizontal: 12,
          fontSize: 13,
        }}
      />
    </View>
  );
}
