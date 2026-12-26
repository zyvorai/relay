// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useMemo, useState } from 'react';
import { ScrollView, Text, TextInput, View, useWindowDimensions } from 'react-native';
import { FONT, S, gridCols, staggerIn, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, Field } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { copyText } from '../utils/download';
import { filterTenants } from '../utils/events.mjs';

// Superadmin-only: the tenant registry. Unlike Categories/Policies/etc,
// this screen is not scoped to any one tenant's data — it manages the
// tenants themselves (add/modify/purge/delete), see backend/internal/
// httpapi/tenants.go.
export function TenantsScreen() {
  const { width } = useWindowDimensions();
  const { C, tenants, tenantTemplates, putTenant, deleteTenant, purgeTenant, confirm, loading, showToast } = useApp();
  const cols = gridCols(width);
  const [creating, setCreating] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const [creds, setCreds] = useState(null);
  const [q, setQ] = useState('');
  const shownTenants = useMemo(() => filterTenants(tenants, q), [tenants, q]);
  const copy = async (label, value) => {
    const ok = await copyText(value);
    showToast(ok ? `${label} copied` : 'Copy is not available in this browser', ok ? 'green' : 'amber');
  };
  const editingTenant = tenants.find((t) => t.id === editingId) || null;

  const onPurge = async (t) => {
    if (!(await confirm('Purge tenant data?', `All events, policies, categories, and settings for "${t.id}" will be wiped. The tenant itself stays registered so it can be reused. This cannot be undone.`))) return;
    try {
      await purgeTenant(t.id);
      showToast(`Purged "${t.id}"`, 'amber');
    } catch {
      // error surfaced via AppContext's error banner already
    }
  };

  const onDelete = async (t) => {
    if (!(await confirm('Delete tenant?', `"${t.id}" and all of its data will be permanently removed. This cannot be undone.`))) return;
    try {
      await deleteTenant(t.id);
      showToast(`Deleted "${t.id}"`, 'red');
    } catch {
      // error surfaced via AppContext's error banner already
    }
  };

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Tenant registry"
        title="Tenants"
        sub="Provision, modify, purge, or delete tenants. Each tenant's data is fully isolated."
        right={
          <Button
            title={creating ? 'Cancel' : '+ New tenant'}
            kind="secondary"
            compact
            onPress={() => {
              setEditingId(null);
              setCreating((v) => !v);
            }}
          />
        }
      />

      {creating ? (
        <View style={{ marginBottom: S[5] - 2 }}>
          <TenantForm putTenant={putTenant} templates={tenantTemplates} loading={loading} showToast={showToast} onCreds={setCreds} onSaved={() => setCreating(false)} />
        </View>
      ) : editingTenant ? (
        <View style={{ marginBottom: S[5] - 2 }}>
          <TenantForm
            putTenant={putTenant}
            templates={tenantTemplates}
            loading={loading}
            showToast={showToast}
            editing={editingTenant}
            onSaved={() => setEditingId(null)}
            onCancel={() => setEditingId(null)}
          />
        </View>
      ) : null}

      {creds ? (
        <View style={{ marginBottom: S[5] - 2 }}>
          <Card elevated accessibilityLabel="New tenant demo credentials">
            <PanelLabel>Demo login · shown once</PanelLabel>
            <Text style={{ color: C.muted, fontSize: 13, marginBottom: S[3], fontFamily: FONT.body }}>
              Tenant "{creds.id}" is ready. Copy the password now; it cannot be shown again.
            </Text>
            <Text selectable style={{ color: C.text, fontSize: 14, fontFamily: FONT.mono }}>
              user: {creds.user}
            </Text>
            <Text selectable style={{ color: C.text, fontSize: 14, fontFamily: FONT.mono, marginTop: 4 }}>
              password: {creds.password}
            </Text>
            <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: S[3] }}>
              <Button title="Copy password" icon="copy" compact onPress={() => copy('Password', creds.password)} />
              <Button title="Copy user" icon="copy" kind="secondary" compact onPress={() => copy('User', creds.user)} />
              <Button title="Dismiss" kind="secondary" compact onPress={() => setCreds(null)} />
            </View>
          </Card>
        </View>
      ) : null}

      {tenants.length > 1 ? (
        <View style={{ marginBottom: S[4], maxWidth: 360, flexDirection: 'row', alignItems: 'center', height: 40, borderRadius: 12, borderWidth: 1, borderColor: C.line, backgroundColor: C.panel, paddingHorizontal: 12 }}>
          <TextInput
            accessibilityLabel="Search tenants"
            value={q}
            onChangeText={setQ}
            placeholder="Search tenants…"
            placeholderTextColor={C.muted2}
            style={{ flex: 1, height: 38, borderWidth: 0, backgroundColor: 'transparent', color: C.text, fontSize: 13, outlineStyle: 'none', fontFamily: FONT.body }}
          />
        </View>
      ) : null}

      {tenants.length && !shownTenants.length ? (
        <Empty icon="search" title="No matching tenants" body="No tenants match your search." />
      ) : tenants.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {shownTenants.map((t, i) => (
            <View key={t.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <Card style={staggerIn(i)}>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: S[3] }}>
                  <View style={{ flex: 1 }}>
                    <Text style={{ color: C.text, fontSize: 18, fontWeight: '700', fontFamily: FONT.display }}>{t.name || t.id}</Text>
                    <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginTop: S[1] + 2 }}>{t.description || t.id}</Text>
                  </View>
                  <View style={{ flexDirection: 'row', gap: S[1] + 2 }}>
                    <Badge state={t.status === 'purged' ? 'failed' : 'healthy'} label={t.status?.toUpperCase() || 'ACTIVE'} />
                    {t.builtin ? <Badge state="notifying" label="TEMPLATE" /> : null}
                  </View>
                </View>

                <PanelLabel>Registry</PanelLabel>
                <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, lineHeight: 17 }}>
                  id: {t.id}{'\n'}
                  template: {t.template_id || 'none'}{'\n'}
                  created: {t.created_at ? new Date(t.created_at).toLocaleString() : '—'}
                </Text>

                <View style={{ flexDirection: 'row', gap: S[2], marginTop: S[4], flexWrap: 'wrap' }}>
                  <Button
                    title="Edit"
                    kind="secondary"
                    compact
                    disabled={loading}
                    onPress={() => {
                      setCreating(false);
                      setEditingId(t.id);
                    }}
                  />
                  <Button title="Purge data" kind="secondary" compact disabled={loading} onPress={() => onPurge(t)} />
                  <Button title="Delete" kind="danger" compact disabled={loading} onPress={() => onDelete(t)} />
                </View>
              </Card>
            </View>
          ))}
        </View>
      ) : (
        <Empty icon="users" title="No tenants yet" body="Add one above, optionally starting from a built-in template." />
      )}
    </ScrollView>
  );
}

