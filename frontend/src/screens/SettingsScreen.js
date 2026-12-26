// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Empty, Field, Toggle } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { Choice } from '../components/Choice';
import { copyText, downloadText } from '../utils/download';
import { parseEnv } from '../utils/envfile.mjs';
import { deliveryLabel, deliveryTone, groupTopics, buildWebhookBody, summarizeDeliveries } from '../utils/webhooks.mjs';
import { KEY_EXPIRIES, KEY_ROLES, activeKeyCount, buildCreateBody, keyStatus, relativeWhen } from '../utils/apikeys.mjs';

function targetsToText(m) {
  if (!m || typeof m !== 'object') return '';
  return Object.entries(m)
    .map(([k, v]) => `${k}=${v}`)
    .join(',\n');
}
function textToTargets(s) {
  const out = {};
  String(s || '')
    .split(/[,\n]/)
    .map((p) => p.trim())
    .filter(Boolean)
    .forEach((p) => {
      const i = p.indexOf('=');
      if (i > 0) out[p.slice(0, i).trim()] = p.slice(i + 1).trim();
    });
  return out;
}

const SECRET_KEYS = ['smtp_password', 'forge_api_key', 'jwt_secret', 'database_url', 'demo_password', 'oidc_client_secret'];

function dirtyCount(form, editable) {
  const e = editable || {};
  let n = 0;
  for (const k of Object.keys(form)) {
    if (SECRET_KEYS.includes(k)) {
      if (form[k]) n += 1;
      continue;
    }
    const a = form[k];
    const b = e[k];
    if (String(a ?? '') !== String(b ?? '')) n += 1;
  }
  return n;
}

// Read-only view of what the revati is actually running with (secrets are never
// requested). Loaded on first open so Settings stays fast for everyone else.
function EnvPanel() {
  const { C, api, setError, showToast } = useApp();
  const [open, setOpen] = useState(false);
  const [text, setText] = useState(null);
  const [busy, setBusy] = useState(false);
  const rows = parseEnv(text);

  const toggle = async () => {
    const next = !open;
    setOpen(next);
    if (!next || text !== null) return;
    setBusy(true);
    try {
      setText(await api.settingsEnv());
    } catch (e) {
      setOpen(false);
      setError?.(String(e.message || e));
    } finally {
      setBusy(false);
    }
  };
  const copy = async () => {
    const ok = await copyText(text || '');
    showToast?.(ok ? 'Environment copied' : 'Copy is not available in this browser', ok ? 'green' : 'amber');
  };
  const download = () => {
    const ok = downloadText('revati.env', text || '');
    showToast?.(ok ? 'Downloaded revati.env' : 'Download is only available in the browser', ok ? 'green' : 'amber');
  };

  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
      <PanelLabel>Effective environment</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[3] }}>
        Read-only export of the running configuration. Secrets are never included.
      </Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[2] + 2 }}>
        <Button title={busy ? 'Loading…' : open ? 'Hide environment' : 'Show environment'} kind="secondary" compact disabled={busy} onPress={toggle} />
        {open && rows.length ? (
          <>
            <Button title="Copy" icon="copy" kind="secondary" compact onPress={copy} />
            <Button title="Download .env" icon="download" kind="secondary" compact onPress={download} />
          </>
        ) : null}
      </View>
      {open && text !== null ? (
        rows.length ? (
          <View accessibilityLabel="Effective environment variables" style={{ marginTop: S[3] }}>
            {rows.map((r) => (
              <Text key={r.key} selectable style={{ color: C.text, fontSize: 12, lineHeight: 20, fontFamily: FONT.mono }}>
                <Text style={{ color: C.muted }}>{r.key}=</Text>
                {r.value}
              </Text>
            ))}
          </View>
        ) : (
          <Text style={{ color: C.muted, fontSize: 12, marginTop: S[3] }}>Nothing is set.</Text>
        )
      ) : null}
    </Card>
  );
}

