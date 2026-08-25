import React, { useState } from 'react';
import {
  KeyboardAvoidingView,
  Platform,
  Pressable,
  Text,
  TextInput,
  View,
  useWindowDimensions,
} from 'react-native';
import { C, R } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Dot } from '../components/UI';

export function LoginScreen() {
  const { width } = useWindowDimensions();
  const { login, loginOidc, startOidcBrowser, loading, error, apiURL, applyBase, oidc } = useApp();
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
            padding: wide ? 56 : 28,
            justifyContent: 'space-between',
            minHeight: wide ? undefined : 260,
            backgroundColor: '#08110D',
            borderRightWidth: wide ? 1 : 0,
            borderBottomWidth: wide ? 0 : 1,
            borderColor: C.line,
          }}
        >
          <View style={{ flexDirection: 'row', alignItems: 'center', gap: 10 }}>
            <View
              style={{
                width: 34,
                height: 34,
                borderRadius: 10,
                backgroundColor: C.green,
                alignItems: 'center',
                justifyContent: 'center',
              }}
            >
              <Text style={{ fontWeight: '900', fontSize: 16, color: C.black }}>R</Text>
            </View>
            <View>
              <Text style={{ color: C.text, fontWeight: '900', fontSize: 16, letterSpacing: 0.3 }}>ZYVOR RELAY</Text>
              <Text style={{ color: C.muted, fontSize: 10, letterSpacing: 1 }}>RELIABILITY CONTROL PLANE</Text>
            </View>
          </View>
          <View style={{ maxWidth: 650, marginVertical: 28 }}>
            <Text style={{ color: C.green, fontSize: 11, fontWeight: '900', letterSpacing: 1.8 }}>
              NEVER LOSE THE CONTROL LOOP
            </Text>
            <Text
              style={{
                color: C.text,
                fontSize: wide ? 52 : 34,
                fontWeight: '900',
                letterSpacing: -2,
                lineHeight: wide ? 56 : 39,
                marginTop: 13,
              }}
            >
              Know the event survived. Know the action happened.
            </Text>
            <Text style={{ color: C.muted, fontSize: 15, lineHeight: 23, maxWidth: 560, marginTop: 18 }}>
              Durable events, acknowledged notifications, idempotent actions and verifiable outcomes across
              Kubernetes and Google Cloud.
            </Text>
          </View>
          <View style={{ flexDirection: 'row', gap: 22, flexWrap: 'wrap' }}>
            {[
              ['0', 'accepted event loss'],
              ['1×', 'action side effect'],
              ['100%', 'audit trace'],
            ].map(([v, l]) => (
              <View key={l}>
                <Text style={{ color: C.text, fontSize: 20, fontWeight: '900' }}>{v}</Text>
                <Text
                  style={{
                    color: C.muted,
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
        <View style={{ flex: 1, padding: 28, alignItems: 'center', justifyContent: 'center' }}>
          <View
            style={{
              width: '100%',
              maxWidth: 440,
              backgroundColor: C.panel,
              borderWidth: 1,
              borderColor: C.line,
              borderRadius: R.xl,
              padding: 26,
            }}
          >
            <View style={{ flexDirection: 'row', alignItems: 'center', gap: 8 }}>
              <Dot />
              <Text style={{ color: C.green, fontWeight: '800', fontSize: 11, letterSpacing: 1 }}>
                {oidcOn ? 'OIDC + DEMO READY' : 'LOCAL DEMO READY'}
              </Text>
            </View>
            <Text style={{ color: C.text, fontSize: 27, fontWeight: '900', letterSpacing: -0.8, marginTop: 18 }}>
              Sign in to Relay
            </Text>
            <Text style={{ color: C.muted, fontSize: 13, lineHeight: 19, marginTop: 6 }}>
              Use the operator account to explore the full reliability workflow.
            </Text>
            <Text style={label}>API BASE URL</Text>
            <TextInput
              value={url}
              onChangeText={setUrl}
              onBlur={() => applyBase(url)}
              autoCapitalize="none"
              placeholder="http://localhost:8080"
              placeholderTextColor={C.muted2}
              style={input}
            />
            <Text style={label}>USERNAME</Text>
            <TextInput
              value={u}
              onChangeText={setU}
              autoCapitalize="none"
              placeholder="demo"
              placeholderTextColor={C.muted2}
              style={input}
            />
            <Text style={label}>PASSWORD</Text>
            <TextInput
              value={p}
              onChangeText={setP}
              secureTextEntry
              placeholder="demo"
              placeholderTextColor={C.muted2}
              style={input}
            />
            {error ? (
              <View style={{ backgroundColor: C.redSoft, borderRadius: 10, padding: 10, marginTop: 12 }}>
                <Text style={{ color: C.red, fontSize: 12 }}>{error}</Text>
              </View>
            ) : null}
            <View style={{ marginTop: 18 }}>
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
              <View style={{ marginTop: 18, paddingTop: 18, borderTopWidth: 1, borderColor: C.line }}>
                {oidcBrowser ? (
                  <View style={{ marginBottom: 12 }}>
                    <Text style={{ color: C.muted, fontSize: 11, lineHeight: 16, marginBottom: 12 }}>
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
                <Text style={label}>ID TOKEN</Text>
                <TextInput
                  value={idToken}
                  onChangeText={setIdToken}
                  autoCapitalize="none"
                  multiline
                  placeholder="eyJ…"
                  placeholderTextColor={C.muted2}
                  style={[input, { height: 72, paddingTop: 12 }]}
                />
                <View style={{ marginTop: 12 }}>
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
            <Pressable
              onPress={() => {
                setU('demo');
                setP('demo');
              }}
            >
              <Text style={{ color: C.muted, textAlign: 'center', fontSize: 11, marginTop: 15 }}>
                Demo credentials: <Text style={{ color: C.text, fontWeight: '800' }}>demo / demo</Text>
              </Text>
            </Pressable>
          </View>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}

const label = {
  color: C.muted,
  fontSize: 10,
  fontWeight: '900',
  letterSpacing: 1.1,
  marginTop: 20,
  marginBottom: 7,
};
const input = {
  height: 48,
  borderRadius: 12,
  borderWidth: 1,
  borderColor: C.line,
  backgroundColor: C.panel2,
  color: C.text,
  paddingHorizontal: 14,
  fontSize: 14,
};
