// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, staggerIn } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, Field, Toggle } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';

function csv(list) {
  return (list || []).join(', ');
}
function parseCsv(s) {
  return s
    .split(',')
    .map((x) => x.trim())
    .filter(Boolean);
}

// Categories bundle a Policy + action-target wiring + (optionally) a
// relay-edge family into one reusable, applyable template — see
// PolicyForm in PoliciesScreen.js for the fuller reliability-contract
// editor a category's resulting policy can be refined with after Apply.
export function CategoriesScreen() {
  const { width } = useWindowDimensions();
  const { C, categories, putCategory, deleteCategory, applyCategory, purgeCategory, isAdmin, loading, setScreen, confirm, showToast } = useApp();
  const cols = width > 1000 ? 2 : 1;
  const [creating, setCreating] = useState(false);

  const onApply = async (cat) => {
    try {
      const result = await applyCategory(cat.id);
      const parts = Object.entries(result)
        .map(([k, v]) => `${k}: ${v}`)
        .join(' · ');
      const anyError = Object.values(result).some((v) => String(v).startsWith('error'));
      showToast(anyError ? `Applied "${cat.name}" with issues — ${parts}` : `Applied "${cat.name}"`, anyError ? 'amber' : 'green');
    } catch {
      // error surfaced via AppContext's error banner already
    }
  };

  const onPurge = async (cat) => {
    if (!(await confirm('Purge category data?', `The "${cat.name}" policy, every event it matched, and its relay-edge publishing (if any) will be wiped. Other categories and the rest of this tenant are untouched. This cannot be undone.`))) return;
    try {
      const result = await purgeCategory(cat.id);
      showToast(`Purged "${cat.name}" — ${result.events_deleted} event(s) removed`, 'amber');
    } catch {
      // error surfaced via AppContext's error banner already
    }
  };

  return (
    <ScrollView contentContainerStyle={{ padding: width > 1000 ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Onboarding"
        title="Categories"
        sub="Pick a generic category and apply it — creates the reliability policy, wires the action target, and (when relay-edge is configured) seeds the matching simulator family, all in one step. Edit the resulting policy or delete a custom category anytime."
        right={
          isAdmin ? (
            <Button title={creating ? 'Cancel' : '+ New category'} kind="secondary" compact onPress={() => setCreating((v) => !v)} />
          ) : null
        }
      />

      {isAdmin && creating ? (
        <View style={{ marginBottom: 20 }}>
          <CategoryForm putCategory={putCategory} loading={loading} onSaved={() => setCreating(false)} />
        </View>
      ) : null}

      {categories.length ? (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {categories.map((cat, i) => (
            <View key={cat.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <Card style={staggerIn(i)}>
                <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 12 }}>
                  <View style={{ flex: 1 }}>
                    <Text style={{ color: C.text, fontSize: 18, fontWeight: '700', fontFamily: FONT.display }}>{cat.name}</Text>
                    <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginTop: 6 }}>{cat.description}</Text>
                  </View>
                  <Badge state={cat.builtin ? 'info' : 'notifying'} label={cat.builtin ? 'BUILT-IN' : 'CUSTOM'} />
                </View>

                <PanelLabel>Wiring</PanelLabel>
                <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, lineHeight: 17 }}>
                  policy: {cat.policy_template?.event_types?.length || 0} event type(s){'\n'}
                  action target: {cat.action_target_key || '—'}{'\n'}
                  relay-edge family: {cat.relay_edge_family || 'n/a'}
                </Text>

                <View style={{ flexDirection: 'row', gap: 8, marginTop: 16, flexWrap: 'wrap' }}>
                  <Button title="Apply" compact disabled={!isAdmin || loading} onPress={() => onApply(cat)} />
                  {isAdmin ? (
                    <Button title="Edit policy" kind="secondary" compact onPress={() => setScreen('policies')} />
                  ) : null}
                  {isAdmin ? (
                    <Button title="Purge data" kind="secondary" compact disabled={loading} onPress={() => onPurge(cat)} />
                  ) : null}
                  {isAdmin && !cat.builtin ? (
                    <Button title="Delete" kind="danger" compact disabled={loading} onPress={() => deleteCategory(cat.id)} />
                  ) : null}
                </View>
              </Card>
            </View>
          ))}
        </View>
      ) : (
        <Empty title="No categories yet" body="Categories appear after sign-in when the Relay API is reachable." />
      )}
    </ScrollView>
  );
}