// Service-account keys for machine clients. The secret is shown once; the
// server stores only a hash. Keys cannot manage keys (the API enforces it).
function ApiKeysPanel() {
  const { C, api, setError, showToast, confirm } = useApp();
  const [keys, setKeys] = useState(null);
  const [name, setName] = useState('');
  const [role, setRole] = useState('operator');
  const [days, setDays] = useState(90);
  const [formError, setFormError] = useState('');
  const [busy, setBusy] = useState(false);
  const [created, setCreated] = useState(null);

  const load = useCallback(async () => {
    try {
      const d = await api.apiKeys();
      setKeys(d.items || []);
    } catch (e) {
      setKeys((k) => k || []);
      setError?.(String(e.message || e));
    }
  }, [api, setError]);
  useEffect(() => {
    load();
  }, [load]);

  const create = async () => {
    const built = buildCreateBody({ name, role, days });
    if (built.error) {
      setFormError(built.error);
      return;
    }
    setFormError('');
    setBusy(true);
    try {
      const res = await api.createApiKey(built.body);
      setCreated(res);
      setName('');
      await load();
      showToast?.('API key created', 'green');
    } catch (e) {
      setFormError(String(e.message || e));
    } finally {
      setBusy(false);
    }
  };
  const revoke = async (k) => {
    if (!(await confirm('Revoke API key?', `"${k.name}" stops working immediately. Anything still using it will get 401 errors.`))) return;
    try {
      await api.revokeApiKey(k.id);
      await load();
      showToast?.('API key revoked', 'green');
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const copy = async () => {
    const ok = await copyText(created?.key || '');
    showToast?.(ok ? 'API key copied' : 'Copy is not available in this browser', ok ? 'green' : 'amber');
  };

  const now = Date.now();
  const roleHelp = KEY_ROLES.find((r) => r.id === role)?.help;
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
      <PanelLabel>API keys</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[3] }}>
        Long-lived credentials for sensor gateways and scripts. Send as <Text style={{ fontFamily: FONT.mono }}>Authorization: Bearer zrk_…</Text>. A key can only do what its role allows and cannot manage other keys.
      </Text>

      {created ? (
        <View accessibilityLabel="New API key" style={{ marginBottom: S[4], padding: S[3], borderRadius: 12, borderWidth: 1, borderColor: C.accent }}>
          <PanelLabel>Shown once</PanelLabel>
          <Text style={{ color: C.muted, fontSize: 12, marginBottom: S[2] }}>Copy "{created.api_key?.name}" now. It cannot be shown again.</Text>
          <Text selectable style={{ color: C.text, fontSize: 13, fontFamily: FONT.mono }}>{created.key}</Text>
          <View style={{ flexDirection: 'row', gap: 8, marginTop: S[3] }}>
            <Button title="Copy key" icon="copy" compact onPress={copy} />
            <Button title="Dismiss" kind="secondary" compact onPress={() => setCreated(null)} />
          </View>
        </View>
      ) : null}

      <Field label="KEY NAME" value={name} onChangeText={setName} placeholder="e.g. field-gateway-1" />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>ROLE</Text>
      <View accessibilityRole="radiogroup" accessibilityLabel="Role" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {KEY_ROLES.map((r) => (
          <Choice key={r.id} label={r.label} help={r.help} checked={role === r.id} onPress={() => setRole(r.id)} />
        ))}
      </View>
      <Text style={{ color: C.muted, fontSize: 12, marginTop: S[2] }}>{roleHelp}</Text>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>EXPIRES</Text>
      <View accessibilityRole="radiogroup" accessibilityLabel="Expiry" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {KEY_EXPIRIES.map((x) => (
          <Choice key={x.days} label={x.label} checked={days === x.days} onPress={() => setDays(x.days)} />
        ))}
      </View>
      {formError ? (
        <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: S[3] }}>{formError}</Text>
      ) : null}
      <View style={{ flexDirection: 'row', marginTop: S[3] }}>
        <Button title={busy ? 'Creating…' : 'Create API key'} icon="key" compact disabled={busy} onPress={create} />
      </View>

      <View style={{ marginTop: S[4] }} accessibilityLabel="API keys">
        {keys === null ? (
          <Text style={{ color: C.muted, fontSize: 12 }}>Loading…</Text>
        ) : keys.length === 0 ? (
          <Text style={{ color: C.muted, fontSize: 12 }}>No API keys yet.</Text>
        ) : (
          <>
            <Text style={{ color: C.muted, fontSize: 12, marginBottom: S[2] }}>{activeKeyCount(keys, now)} active of {keys.length}</Text>
            {keys.map((k) => {
              const status = keyStatus(k, now);
              return (
                <View
                  key={k.id}
                  accessibilityLabel={`API key ${k.name}, ${status}`}
                  style={{ flexDirection: 'row', alignItems: 'center', gap: 12, paddingVertical: S[2] + 2, borderTopWidth: 1, borderTopColor: C.line, opacity: status === 'active' ? 1 : 0.6 }}
                >
                  <View style={{ flex: 1, minWidth: 0 }}>
                    <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{k.name}</Text>
                    <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, marginTop: 2 }}>
                      {k.role} · {k.id} · {status} · used {relativeWhen(k.last_used_at, now)} · expires {relativeWhen(k.expires_at, now, { never: 'never' })}
                    </Text>
                  </View>
                  {status === 'active' ? <Button title="Revoke" kind="danger" compact onPress={() => revoke(k)} /> : null}
                </View>
              );
            })}
          </>
        )}
      </View>
    </Card>
  );
}

