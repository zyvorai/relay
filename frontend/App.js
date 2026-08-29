// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import '@expo/metro-runtime';
import React from 'react';
import {StatusBar} from 'react-native';
import {useFonts} from 'expo-font';
import {AppProvider,useApp} from './src/state/AppContext';
import {LoginScreen} from './src/screens/LoginScreen';
import {Shell} from './src/components/Shell';
import {DashboardScreen} from './src/screens/DashboardScreen';
import {EventsScreen} from './src/screens/EventsScreen';
import {EventDetailScreen} from './src/screens/EventDetailScreen';
import {PoliciesScreen} from './src/screens/PoliciesScreen';
import {CategoriesScreen} from './src/screens/CategoriesScreen';
import {ProvidersScreen} from './src/screens/ProvidersScreen';
import {SimulatorScreen} from './src/screens/SimulatorScreen';
import {DLQScreen} from './src/screens/DLQScreen';
import {OnboardingScreen} from './src/screens/OnboardingScreen';
import {SettingsScreen} from './src/screens/SettingsScreen';
import {TenantsScreen} from './src/screens/TenantsScreen';
function AppBody(){const {session,screen,needsOnboarding,isSuperAdmin,mode}=useApp();const barStyle=mode==='dark'?'light-content':'dark-content';if(!session)return <><StatusBar barStyle={barStyle}/><LoginScreen/></>;const screens={dashboard:needsOnboarding?<OnboardingScreen/>:<DashboardScreen/>,events:<EventsScreen/>,['event-detail']:<EventDetailScreen/>,dlq:<DLQScreen/>,categories:<CategoriesScreen/>,policies:<PoliciesScreen/>,providers:<ProvidersScreen/>,simulator:<SimulatorScreen/>,settings:<SettingsScreen/>,onboarding:<OnboardingScreen/>,tenants:<TenantsScreen/>};
  // A superadmin session isn't scoped to any tenant, so every screen except
  // Tenants is inapplicable (and its API calls would 403) — always render
  // Tenants regardless of accumulated `screen` state (URL history, a
  // restored/injected session, etc.), not just as a screens[screen] miss:
  // 'dashboard' is always a valid key, so that fallback alone never fires
  // for a returning superadmin session.
  const resolvedScreen = isSuperAdmin ? 'tenants' : screen;
  return <><StatusBar barStyle={barStyle}/><Shell>{screens[resolvedScreen]||screens.dashboard}</Shell></>}
export default function App(){
  // Web loads Outfit / IBM Plex / JetBrains via theme.js Google Fonts inject.
  // Keep local fonts as native fallback so useFonts still resolves.
  const [fontsLoaded]=useFonts({
    Archivo: require('./assets/fonts/archivo-latin-600.woff2'),
    Inter: require('./assets/fonts/inter-latin.woff2'),
  });
  if(!fontsLoaded) return null;
  return <AppProvider><AppBody/></AppProvider>;
}
