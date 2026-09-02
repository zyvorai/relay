// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { KeyboardAvoidingView, Platform, ScrollView, Text, View } from 'react-native';
import { useApp } from '../state/AppContext';
import { Button, Field } from '../components/UI';
import { FONT, S } from '../theme';

/** Native fallback — web uses LoginScreen.web.js (Apple Store chapter login). */
export function LoginScreen() {
  const { login, loading, error, apiURL, applyBase } = useApp();
  const [u, setU] = useState('demo');
  const [p, setP] = useState('demo');
  const [t, setT] = useState('');
  const [url, setUrl] = useState(apiURL);

  return (
    <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={{ flex: 1, backgroundColor: '#f5f5f7' }}>
      <ScrollView contentContainerStyle={{ flexGrow: 1, justifyContent: 'center', padding: S[6], maxWidth: 420, width: '100%', alignSelf: 'center' }}>
        <Text style={{ fontSize: 28, fontWeight: '600', color: '#1d1d1f', fontFamily: FONT.display, letterSpacing: -0.5 }}>Relay</Text>
        <Text style={{ fontSize: 15, color: '#6e6e73', marginTop: S[2], lineHeight: 22 }}>Sign in to continue.</Text>
        <View style={{ marginTop: S[5] }}>
          <Field label="API BASE URL" value={url} onChangeText={setUrl} onBlur={() => applyBase(url)} placeholder="http://localhost:8080" mono />
          <Field label="USERNAME" value={u} onChangeText={setU} placeholder="demo" />
          <Field label="PASSWORD" value={p} onChangeText={setP} placeholder="demo" secure />
          <Field label="TENANT (optional)" value={t} onChangeText={setT} placeholder="acme" />
          {error ? (
            <View style={{ backgroundColor: 'rgba(255,59,48,0.12)', borderRadius: 12, padding: S[3], marginTop: S[3] }}>
              <Text style={{ color: '#ff3b30', fontSize: 12 }}>{error}</Text>
            </View>
          ) : null}
          <View style={{ marginTop: S[4], gap: S[2] }}>
            <Button title={loading ? 'Signing in…' : 'Sign in'} disabled={loading} onPress={() => { applyBase(url); login(u, p, t.trim()); }} />
          </View>
        </View>
      </ScrollView>
    </KeyboardAvoidingView>
  );
}