// Outbound webhooks: Revati posts a signed message to your URL when something happens to an event.
// The signing secret is shown once, on creation and on rotation.
function WebhooksPanel() {
  const { C, api, setError, showToast, confirm } = useApp();
  const [hooks, setHooks] = useState(null);
  const [topics, setTopics] = useState([]);
  const [name, setName] = useState('');
  const [url, setUrl] = useState('');
  const [picked, setPicked] = useState(['verification.verified', 'verification.failed', 'event.failed']);
  const [formError, setFormError] = useState('');
  const [busy, setBusy] = useState(false);
  const [secret, setSecret] = useState(null);
  const [open, setOpen] = useState(null);
  const [deliveries, setDeliveries] = useState([]);

  const load = useCallback(async () => {
    try {
      const d = await api.webhooks();
      setHooks(d.webhooks || []);
      setTopics(d.topics || []);
    } catch (e) {
      setHooks((h) => h || []);
      setError?.(String(e.message || e));
    }
  }, [api, setError]);
  useEffect(() => {
    load();
  }, [load]);

  const toggleTopic = (t) => setPicked((p) => (p.includes(t) ? p.filter((x) => x !== t) : [...p, t]));
  const create = async () => {
    const built = buildWebhookBody({ name, url, events: picked });
    if (built.error) {
      setFormError(built.error);
      return;
    }
    setFormError('');
    setBusy(true);
    try {
      const res = await api.createWebhook(built.body);
      setSecret({ name: res.name, value: res.secret });
      setName('');
      setUrl('');
      await load();
      showToast?.('Webhook created', 'green');
    } catch (e) {
      setFormError(String(e.message || e));
    } finally {
      setBusy(false);
    }
  };
  const act = async (fn, done) => {
    try {
      await fn();
      if (done) showToast?.(done, 'green');
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const showDeliveries = async (h) => {
    if (open === h.id) {
      setOpen(null);
      return;
    }
    setOpen(h.id);
    try {
      setDeliveries((await api.webhookDeliveries(h.id)).deliveries || []);
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const rotate = async (h) => {
    if (!(await confirm('Rotate signing secret?', `"${h.name}" will reject messages signed with the old secret immediately. Update the receiver right after.`))) return;
    try {
      const res = await api.rotateWebhookSecret(h.id);
      setSecret({ name: h.name, value: res.secret });
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const remove = async (h) => {
    if (!(await confirm('Delete webhook?', `"${h.name}" and its delivery log are removed. Messages still queued for it are dropped.`))) return;
    act(() => api.deleteWebhook(h.id), 'Webhook deleted');
  };
  const copy = async () => {
    const ok = await copyText(secret?.value || '');
    showToast?.(ok ? 'Secret copied' : 'Copy is not available in this browser', ok ? 'green' : 'amber');
  };

  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
      <PanelLabel>Webhooks</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[3] }}>
        Revati sends a signed JSON message to your URL when something happens to an event. Delivery is at least once with retries; verify the signature with the <Text style={{ fontFamily: FONT.mono }}>webhook-signature</Text> header.
      </Text>

      {secret ? (
        <View accessibilityLabel="New webhook secret" style={{ marginBottom: S[4], padding: S[3], borderRadius: 12, borderWidth: 1, borderColor: C.accent }}>
          <PanelLabel>Signing secret, shown once</PanelLabel>
          <Text style={{ color: C.muted, fontSize: 12, marginBottom: S[2] }}>Copy the secret for "{secret.name}" now. It cannot be shown again.</Text>
          <Text selectable style={{ color: C.text, fontSize: 13, fontFamily: FONT.mono }}>{secret.value}</Text>
          <View style={{ flexDirection: 'row', gap: 8, marginTop: S[3] }}>
            <Button title="Copy secret" icon="copy" compact onPress={copy} />
            <Button title="Dismiss" kind="secondary" compact onPress={() => setSecret(null)} />
          </View>
        </View>
      ) : null}

      <Field label="NAME" value={name} onChangeText={setName} placeholder="e.g. ops-bridge" />
      <View style={{ height: S[2] }} />
      <Field label="URL" value={url} onChangeText={setUrl} placeholder="https://ops.example.com/revati" autoCapitalize="none" />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>TELL ME ABOUT</Text>
      {groupTopics(topics.filter((t) => t !== 'webhook.test')).map((g) => (
        <View key={g.group} style={{ marginBottom: S[2] }}>
          <View accessibilityLabel={`${g.group} topics`} style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
            {g.topics.map((t) => (
              <Choice key={t} multi label={t} checked={picked.includes(t)} onPress={() => toggleTopic(t)} />
            ))}
          </View>
        </View>
      ))}
      {formError ? <Text accessibilityRole="alert" style={{ color: C.red, fontSize: 12, marginTop: S[2] }}>{formError}</Text> : null}
      <View style={{ flexDirection: 'row', marginTop: S[3] }}>
        <Button title={busy ? 'Creating…' : 'Create webhook'} icon="link" compact disabled={busy} onPress={create} />
      </View>

      <View style={{ marginTop: S[4] }} accessibilityLabel="Webhooks">
        {hooks === null ? (
          <Text style={{ color: C.muted, fontSize: 12 }}>Loading…</Text>
        ) : hooks.length === 0 ? (
          <Text style={{ color: C.muted, fontSize: 12 }}>No webhooks yet.</Text>
        ) : (
          hooks.map((h) => (
            <View key={h.id} accessibilityLabel={`Webhook ${h.name}, ${h.enabled ? 'on' : 'off'}`} style={{ paddingVertical: S[2] + 2, borderTopWidth: 1, borderTopColor: C.line }}>
              <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{h.name}{h.enabled ? '' : '  (off)'}</Text>
              <Text selectable style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, marginTop: 2 }}>{h.url}</Text>
              <Text style={{ color: C.muted, fontSize: 11, marginTop: 2 }}>{(h.events || []).join(', ')}</Text>
              <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: S[2] }}>
                <Button title="Send test" compact kind="secondary" onPress={() => act(() => api.testWebhook(h.id), 'Test message queued')} />
                <Button title={open === h.id ? 'Hide deliveries' : 'Deliveries'} compact kind="secondary" onPress={() => showDeliveries(h)} />
                <Button
                  title={h.enabled ? 'Turn off' : 'Turn on'}
                  compact
                  kind="secondary"
                  onPress={() => act(() => api.updateWebhook(h.id, { name: h.name, url: h.url, events: h.events, enabled: !h.enabled }))}
                />
                <Button title="Rotate secret" compact kind="secondary" onPress={() => rotate(h)} />
                <Button title="Delete" compact kind="danger" onPress={() => remove(h)} />
              </View>
              {open === h.id ? (
                <View accessibilityLabel="Deliveries" style={{ marginTop: S[2] }}>
                  {deliveries.length === 0 ? (
                    <Text style={{ color: C.muted, fontSize: 12 }}>Nothing sent yet.</Text>
                  ) : (
                    <>
                      <Text style={{ color: C.muted, fontSize: 12, marginBottom: S[1] }}>
                        {(() => {
                          const s = summarizeDeliveries(deliveries);
                          return `${s.delivered} delivered · ${s.waiting} waiting · ${s.failed} failed`;
                        })()}
                      </Text>
                      {deliveries.map((d) => (
                        <Text key={d.id} style={{ color: C[deliveryTone(d.status)] || C.muted, fontSize: 11, fontFamily: FONT.mono, lineHeight: 18 }}>
                          {d.topic} · {deliveryLabel(d)}{d.http_status ? ` · HTTP ${d.http_status}` : ''}{d.last_error ? ` · ${d.last_error}` : ''}
                        </Text>
                      ))}
                    </>
                  )}
                </View>
              ) : null}
            </View>
          ))
        )}
      </View>
    </Card>
  );
}