function CategoryForm({ putCategory, loading, onSaved }) {
  const { C } = useApp();
  const [id, setId] = useState('');
  const [name, setName] = useState('');
  const [description, setDescription] = useState('');
  const [actionTargetKey, setActionTargetKey] = useState('');
  const [actionTargetURL, setActionTargetURL] = useState('mock://');
  const [relayEdgeFamily, setRelayEdgeFamily] = useState('');
  const [eventTypes, setEventTypes] = useState('');
  const [severities, setSeverities] = useState('critical, high');
  const [channels, setChannels] = useState('fcm');
  const [ackRequired, setAckRequired] = useState(true);
  const [ackTimeout, setAckTimeout] = useState('300');

  const save = () => {
    const catId = (id || name)
      .trim()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/(^-|-$)/g, '');
    if (!catId || !name.trim() || !parseCsv(eventTypes).length) return;
    putCategory({
      id: catId,
      name: name.trim(),
      description: description.trim(),
      action_target_key: actionTargetKey.trim(),
      action_target_url_placeholder: actionTargetURL.trim(),
      relay_edge_family: relayEdgeFamily.trim(),
      policy_template: {
        name: name.trim(),
        description: description.trim(),
        event_types: parseCsv(eventTypes),
        severities: parseCsv(severities),
        initial_channels: parseCsv(channels),
        ack_required: ackRequired,
        ack_timeout_seconds: parseInt(ackTimeout, 10) || 0,
        max_attempts: 5,
        enabled: true,
      },
    }).then(() => onSaved?.());
  };

  return (
    <Card>
      <Text style={{ color: C.text, fontSize: 16, fontWeight: '700', fontFamily: FONT.display }}>New category</Text>
      <Field label="ID (optional, derived from name)" value={id} onChangeText={setId} mono />
      <Field label="NAME" value={name} onChangeText={setName} placeholder="HVAC" />
      <Field label="DESCRIPTION" value={description} onChangeText={setDescription} multiline />
      <Field label="EVENT TYPES (comma-separated)" value={eventTypes} onChangeText={setEventTypes} placeholder="hvac.filter.dirty, hvac.temp.critical" mono />
      <Field label="SEVERITIES (comma-separated)" value={severities} onChangeText={setSeverities} mono />
      <Field label="INITIAL CHANNELS (comma-separated)" value={channels} onChangeText={setChannels} mono />
      <Toggle label="ACK required" value={ackRequired} onValueChange={setAckRequired} />
      <Field label="ACK TIMEOUT (seconds)" value={ackTimeout} onChangeText={setAckTimeout} mono />
      <Field label="ACTION TARGET KEY" value={actionTargetKey} onChangeText={setActionTargetKey} placeholder="hvac-controller" mono />
      <Field label="ACTION TARGET URL (placeholder, edit later in Settings)" value={actionTargetURL} onChangeText={setActionTargetURL} mono />
      <Field
        label="RELAY-EDGE FAMILY (optional — firewater|fleet|remote-edge)"
        value={relayEdgeFamily}
        onChangeText={setRelayEdgeFamily}
        placeholder="leave blank if this category has no relay-edge simulator"
        mono
      />
      <View style={{ marginTop: 16 }}>
        <Button title="Save category" disabled={loading || !name.trim() || !parseCsv(eventTypes).length} onPress={save} />
      </View>
    </Card>
  );
}
