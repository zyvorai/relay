// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useEffect, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { useApp } from '../state/AppContext';
import { Field } from '../components/UI';
import { ZyvorLockup } from '../components/BrandMark';
import { FONT, LIGHT, R, ZYVOR_ORANGE } from '../theme';

const REMEMBER_USER_KEY = 'revati-login-remember-username';
const REMEMBER_FLAG_KEY = 'revati-login-remember-me';

// Always light + brand orange here, regardless of the app's dark/light
// toggle — mirrors the web login, which is likewise pinned to light chrome.
const C = LIGHT;

export function LoginScreen() {
  const { login, loading, error, apiURL, applyBase } = useApp();
  const [username, setUsername] = useState('demo');
  const [password, setPassword] = useState('demo');
  const [tenant, setTenant] = useState('');
  const [url, setUrl] = useState(apiURL);
  const [rememberMe, setRememberMe] = useState(false);
  const [advanced, setAdvanced] = useState(false);

  useEffect(() => {
    if (typeof localStorage === 'undefined') return;
    const remembered = localStorage.getItem(REMEMBER_FLAG_KEY) === 'true';
    const saved = localStorage.getItem(REMEMBER_USER_KEY);
    if (remembered && saved) {
      setUsername(saved);
      setRememberMe(true);
    }
  }, []);

  const submit = async () => {
    applyBase(url);
    const ok = await login(username.trim(), password, tenant.trim());
    if (ok && typeof localStorage !== 'undefined') {
      if (rememberMe) {
        localStorage.setItem(REMEMBER_USER_KEY, username.trim());
        localStorage.setItem(REMEMBER_FLAG_KEY, 'true');
      } else {
        localStorage.removeItem(REMEMBER_USER_KEY);
        localStorage.removeItem(REMEMBER_FLAG_KEY);
      }
    }
  };

  return (
    <View style={{ flex: 1, backgroundColor: C.bg, alignItems: 'center', justifyContent: 'center', padding: 24 }}>
      <View
        style={{
          width: '100%',
          maxWidth: 400,
          backgroundColor: C.panel,
          borderRadius: R.xl,
          borderWidth: 1,
          borderColor: C.line,
          overflow: 'hidden',
        }}
      >
        <View style={{ padding: 24 }}>
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10, marginBottom: 6 }}>
            <ZyvorLockup size={36} wordmarkColor={C.text} />
            <Text style={{ color: C.muted, fontFamily: FONT.display, fontSize: 15, fontWeight: '500' }}>Revati</Text>
          </View>
          <Text style={{ color: C.text, fontFamily: FONT.display, fontSize: 20, fontWeight: '600', letterSpacing: -0.4, marginBottom: 18 }}>
            Reliability you can prove.
          </Text>

          {error ? (
            <View style={{ backgroundColor: C.redSoft, padding: 10, borderRadius: 8, marginBottom: 12, borderWidth: 1, borderColor: C.red + '55' }}>
              <Text style={{ color: C.red, fontSize: 12, fontFamily: FONT.body }}>{error}</Text>
            </View>
          ) : null}

          <Field label="Username" value={username} onChangeText={setUsername} colors={C} />
          <Field label="Password" value={password} onChangeText={setPassword} secure colors={C} />

          <Pressable
            onPress={() => setRememberMe((v) => !v)}
            style={{ flexDirection: 'row', alignItems: 'center', gap: 8, marginTop: 12, marginBottom: 14 }}
          >
            <View
              style={{
                width: 16,
                height: 16,
                borderRadius: 4,
                borderWidth: 1,
                borderColor: C.line,
                backgroundColor: rememberMe ? ZYVOR_ORANGE : 'transparent',
              }}
            />
            <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.body }}>Remember username</Text>
          </Pressable>

          <Pressable
            onPress={submit}
            disabled={loading}
            style={{
              minHeight: 44,
              borderRadius: R.pill,
              backgroundColor: ZYVOR_ORANGE,
              alignItems: 'center',
              justifyContent: 'center',
              opacity: loading ? 0.6 : 1,
            }}
          >
            <Text style={{ color: '#fff', fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>
              {loading ? 'Signing in…' : 'Sign In'}
            </Text>
          </Pressable>

          <Pressable onPress={() => setAdvanced((v) => !v)} style={{ marginTop: 16 }}>
            <Text style={{ color: ZYVOR_ORANGE, fontSize: 12, fontFamily: FONT.body }}>
              {advanced ? 'Hide advanced' : 'Advanced options'}
            </Text>
          </Pressable>
          {advanced ? (
            <View style={{ marginTop: 8 }}>
              <Field label="API base URL" value={url} onChangeText={setUrl} colors={C} />
              <Field label="Tenant (optional)" value={tenant} onChangeText={setTenant} colors={C} />
            </View>
          ) : null}
        </View>
      </View>
    </View>
  );
}
