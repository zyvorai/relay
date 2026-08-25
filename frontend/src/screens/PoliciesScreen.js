import React from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { C } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Card, Empty, SectionTitle } from '../components/UI';

export function PoliciesScreen() {
  const { width } = useWindowDimensions();
  const { policies } = useApp();
  const cols = width > 1000 ? 2 : 1;
  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? 28 : 18, paddingBottom: 100 }}>
      <SectionTitle eyebrow="Policy as reliability" title="Control-loop policies" />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 720, marginTop: -6, marginBottom: 20 }}>
        Policies decide what must be durable, which channel goes first, when to escalate, whether human approval is
        mandatory, and whether an action may close without verification.
      </Text>
      {policies.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {policies.map((p) => (
            <View key={p.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <Card>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 12 }}>
                  <View style={{ flex: 1 }}>
                    <Text style={{ color: C.text, fontSize: 18, fontWeight: '900' }}>{p.name}</Text>
                    <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginTop: 6 }}>{p.description}</Text>
                  </View>
                  <Badge state={p.enabled ? 'verified' : 'failed'} label={p.enabled ? 'ENABLED' : 'DISABLED'} />
                </View>
                <Text style={cap}>MATCH</Text>
                <View style={{ flexDirection: 'row', gap: 6, flexWrap: 'wrap' }}>
                  {[...(p.event_types || []), ...(p.severities || [])].map((x) => (
                    <View key={x} style={chip}>
                      <Text style={chipText}>{x}</Text>
                    </View>
                  ))}
                </View>
                <Text style={cap}>DELIVERY CONTRACT</Text>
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

const cap = {
  color: C.muted2,
  fontSize: 9,
  fontWeight: '900',
  letterSpacing: 1.2,
  marginTop: 18,
  marginBottom: 9,
};
const chip = {
  paddingHorizontal: 9,
  paddingVertical: 6,
  borderRadius: 8,
  backgroundColor: C.panel3,
  borderWidth: 1,
  borderColor: C.line,
};
const chipText = { color: C.muted, fontSize: 10, fontWeight: '700' };

function Step({ n, title, body }) {
  return (
    <View style={{ flexDirection: 'row', gap: 10, paddingVertical: 8 }}>
      <View
        style={{
          width: 27,
          height: 27,
          borderRadius: 8,
          backgroundColor: C.greenSoft,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Text style={{ color: C.green, fontSize: 9, fontWeight: '900' }}>{n}</Text>
      </View>
      <View>
        <Text style={{ color: C.text, fontSize: 12, fontWeight: '800' }}>{title}</Text>
        <Text style={{ color: C.muted, fontSize: 10, marginTop: 2 }}>{body}</Text>
      </View>
    </View>
  );
}
