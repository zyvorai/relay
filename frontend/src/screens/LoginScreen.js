// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { FONT, MOTION, R, S, auroraText, glassSection } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Dot, Field } from '../components/UI';

const SSO = [
  { id: 'google', label: 'Continue with Google', icon: 'chrome' },
  { id: 'github', label: 'Continue with GitHub', icon: 'github' },
  { id: 'okta', label: 'Continue with Okta SSO', icon: 'shield' },
  { id: 'azure', label: 'Continue with Microsoft', icon: 'grid' },
];

export function LoginScreen() {
  const { width } = useWindowDimensions();
  const { C, mode, login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc, dashboard } = useApp();
  const [u, setU] = useState('demo');
  const [p, setP] = useState('demo');
  const [t, setT] = useState('');
  const [url, setUrl] = useState(apiURL);
  const [idToken, setIdToken] = useState('');
  const wide = width > 900;
  const oidcOn = !!oidc?.enabled;
  const oidcBrowser = oidcOn && !!(oidc?.authorization_endpoint || oidc?.browser);

  const accepted = dashboard?.accepted_events ?? 16;
  const verified = dashboard?.verified_actions ?? 4;
  const dlq = dashboard?.dlq ?? 2;

  let hostLabel = 'localhost:8080';
  try {
    const u = new URL(apiURL || 'http://localhost:8080');
    hostLabel = `${u.hostname}${u.port ? `:${u.port}` : ''}`;
  } catch {
    /* keep default */
  }

  const form = (
    <ScrollView
      contentContainerStyle={{
        flexGrow: 1,
        justifyContent: 'center',
        padding: wide ? S[7] + 4 : S[6] - 4,
        maxWidth: 460,
        width: '100%',
        alignSelf: 'center',
      }}
      keyboardShouldPersistTaps="handled"
    >
      <Text style={{ color: C.accent, fontSize: 11, fontWeight: '700', letterSpacing: 1.6, fontFamily: FONT.mono }}>
        ACCESS · SECURE
      </Text>
      <Text style={{ color: C.text, fontSize: 28, fontWeight: '600', marginTop: S[2] + 2, fontFamily: FONT.display, letterSpacing: -0.6 }}>
        Sign in to relay
      </Text>
      <Text style={{ color: C.muted, fontSize: 14, marginTop: S[2], lineHeight: 20 }}>
        SSO through your identity provider, or use demo credentials.
      </Text>

      <View style={{ marginTop: S[5] + 2, gap: S[2] + 2 }}>
        {SSO.map((s) => (
          <SSOButton
            key={s.id}
            C={C}
            label={s.label}
            icon={s.icon}
            disabled={loading || (!oidcBrowser && s.id !== 'okta')}
            onPress={() => {
              applyBase(url);
              if (oidcBrowser) startOidcBrowser();
            }}
          />
        ))}
      </View>

      <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[3], marginVertical: S[5] }}>
        <View style={{ flex: 1, height: 1, backgroundColor: C.hairline }} />
        <Text style={{ color: C.muted2, fontSize: 10, fontWeight: '700', letterSpacing: 1.4 }}>OR DEMO</Text>
        <View style={{ flex: 1, height: 1, backgroundColor: C.hairline }} />
      </View>

      <Field label="API BASE URL" value={url} onChangeText={setUrl} onBlur={() => applyBase(url)} placeholder="http://localhost:8080" mono />
      <Field label="EMAIL OR USER" value={u} onChangeText={setU} placeholder="demo" />
      <Field label="PASSWORD" value={p} onChangeText={setP} placeholder="demo" secure />
      <Field label="TENANT (optional — leave blank for the default tenant)" value={t} onChangeText={setT} placeholder="acme" />

      {error ? (
        <View style={{ backgroundColor: C.redSoft, borderRadius: R.md, padding: S[3], marginTop: S[3], borderWidth: 1, borderColor: C.red + '44' }}>
          <Text style={{ color: C.red, fontSize: 12 }}>{error}</Text>
        </View>
      ) : null}

      <View style={{ marginTop: S[4], gap: S[2] + 2 }}>
        <Button
          title={loading ? 'Signing in…' : 'Sign in'}
          disabled={loading}
          onPress={() => {
            applyBase(url);
            login(u, p, t.trim());
          }}
        />
        <Button
          title="Fill demo / demo"
          kind="secondary"
          disabled={loading}
          onPress={() => {
            setU('demo');
            setP('demo');
          }}
        />
      </View>

      {oidcOn && !oidcBrowser ? (
        <View style={{ marginTop: S[5] - 2, paddingTop: S[4], borderTopWidth: 1, borderColor: C.hairline }}>
          <Text style={{ color: C.muted, fontSize: 11, lineHeight: 16, marginBottom: S[2] }}>
            Paste an ID token from your IdP to exchange for a Relay session.
          </Text>
          <Field label="ID TOKEN" value={idToken} onChangeText={setIdToken} placeholder="eyJ…" multiline mono />
          <View style={{ marginTop: S[3] }}>
            <Button
              title="Exchange OIDC token"
              kind="secondary"
              tone="lavender"
              disabled={loading || !idToken.trim()}
              onPress={() => {
                applyBase(url);
                loginOidc(idToken.trim());
              }}
            />
          </View>
        </View>
      ) : null}

      <Text style={{ color: C.muted2, fontSize: 11, textAlign: 'center', marginTop: S[6] - 4, fontFamily: FONT.body }}>
        Apache-2.0 · Copyright 2026 Zyvor AI Labs
      </Text>
    </ScrollView>
  );

  if (!wide) {
    return (
      <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={{ flex: 1, backgroundColor: C.bg }}>
        {form}
      </KeyboardAvoidingView>
    );
  }

  return (
    <KeyboardAvoidingView behavior={Platform.OS === 'ios' ? 'padding' : undefined} style={{ flex: 1, flexDirection: 'row', backgroundColor: C.bg }}>
      <View style={{ flex: 1.15, position: 'relative', padding: S[7] + 4, justifyContent: 'space-between' }} className="login-fiber">
        <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[3] }}>
          <View
            style={{
              width: 36,
              height: 36,
              borderRadius: 12,
              borderWidth: 1,
              borderColor: C.line,
              backgroundColor: C.panel,
              alignItems: 'center',
              justifyContent: 'center',
            }}
            className="aurora-ring"
          >
            <Text style={{ color: C.text, fontWeight: '700', fontSize: 13, fontFamily: FONT.mono }}>R</Text>
          </View>
          <View>
            <Text style={{ color: C.text, fontWeight: '600', fontSize: 16, fontFamily: FONT.display }}>zyvor · relay</Text>
            <Text style={{ color: C.muted2, fontSize: 10, letterSpacing: 1.4, fontWeight: '600', marginTop: 2 }}>
              RELIABILITY CONTROL PLANE
            </Text>
          </View>
        </View>

        <View style={{ flex: 1, justifyContent: 'center', maxWidth: 560 }}>
          <Text style={{ color: C.accent, fontSize: 12, fontWeight: '700', letterSpacing: 1.6, fontFamily: FONT.mono }}>
            OPERATOR CONSOLE · V2.4
          </Text>
          <Text
            style={{
              color: C.text,
              fontSize: 42,
              fontWeight: '600',
              letterSpacing: -1.4,
              marginTop: S[4],
              lineHeight: 48,
              fontFamily: FONT.display,
            }}
          >
            Reliability you can <Text style={auroraText(C.accent)}>prove</Text>,{'\n'}not just hope for.
          </Text>
          <Text style={{ color: C.muted, fontSize: 15, lineHeight: 22, marginTop: S[4], maxWidth: 480 }}>
            Every event tracked from acceptance through verification — durable events, ACK, idempotent actions, verified
            outcomes.
          </Text>

          <View style={{ flexDirection: 'row', gap: S[7] - 4, marginTop: S[7] - 4 }}>
            <Stat value={accepted} label="ACCEPTED" C={C} />
            <Stat value={verified} label="VERIFIED" C={C} />
            <Stat value={dlq} label="DLQ" C={C} />
          </View>
        </View>

        <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] }}>
          <Dot tone="green" pulse size={7} label="live" />
          <Text style={{ color: C.muted2, fontSize: 11, fontFamily: FONT.mono }}>
            LIVE · {hostLabel} · self-signed TLS · single binary
          </Text>
        </View>
      </View>

      <View
        style={{
          flex: 0.9,
          borderLeftWidth: 1,
          borderColor: C.navBorder,
          backgroundColor: mode === 'dark' ? C.panel2 : C.panel,
          ...glassSection(C, mode === 'dark'),
        }}
      >
        {form}
      </View>
    </KeyboardAvoidingView>
  );
}

