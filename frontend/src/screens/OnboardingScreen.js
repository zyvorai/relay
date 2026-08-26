// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S } from '../theme';
import { useApp } from '../state/AppContext';
import { Card, SectionTitle } from '../components/UI';
import { PolicyForm } from './PoliciesScreen';
import { NewScenarioForm } from './SimulatorScreen';

// Admin-only guided setup, shown automatically when a tenant has no
// policies/scenarios yet (see needsOnboarding in AppContext). Lets an
// admin define their first event type + reliability policy in one place,
// instead of inheriting the demo's fasal example data.
export function OnboardingScreen() {
  const { width } = useWindowDimensions();
  const { C, policies, scenarios, putPolicy, putScenario, loading, setScreen } = useApp();
  const [policyDone, setPolicyDone] = useState(policies.length > 0);
  const [scenarioDone, setScenarioDone] = useState(scenarios.length > 0);

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <SectionTitle
        eyebrow="Welcome"
        title="Set up your first event type"
      />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 720, marginTop: -6, marginBottom: 20 }}>
        Relay ships with no assumptions about your domain. Define the event types you care about and the
        reliability contract that governs them — you can add more, or edit these, anytime from Policies and
        Simulator.
      </Text>

      <View style={{ gap: 18 }}>
        <View>
          <Text style={stepLabel(C)}>STEP 1 · POLICY</Text>
          <Text style={{ color: C.text, fontSize: 15, fontWeight: '800', marginBottom: 10 }}>
            What reliability contract should govern your events?
          </Text>
          {policyDone ? (
            <Card>
              <Text style={{ color: C.green, fontSize: 12, fontWeight: '800' }}>✓ Policy configured</Text>
            </Card>
          ) : (
            <PolicyForm policy={{}} putPolicy={putPolicy} loading={loading} onSaved={() => setPolicyDone(true)} />
          )}
        </View>

        <View>
          <Text style={stepLabel(C)}>STEP 2 · SCENARIO</Text>
          <Text style={{ color: C.text, fontSize: 15, fontWeight: '800', marginBottom: 10 }}>
            Add a sample event you can run from the Simulator
          </Text>
          {scenarioDone ? (
            <Card>
              <Text style={{ color: C.green, fontSize: 12, fontWeight: '800' }}>✓ Scenario configured</Text>
            </Card>
          ) : (
            <NewScenarioForm putScenario={putScenario} loading={loading} onSaved={() => setScenarioDone(true)} />
          )}
        </View>

        {policyDone && scenarioDone ? (
          <Card elevated>
            <Text style={{ color: C.accent, fontSize: 14, fontWeight: '900' }}>You're set up.</Text>
            <Text style={{ color: C.muted, fontSize: 12, marginTop: 6 }}>
              Head to the Simulator to run your new scenario, or Policies to add more event types.
            </Text>
            <View style={{ marginTop: 14, flexDirection: 'row', gap: 10 }}>
              <PressableLink label="Go to Simulator" onPress={() => setScreen('simulator')} />
              <PressableLink label="Go to Dashboard" onPress={() => setScreen('dashboard')} />
            </View>
          </Card>
        ) : null}
      </View>
    </ScrollView>
  );
}

function PressableLink({ label, onPress }) {
  const { C } = useApp();
  return (
    <Text onPress={onPress} style={{ color: C.accent, fontSize: 12, fontWeight: '800', textDecorationLine: 'underline' }}>
      {label} →
    </Text>
  );
}

const stepLabel = (C) => ({ color: C.accent, fontSize: 10, fontWeight: '900', letterSpacing: 1.2, marginBottom: 6 });
