// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import '@expo/metro-runtime';
import React from 'react';
import { StatusBar } from 'react-native';
import { AppProvider, useApp } from './src/state/AppContext';
import { LoginScreen } from './src/screens/LoginScreen';
import { Shell } from './src/components/Shell';
import { DashboardScreen } from './src/screens/DashboardScreen';
import { EventsScreen } from './src/screens/EventsScreen';
import { EventDetailScreen } from './src/screens/EventDetailScreen';
import { PoliciesScreen } from './src/screens/PoliciesScreen';
import { CategoriesScreen } from './src/screens/CategoriesScreen';
import { ProvidersScreen } from './src/screens/ProvidersScreen';
import { SimulatorScreen } from './src/screens/SimulatorScreen';
import { DLQScreen } from './src/screens/DLQScreen';
import { OnboardingScreen } from './src/screens/OnboardingScreen';
import { SettingsScreen } from './src/screens/SettingsScreen';
import { TenantsScreen } from './src/screens/TenantsScreen';
import { ActionsScreen } from './src/screens/ActionsScreen';
import { OnCallScreen } from './src/screens/OnCallScreen';
import { SilencesScreen } from './src/screens/SilencesScreen';
import './src/theme';

function AppBody() {
  const { session, screen, needsOnboarding, isSuperAdmin, mode } = useApp();
  const barStyle = mode === 'dark' ? 'light-content' : 'dark-content';
  if (!session)
    return (
      <>
        <StatusBar barStyle="light-content" />
        <LoginScreen />
      </>
    );
  const screens = {
    dashboard: needsOnboarding ? <OnboardingScreen /> : <DashboardScreen />,
    events: <EventsScreen />,
    'event-detail': <EventDetailScreen />,
    dlq: <DLQScreen />,
    actions: <ActionsScreen />,
    categories: <CategoriesScreen />,
    policies: <PoliciesScreen />,
    oncall: <OnCallScreen />,
    silences: <SilencesScreen />,
    providers: <ProvidersScreen />,
    simulator: <SimulatorScreen />,
    settings: <SettingsScreen />,
    onboarding: <OnboardingScreen />,
    tenants: <TenantsScreen />,
  };
  const resolvedScreen = isSuperAdmin ? 'tenants' : screen;
  return (
    <>
      <StatusBar barStyle={barStyle} />
      <Shell>{screens[resolvedScreen] || screens.dashboard}</Shell>
    </>
  );
}

export default function App() {
  return (
    <AppProvider>
      <AppBody />
    </AppProvider>
  );
}