export function SettingsScreen() {
  const { width } = useWindowDimensions();
  const { C, isAdmin, api, setError, showToast, refresh } = useApp();
  const [data, setData] = useState(null);
  const [form, setForm] = useState({});
  const [targetsText, setTargetsText] = useState('');
  const [saving, setSaving] = useState(false);

  const load = async () => {
    try {
      const res = await api.settings();
      setData(res);
      const e = res.editable || {};
      const cleared = { ...e };
      SECRET_KEYS.forEach((k) => {
        cleared[k] = '';
      });
      setForm(cleared);
      setTargetsText(targetsToText(e.action_targets));
    } catch (err) {
      setError(err.message || String(err));
    }
  };

  useEffect(() => {
    load();
  }, []);

  // Warn before the tab closes or reloads while edits are unsaved (web only).
  const hasUnsaved = isAdmin && dirtyCount(form, data?.editable) > 0;
  useEffect(() => {
    if (!hasUnsaved || typeof window === 'undefined') return undefined;
    const onBeforeUnload = (e) => {
      e.preventDefault();
      e.returnValue = '';
    };
    window.addEventListener('beforeunload', onBeforeUnload);
    return () => window.removeEventListener('beforeunload', onBeforeUnload);
  }, [hasUnsaved]);

  if (!isAdmin) {
    return (
      <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: S[5] + 2 }}>
        <Empty icon="lock" title="Admin only" body="All configuration requires an admin role." />
      </ScrollView>
    );
  }

  const set = (k, v) => setForm((f) => ({ ...f, [k]: v }));
  const secrets = data?.secrets_set || {};
  const boot = data?.bootstrap || {};
  const unsaved = dirtyCount(form, data?.editable);

  const save = async () => {
    setSaving(true);
    try {
      const body = {
        ...form,
        demo: !!form.demo,
        notify_workers: parseInt(form.notify_workers, 10) || 0,
        escalate_workers: parseInt(form.escalate_workers, 10) || 0,
        action_workers: parseInt(form.action_workers, 10) || 0,
        outbox_workers: parseInt(form.outbox_workers, 10) || 0,
        job_batch_size: parseInt(form.job_batch_size, 10) || 0,
        action_targets: textToTargets(targetsText),
      };
      const res = await api.putSettings(body);
      setData(res);
      const e = res.editable || {};
      const cleared = { ...e };
      SECRET_KEYS.forEach((k) => {
        cleared[k] = '';
      });
      setForm(cleared);
      setTargetsText(targetsToText(e.action_targets));
      const needRestart = (res.restart_required || []).length;
      showToast(needRestart ? 'Saved — restart Revati for storage/TLS/workers/demo mode' : 'Settings saved and applied', needRestart ? 'amber' : 'green');
      refresh?.();
    } catch (err) {
      setError(err.message || String(err));
    } finally {
      setSaving(false);
    }
  };

  const pad = width > 1000 ? S[6] : S[4] + 2;
  // The save bar sits below the scroll area, not over it, so it never covers a field.
  return (
    <View style={{ flex: 1, minHeight: 0 }}>
    <ScrollView style={{ flex: 1 }} contentContainerStyle={{ ...CALM_COLUMN, padding: pad }}>
      <PageHeader
        eyebrow="Configuration"
        title="Settings"
        sub="Tenant configuration — most changes apply live; storage, TLS, and listen addr need a restart after save."
      />

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Status</PanelLabel>
        <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, fontFamily: FONT.mono }}>
          source={data?.source || '—'} · process_demo={String(boot.process_demo)} · process_storage={String(boot.process_storage)} ·
          oidc_live={String(boot.oidc_live)}
        </Text>
        <Text style={{ color: C.muted, fontSize: 12, marginTop: S[2], lineHeight: 18 }}>{boot.note}</Text>
        {(data?.restart_required || []).length ? (
          <Text style={{ color: C.amber, fontSize: 11, marginTop: S[2], fontFamily: FONT.mono }}>
            restart_required: {(data.restart_required || []).join(', ')}
          </Text>
        ) : null}
      </Card>

      <EnvPanel />

      <ApiKeysPanel />

      <WebhooksPanel />

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Identity & access</PanelLabel>
        <Toggle label="Demo mode (mock notify providers — restart to rebuild providers)" value={!!form.demo} onValueChange={(v) => set('demo', v)} />
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Demo user" value={form.demo_user || ''} onChangeText={(v) => set('demo_user', v)} />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field
              label="Demo password"
              value={form.demo_password || ''}
              onChangeText={(v) => set('demo_password', v)}
              placeholder={secrets.demo_password ? '(unchanged)' : ''}
              secure
              mono
            />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field
              label="JWT secret (≥24 chars in production)"
              value={form.jwt_secret || ''}
              onChangeText={(v) => set('jwt_secret', v)}
              placeholder={secrets.jwt_secret ? '(unchanged)' : ''}
              secure
              mono
            />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Public base URL (https://…)" value={form.public_base_url || ''} onChangeText={(v) => set('public_base_url', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC issuer" value={form.oidc_issuer || ''} onChangeText={(v) => set('oidc_issuer', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC client ID" value={form.oidc_client_id || ''} onChangeText={(v) => set('oidc_client_id', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field
              label="OIDC client secret"
              value={form.oidc_client_secret || ''}
              onChangeText={(v) => set('oidc_client_secret', v)}
              placeholder={secrets.oidc_client_secret ? '(unchanged)' : ''}
              secure
              mono
            />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC redirect URI" value={form.oidc_redirect_uri || ''} onChangeText={(v) => set('oidc_redirect_uri', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC scopes" value={form.oidc_scopes || ''} onChangeText={(v) => set('oidc_scopes', v)} placeholder="openid profile email" mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC role claim" value={form.oidc_role_claim || ''} onChangeText={(v) => set('oidc_role_claim', v)} placeholder="groups" mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC admin groups (CSV)" value={form.oidc_admin_groups || ''} onChangeText={(v) => set('oidc_admin_groups', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="OIDC operator groups (CSV)" value={form.oidc_operator_groups || ''} onChangeText={(v) => set('oidc_operator_groups', v)} mono />
          </View>
        </View>
      </Card>

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Process / storage (restart after change)</PanelLabel>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Listen addr" value={form.addr || ''} onChangeText={(v) => set('addr', v)} placeholder=":8443" mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Storage (memory|postgres)" value={form.storage || ''} onChangeText={(v) => set('storage', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field
              label="Database URL"
              value={form.database_url || ''}
              onChangeText={(v) => set('database_url', v)}
              placeholder={secrets.database_url ? '(unchanged)' : 'postgres://…'}
              secure
              mono
            />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="TLS cert path" value={form.tls_cert || ''} onChangeText={(v) => set('tls_cert', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="TLS key path" value={form.tls_key || ''} onChangeText={(v) => set('tls_key', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="GCP project ID" value={form.gcp_project_id || ''} onChangeText={(v) => set('gcp_project_id', v)} mono />
          </View>
        </View>
        <Field label="Pub/Sub topic" value={form.pubsub_topic || ''} onChangeText={(v) => set('pubsub_topic', v)} mono />
      </Card>

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Worker pools (restart after change)</PanelLabel>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Notify workers" value={String(form.notify_workers ?? '')} onChangeText={(v) => set('notify_workers', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Escalate workers" value={String(form.escalate_workers ?? '')} onChangeText={(v) => set('escalate_workers', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Action workers" value={String(form.action_workers ?? '')} onChangeText={(v) => set('action_workers', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Outbox workers" value={String(form.outbox_workers ?? '')} onChangeText={(v) => set('outbox_workers', v)} mono />
          </View>
        </View>
        <View style={{ flexDirection: width > 640 ? 'row' : 'column', gap: S[4], flexWrap: 'wrap' }}>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Job batch size" value={String(form.job_batch_size ?? '')} onChangeText={(v) => set('job_batch_size', v)} mono />
          </View>
          <View style={{ flex: 1, minWidth: 200 }}>
            <Field label="Worker interval" value={form.worker_interval || ''} onChangeText={(v) => set('worker_interval', v)} placeholder="750ms" mono />
          </View>
        </View>
      </Card>

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Act · Verify (live)</PanelLabel>
        <Field
          label="Action targets (name=url)"
          value={targetsText}
          onChangeText={setTargetsText}
          multiline
          placeholder="farm-controller=http://action-gateway:8090/v1/actions"
          mono
        />
        <Field
          label="Default verify probe URL"
          value={form.verify_probe_url || ''}
          onChangeText={(v) => set('verify_probe_url', v)}
          mono
        />
        <Field
          label="Revati-edge base URL (for Categories → Apply seed/config)"
          value={form.relay_edge_base_url || ''}
          onChangeText={(v) => set('relay_edge_base_url', v)}
          placeholder="http://relay-edge-host:18086"
          mono
        />
      </Card>

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Notify (live when not using mock providers)</PanelLabel>
        <Field label="SMTP addr" value={form.smtp_addr || ''} onChangeText={(v) => set('smtp_addr', v)} mono />
        <Field label="SMTP from" value={form.smtp_from || ''} onChangeText={(v) => set('smtp_from', v)} />
        <Field label="SMTP user" value={form.smtp_user || ''} onChangeText={(v) => set('smtp_user', v)} />
        <Field
          label="SMTP password"
          value={form.smtp_password || ''}
          onChangeText={(v) => set('smtp_password', v)}
          placeholder={secrets.smtp_password ? '(unchanged)' : ''}
          secure
          mono
        />
        <Field label="SMS webhook URL" value={form.sms_webhook_url || ''} onChangeText={(v) => set('sms_webhook_url', v)} mono />
        <Field label="WhatsApp webhook URL" value={form.whatsapp_webhook_url || ''} onChangeText={(v) => set('whatsapp_webhook_url', v)} mono />
        <Field label="Slack webhook URL" value={form.slack_webhook_url || ''} onChangeText={(v) => set('slack_webhook_url', v)} mono />
        <Field label="Teams webhook URL" value={form.teams_webhook_url || ''} onChangeText={(v) => set('teams_webhook_url', v)} mono />
        <Field label="Ntfy base URL" value={form.ntfy_url || ''} onChangeText={(v) => set('ntfy_url', v)} mono />
        <Field label="Firebase project ID" value={form.firebase_project_id || ''} onChangeText={(v) => set('firebase_project_id', v)} mono />
      </Card>

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }}>
        <PanelLabel>Forge (live)</PanelLabel>
        <Field label="Forge base URL" value={form.forge_base_url || ''} onChangeText={(v) => set('forge_base_url', v)} mono />
        <Field
          label="Forge API key"
          value={form.forge_api_key || ''}
          onChangeText={(v) => set('forge_api_key', v)}
          placeholder={secrets.forge_api_key ? '(unchanged)' : ''}
          secure
          mono
        />
      </Card>

    </ScrollView>
      <SaveBar unsaved={unsaved} saving={saving} onSave={save} pad={pad} />
    </View>
  );
}

function SaveBar({ unsaved, saving, onSave, pad }) {
  const { C } = useApp();
  return (
    <View
      style={{
        borderTopWidth: 1,
        borderTopColor: C.line,
        paddingHorizontal: pad,
        paddingVertical: S[3],
        justifyContent: 'center',
        flexDirection: 'row',
        alignItems: 'center',
        gap: S[3],
      }}
    >
      <Button title={saving ? 'Saving…' : 'Save changes'} kind="primary" onPress={onSave} disabled={saving || !unsaved} />
      <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono }}>
        {unsaved > 0 ? `${unsaved} unsaved field${unsaved === 1 ? '' : 's'}` : ''}
      </Text>
    </View>
  );
}