function TenantForm({ putTenant, templates, loading, showToast, editing, onSaved, onCancel, onCreds }) {
  const { C } = useApp();
  const isEdit = !!editing;
  const [id, setId] = useState(editing?.id || '');
  const [name, setName] = useState(editing?.name || '');
  const [description, setDescription] = useState(editing?.description || '');
  const [templateId, setTemplateId] = useState(editing?.template_id || '');

  const idValid = /^[a-z0-9-]{2,40}$/.test(id.trim());

  const save = () => {
    if (!idValid) return;
    putTenant({
      id: id.trim(),
      name: name.trim(),
      description: description.trim(),
      template_id: templateId.trim(),
    }).then((result) => {
      if (result?.demo_password) {
        onCreds?.({ id: result.id, user: result.demo_user || 'demo', password: result.demo_password });
        showToast(`"${result.id}" ready — copy its demo login from the panel below`, 'blue');
      } else if (isEdit) {
        showToast(`Saved "${result.id}"`, 'green');
      }
      onSaved?.();
    });
  };

  return (
    <Card>
      <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display }}>
        {isEdit ? `Edit "${editing.id}"` : 'New tenant'}
      </Text>
      {isEdit ? (
        <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, marginTop: S[2] + 2 }}>id: {editing.id} (fixed — delete and re-add to change it)</Text>
      ) : (
        <Field label="ID (lowercase, digits, hyphens)" value={id} onChangeText={setId} placeholder="acme" />
      )}
      <Field label="NAME" value={name} onChangeText={setName} placeholder="Acme Corp" />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <Field
        label={`TEMPLATE ${isEdit ? '(metadata only — does not re-provision)' : '(optional'} — ${templates.map((t) => t.id).join(', ') || 'none available'}${isEdit ? '' : ')'}`}
        value={templateId}
        onChangeText={setTemplateId}
        placeholder="leave blank for a bare tenant"
      />
      <View style={{ marginTop: S[4], flexDirection: 'row', gap: S[2] }}>
        <Button title={isEdit ? 'Save changes' : 'Create tenant'} disabled={loading || !idValid} onPress={save} />
        {isEdit ? <Button title="Cancel" kind="secondary" disabled={loading} onPress={onCancel} /> : null}
      </View>
    </Card>
  );
}
