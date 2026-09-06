// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { useApp } from '../state/AppContext';
import { Button, Field } from '../components/UI';
import { BrandMark } from '../components/BrandMark';
import { FONT, R } from '../theme';

const REMEMBER_USER_KEY = 'relay-login-remember-username';
const REMEMBER_FLAG_KEY = 'relay-login-remember-me';

export function LoginScreen() {
  const { C, login, loading, error, apiURL, applyBase } = useApp();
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
    <View style={{ flex: 1, backgroundColor: '#000', alignItems: 'center', justifyContent: 'center', padding: 24 }}>
      <View
        style={{
          width: '100%',
          maxWidth: 400,
          backgroundColor: '#0c0c0c',
          borderRadius: R.xl,
          borderWidth: 1,
          borderColor: C.line,
          overflow: 'hidden',
        }}
      >
        <View
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            gap: 8,
            paddingHorizontal: 14,
            paddingVertical: 12,
            backgroundColor: '#1a1a1a',
            borderBottomWidth: 1,
            borderColor: C.line,
          }}
        >
          <View style={{ width: 12, height: 12, borderRadius: 6, backgroundColor: '#ff5f57' }} />
          <View style={{ width: 12, height: 12, borderRadius: 6, backgroundColor: '#febc2e' }} />
          <View style={{ width: 12, height: 12, borderRadius: 6, backgroundColor: '#28c840' }} />
          <Text style={{ flex: 1, textAlign: 'center', color: C.muted2, fontSize: 12, fontFamily: FONT.mono, marginRight: 48 }}>
            relay — bash
          </Text>
        </View>

        <View style={{ padding: 20 }}>
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10, marginBottom: 14 }}>
            <BrandMark size={28} />
            <View>
              <Text style={{ color: C.accent, fontFamily: FONT.mono, fontSize: 14, fontWeight: '600' }}>zyvor@relay</Text>
              <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.mono }}>auth --interactive</Text>
            </View>
          </View>

          {error ? (
            <View style={{ backgroundColor: C.redSoft, padding: 10, borderRadius: 8, marginBottom: 12, borderWidth: 1, borderColor: C.red + '55' }}>
              <Text style={{ color: C.red, fontSize: 12, fontFamily: FONT.mono }}>{error}</Text>
            </View>
          ) : null}

          <Field label="username" value={username} onChangeText={setUsername} />
          <Field label="password" value={password} onChangeText={setPassword} secure />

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
                backgroundColor: rememberMe ? C.accent : 'transparent',
              }}
            />
            <Text style={{ color: C.muted, fontSize: 12, fontFamily: FONT.mono }}>remember username</Text>
          </Pressable>

          <Button title={loading ? 'signing in…' : './sign-in'} onPress={submit} disabled={loading} />

          <Pressable onPress={() => setAdvanced((v) => !v)} style={{ marginTop: 16 }}>
            <Text style={{ color: C.lavender, fontSize: 12, fontFamily: FONT.mono }}>
              {advanced ? '# hide advanced' : '# advanced'}
            </Text>
          </Pressable>
          {advanced ? (
            <View style={{ marginTop: 8 }}>
              <Field label="api base url" value={url} onChangeText={setUrl} />
              <Field label="tenant (optional)" value={tenant} onChangeText={setTenant} />
            </View>
          ) : null}
        </View>
      </View>
    </View>
  );
}
