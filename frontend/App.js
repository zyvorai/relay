import '@expo/metro-runtime';
import React from 'react';
import {StatusBar} from 'react-native';
import {AppProvider,useApp} from './src/state/AppContext';
import {LoginScreen} from './src/screens/LoginScreen';
import {Shell} from './src/components/Shell';
import {DashboardScreen} from './src/screens/DashboardScreen';
import {EventsScreen} from './src/screens/EventsScreen';
import {EventDetailScreen} from './src/screens/EventDetailScreen';
import {PoliciesScreen} from './src/screens/PoliciesScreen';
import {ProvidersScreen} from './src/screens/ProvidersScreen';
import {SimulatorScreen} from './src/screens/SimulatorScreen';
import {DLQScreen} from './src/screens/DLQScreen';
function AppBody(){const {session,screen}=useApp();if(!session)return <><StatusBar barStyle="light-content"/><LoginScreen/></>;const screens={dashboard:<DashboardScreen/>,events:<EventsScreen/>,['event-detail']:<EventDetailScreen/>,dlq:<DLQScreen/>,policies:<PoliciesScreen/>,providers:<ProvidersScreen/>,simulator:<SimulatorScreen/>};return <><StatusBar barStyle="light-content"/><Shell>{screens[screen]||screens.dashboard}</Shell></>}
export default function App(){return <AppProvider><AppBody/></AppProvider>}
