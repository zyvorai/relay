// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card } from '../components/UI';
import { PageHeader } from '../components/PageHeader';
import { PolicyForm } from './PoliciesScreen';
import { NewScenarioForm } from './SimulatorScreen';

// Admin-only guided setup, shown automatically when a tenant has no
// policies/scenarios yet (see needsOnboarding in AppContext).
export function OnboardingScreen() {
  const { width } = useWindowDimensions();
  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <OnboardingConsole />
    </ScrollView>
  );
}

// Extracted so OnboardingScreen.web.js can mount the real, functional wizard
// as the final "console" chapter of its apple.com/airpods-style scroll story.
export function OnboardingConsole() {
  const { C, policies, scenarios, putPolicy, putScenario, loading, setScreen } = useApp();
  const [policyDone, setPolicyDone] = useState(policies.length > 0);
  const [scenarioDone, setScenarioDone] = useState(scenarios.length > 0);

  return (
    <>
      <PageHeader
        title="Onboarding."
        sub="Define the event types you care about and the reliability contract that governs them."
      />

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
            <>
              <Card style={{ marginBottom: 12 }}>
                <Text style={{ color: C.text, fontSize: 13, fontWeight: '700' }}>Fastest path: pick a category</Text>
                <Text style={{ color: C.muted, fontSize: 12, marginTop: 4, lineHeight: 17 }}>
                  Farm, Firewater, Remote-Edge, and Fleet are generic templates you can apply in one step — they create the
                  policy, wire the action target, and seed the matching relay-edge simulator for you.
                </Text>
                <View style={{ marginTop: 10 }}>
                  <Button title="Go to Categories" kind="secondary" compact onPress={() => setScreen('categories')} />
                </View>
              </Card>
              <Text style={{ color: C.muted2, fontSize: 11, marginBottom: 8 }}>— or build a custom policy from scratch —</Text>
              <PolicyForm policy={{}} putPolicy={putPolicy} loading={loading} onSaved={() => setPolicyDone(true)} />
            </>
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
            <Text style={{ color: C.muted, fontSize: 12, marginTop: 6, lineHeight: 18 }}>
              Next: open Settings to configure OIDC, action targets, verify probe, and notify channels remotely — no on-site visit required for Relay config.
            </Text>
            <View style={{ marginTop: 14, flexDirection: 'row', flexWrap: 'wrap', gap: 10 }}>
              <PressableLink label="Go to Settings" onPress={() => setScreen('settings')} />
              <PressableLink label="Go to Simulator" onPress={() => setScreen('simulator')} />
              <PressableLink label="Go to Dashboard" onPress={() => setScreen('dashboard')} />
            </View>
          </Card>
        ) : null}
      </View>
    </>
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
