// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, Text, View, useWindowDimensions } from 'react-native';
import { FONT, MOTION, R, S, SHADOW, glassNav, glassSection, gradientText } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Dot, Field } from '../components/UI';

export function LoginScreen() {
  const { width } = useWindowDimensions();
  const { C, mode, login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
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
      style={{ flex: 1, backgroundColor: mode === 'dark' ? C.bg : C.panel2 }}
    >
      <View style={{ flex: 1, alignItems: 'center', justifyContent: 'center', padding: S[6] }}>
        <View
          style={{
            width: '100%',
            maxWidth: 440,
            borderWidth: 1,
            borderColor: C.glassBorder,
            borderRadius: R.lg,
            padding: S[6] - 2,
            ...(mode === 'dark' ? glassSection(C, true) : { ...glassNav(C), backgroundColor: C.glassBg }),
            ...(mode === 'dark' ? SHADOW.cardDark : SHADOW.card),
          }}
        >
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 7, marginBottom: S[5] }}>
            <View
              style={{
                width: 28,
                height: 28,
                borderRadius: R.sm,
                backgroundColor: C.accent,
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <Text style={{ color: '#FFFFFF', fontWeight: '800', fontSize: 11, fontFamily: FONT.display }}>R</Text>
            </View>
            <Text style={{ color: C.text, fontWeight: '700', fontSize: 15, letterSpacing: -0.45, fontFamily: FONT.display }}>
              relay
            </Text>
          </View>

          <View style={{ flexDirection: 'row', alignItems: 'center', gap: S[2] }}>
            <Dot />
            <Text style={{ color: C.green, fontWeight: '700', fontSize: 11, letterSpacing: 0.5 }}>
              {oidcOn ? 'OIDC + DEMO READY' : 'LOCAL DEMO READY'}
            </Text>
          </View>
          <Text
            style={{
              fontSize: 28,
              fontWeight: '700',
              letterSpacing: -0.8,
              marginTop: S[4],
              fontFamily: FONT.display,
              ...(mode === 'dark' ? gradientText(C.deepBlue, C.mistBlue, C.text) : { color: C.text }),
            }}
          >
            Sign in to Relay
          </Text>
          <Text style={{ color: C.muted, fontSize: 14, lineHeight: 20, marginTop: S[2] }}>
            Use the operator account to explore the full reliability workflow.
          </Text>
          <Field label="API BASE URL" value={url} onChangeText={setUrl} onBlur={() => applyBase(url)} placeholder="http://localhost:8080" />
          <Field label="USERNAME" value={u} onChangeText={setU} placeholder="demo" />
          <Field label="PASSWORD" value={p} onChangeText={setP} placeholder="demo" secure />
          {error ? (
            <View style={{ backgroundColor: C.redSoft, borderRadius: R.sm, padding: S[3] - 2, marginTop: S[3] }}>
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
                    tone="lavender"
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
                  tone="mistBlue"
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
        {wide ? (
          <Text style={{ color: C.muted2, fontSize: 12, marginTop: S[6], maxWidth: 440, textAlign: 'center', lineHeight: 18 }}>
            Durable events, acknowledged notifications, idempotent actions and verifiable outcomes.
          </Text>
        ) : null}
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
        Demo credentials: <Text style={{ color: C.text, fontWeight: '700' }}>demo / demo</Text>
      </Text>
    </Pressable>
  );
}