function Stat({ value, label, C }) {
  return (
    <View>
      <Text style={{ color: C.text, fontSize: 32, fontWeight: '600', fontFamily: FONT.display, letterSpacing: -1 }}>{value}</Text>
      <Text style={{ color: C.muted2, fontSize: 11, fontWeight: '700', letterSpacing: 1.2, marginTop: 4 }}>{label}</Text>
    </View>
  );
}

function SSOButton({ C, label, icon, onPress, disabled }) {
  const [hover, setHover] = useState(false);
  return (
    <Pressable
      disabled={disabled}
      onPress={onPress}
      onHoverIn={() => setHover(true)}
      onHoverOut={() => setHover(false)}
      style={({ pressed }) => ({
        height: 44,
        borderRadius: R.md,
        borderWidth: 1,
        borderColor: C.line,
        backgroundColor: hover ? C.navHover : C.surface1,
        flexDirection: 'row',
        alignItems: 'center',
        paddingHorizontal: S[3] + 2,
        gap: S[3],
        opacity: disabled ? 0.55 : pressed ? 0.82 : 1,
        transform: [{ translateY: hover && !disabled ? -1 : 0 }, { scale: pressed && !disabled ? 0.98 : 1 }],
        ...MOTION.fast,
      })}
    >
      <Feather name={icon} size={16} color={C.text} />
      <Text style={{ color: C.text, fontSize: 13, fontWeight: '500', flex: 1, fontFamily: FONT.body }}>{label}</Text>
      <Feather name="arrow-right" size={14} color={C.muted2} />
    </Pressable>
  );
}
