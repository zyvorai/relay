// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Empty, Field, Toggle } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { copyText, downloadText } from '../utils/download';
import { parseEnv } from '../utils/envfile.mjs';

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

// Read-only view of what the relay is actually running with (secrets are never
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
    const ok = downloadText('relay.env', text || '');
    showToast?.(ok ? 'Downloaded relay.env' : 'Download is only available in the browser', ok ? 'green' : 'amber');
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
      <ScrollView contentContainerStyle={{ padding: S[5] + 2 }}>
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
      showToast(needRestart ? 'Saved — restart Relay for storage/TLS/workers/demo mode' : 'Settings saved and applied', needRestart ? 'amber' : 'green');
      refresh?.();
    } catch (err) {
      setError(err.message || String(err));
    } finally {
      setSaving(false);
    }
  };

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 120 }}>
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
          label="Relay-edge base URL (for Categories → Apply seed/config)"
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

      <SaveBar unsaved={unsaved} saving={saving} onSave={save} />
    </ScrollView>
  );
}

function SaveBar({ unsaved, saving, onSave }) {
  const { C } = useApp();
  return (
    <View
      style={{
        position: 'sticky',
        bottom: S[4],
        alignSelf: 'flex-start',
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
