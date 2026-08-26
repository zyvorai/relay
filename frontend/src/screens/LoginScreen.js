// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, Text, View, useWindowDimensions } from 'react-native';
import { FONT, MOTION, R, S, SHADOW, gradientText } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Dot, Field } from '../components/UI';

export function LoginScreen() {
  const { width } = useWindowDimensions();
  const { C, login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
  const [u, setU] = useState('demo');
  const [p, setP] = useState('demo');
  const [url, setUrl] = useState(apiURL);
  const [idToken, setIdToken] = useState('');
  const wide = width > 800;
  const oidcOn = !!oidc?.enabled;
  const oidcBrowser = oidcOn && !!(oidc?.authorization_endpoint || oidc?.browser);

  return (
    <KeyboardAvoidingView
      behavior={Platform.OS === 'ios' ? 'padding' : undefined}
      style={{ flex: 1, backgroundColor: C.bg }}
    >
      <View style={{ flex: 1, flexDirection: wide ? 'row' : 'column' }}>
        <View
          style={{
            flex: wide ? 1.1 : 0,
            padding: wide ? S[8] + 8 : S[6],
            justifyContent: 'space-between',
            minHeight: wide ? undefined : 260,
            backgroundColor: C.darkDeep,
            borderRightWidth: wide ? 1 : 0,
            borderBottomWidth: wide ? 0 : 1,
            borderColor: C.line,
          }}
        >
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] + 2 }}>
            <View
              style={{
                width: 34,
                height: 34,
                borderRadius: R.sm + 2,
                backgroundColor: C.accent,
                alignItems: 'center',
                justifyContent: 'center',
                shadowColor: C.accent,
                shadowOpacity: 0.45,
                shadowRadius: 10,
                shadowOffset: { width: 0, height: 2 },
              }}
            >
              <Text style={{ color: '#FFFFFF', fontWeight: '800', fontSize: 16, fontFamily: FONT.display }}>R</Text>
            </View>
            <View>
              <Text style={{ color: C.heroText, fontWeight: '700', fontSize: 16, letterSpacing: 0.3, fontFamily: FONT.display }}>ZYVOR RELAY</Text>
              <Text style={{ color: C.heroMuted, fontSize: 10, letterSpacing: 1 }}>RELIABILITY CONTROL PLANE</Text>
            </View>
          </View>
          <View style={{ maxWidth: 650, marginVertical: S[6] }}>
            <Text style={{ color: C.accent, fontSize: 11, fontWeight: '900', letterSpacing: 1.8 }}>
              NEVER LOSE THE CONTROL LOOP
            </Text>
            <Text
              style={{
                fontSize: wide ? 52 : 34,
                fontWeight: '700',
                letterSpacing: -2,
                lineHeight: wide ? 56 : 39,
                marginTop: S[3] + 1,
                fontFamily: FONT.display,
                ...gradientText(C.accent, C.mistBlue, C.heroText),
              }}
            >
              Know the event survived. Know the action happened.
            </Text>
            <Text style={{ color: C.heroMuted, fontSize: 15, lineHeight: 23, maxWidth: 560, marginTop: S[4] + 2 }}>
              Durable events, acknowledged notifications, idempotent actions and verifiable outcomes.
            </Text>
          </View>
          <View style={{ flexDirection: 'row', gap: S[6] - 6, flexWrap: 'wrap' }}>
            {[
              ['0', 'accepted event loss'],
              ['1×', 'action side effect'],
              ['100%', 'audit trace'],
            ].map(([v, l]) => (
              <View key={l}>
                <Text style={{ color: C.heroText, fontSize: 20, fontWeight: '800', fontFamily: FONT.display }}>{v}</Text>
                <Text
                  style={{
                    color: C.heroMuted,
                    fontSize: 10,
                    marginTop: 3,
                    textTransform: 'uppercase',
                    letterSpacing: 0.7,
                  }}
                >
                  {l}
                </Text>
              </View>
            ))}
          </View>
        </View>
        <View style={{ flex: 1, padding: S[6], alignItems: 'center', justifyContent: 'center' }}>
          <View
            style={{
              width: '100%',
              maxWidth: 440,
              backgroundColor: C.panel,
              borderWidth: 1,
              borderColor: C.line,
              borderRadius: R.xl,
              padding: S[6] - 2,
              ...SHADOW.e2,
            }}
          >
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] }}>
              <Dot />
              <Text style={{ color: C.green, fontWeight: '800', fontSize: 11, letterSpacing: 1 }}>
                {oidcOn ? 'OIDC + DEMO READY' : 'LOCAL DEMO READY'}
              </Text>
            </View>
            <Text style={{ color: C.text, fontSize: 27, fontWeight: '700', letterSpacing: -0.8, marginTop: S[4] + 2, fontFamily: FONT.display }}>
              Sign in to Relay
            </Text>
            <Text style={{ color: C.muted, fontSize: 13, lineHeight: 19, marginTop: S[1] + 2 }}>
              Use the operator account to explore the full reliability workflow.
            </Text>
            <Field label="API BASE URL" value={url} onChangeText={setUrl} onBlur={() => applyBase(url)} placeholder="http://localhost:8080" />
            <Field label="USERNAME" value={u} onChangeText={setU} placeholder="demo" />
            <Field label="PASSWORD" value={p} onChangeText={setP} placeholder="demo" secure />
            {error ? (
              <View style={{ backgroundColor: C.redSoft, borderRadius: R.md - 6, padding: S[3] - 2, marginTop: S[3] }}>
                <Text style={{ color: C.red, fontSize: 12 }}>{error}</Text>
              </View>
            ) : null}
            <View style={{ marginTop: S[4] + 2 }}>
              <Button
                title={loading ? 'SIGNING IN…' : 'ENTER RELAY'}
                disabled={loading}
                onPress={() => {
                  applyBase(url);
                  login(u, p);
                }}
              />
            </View>
            {oidcOn ? (
              <View style={{ marginTop: S[4] + 2, paddingTop: S[4] + 2, borderTopWidth: 1, borderColor: C.line }}>
                {oidcBrowser ? (
                  <View style={{ marginBottom: S[3] }}>
                    <Text style={{ color: C.muted, fontSize: 11, lineHeight: 16, marginBottom: S[3] }}>
                      Sign in with your IdP (browser redirect + PKCE). Set RELAY_OIDC_REDIRECT_URI to match this console origin.
                    </Text>
                    <Button
                      title={loading ? 'REDIRECTING…' : 'SIGN IN WITH IDP'}
                      kind="secondary"
                      disabled={loading}
                      onPress={() => {
                        applyBase(url);
                        startOidcBrowser();
                      }}
                    />
                  </View>
                ) : null}
                <Text style={{ color: C.muted, fontSize: 11, lineHeight: 16 }}>
                  {oidcBrowser
                    ? 'Or paste an ID token (native / headless).'
                    : 'OIDC is configured. Paste an ID token from your IdP to exchange for a Relay session.'}
                </Text>
                <Field label="ID TOKEN" value={idToken} onChangeText={setIdToken} placeholder="eyJ…" multiline />
                <View style={{ marginTop: S[3] }}>
                  <Button
                    title="EXCHANGE OIDC TOKEN"
                    kind="secondary"
                    disabled={loading || !idToken.trim()}
                    onPress={() => {
                      applyBase(url);
                      loginOidc(idToken.trim());
                    }}
                  />
                </View>
              </View>
            ) : null}
            <PressableHint
              onPress={() => {
                setU('demo');
                setP('demo');
              }}
            />
          </View>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}

function PressableHint({ onPress }) {
  const { C } = useApp();
  const [hover, setHover] = useState(false);
  return (
    <Pressable onPress={onPress} onHoverIn={() => setHover(true)} onHoverOut={() => setHover(false)}>
      <Text style={{ color: hover ? C.text : C.muted, textAlign: 'center', fontSize: 11, marginTop: S[4] - 1, ...MOTION.fast }}>
        Demo credentials: <Text style={{ color: C.text, fontWeight: '800' }}>demo / demo</Text>
      </Text>
    </Pressable>
  );
}
