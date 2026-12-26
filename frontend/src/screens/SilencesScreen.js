// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S, CALM_COLUMN } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Field } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { Choice } from '../components/Choice';
import { DURATIONS, buildInhibition, buildSilence, formatMatchers, parseMatchers, silenceStatus, untilText, windowText } from '../utils/silences.mjs';

// Mute paging on purpose and see exactly what was muted. Muted events are still accepted and
// recorded; they just do not page anyone.
export function SilencesScreen() {
  const { width } = useWindowDimensions();
  const { C, api, session, isAdmin, setError, showToast, confirm } = useApp();
  const canMute = isAdmin || session?.role === 'operator';
  const [silences, setSilences] = useState(null);
  const [rules, setRules] = useState([]);

  const load = useCallback(async () => {
    try {
      const [s, r] = await Promise.all([api.silences(), api.inhibitions()]);
      setSilences(s.items || []);
      setRules(r.items || []);
    } catch (e) {
      setSilences((x) => x || []);
      setError?.(String(e.message || e));
    }
  }, [api, setError]);
  useEffect(() => {
    load();
  }, [load]);

  const act = async (fn, done) => {
    try {
      await fn();
      if (done) showToast?.(done, 'green');
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const pad = width > 1000 ? S[6] : S[4] + 2;
  const now = Date.now();
  const shown = silences || [];
  const live = shown.filter((s) => silenceStatus(s, now) !== 'expired');
  const past = shown.filter((s) => silenceStatus(s, now) === 'expired');

  return (
    <ScrollView contentContainerStyle={{ ...CALM_COLUMN, padding: pad, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Quiet on purpose"
        title="Silences"
        sub="Mute paging for planned work or known noise. Muted events are still accepted and recorded; they just do not page anyone."
      />
      {canMute ? <CreatePanel api={api} act={act} C={C} setError={setError} /> : null}

      <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="Active silences">
        <PanelLabel>In force or scheduled</PanelLabel>
        {silences === null ? <Text style={{ color: C.muted, fontSize: 12 }}>Loading…</Text> : null}
        {silences && live.length === 0 ? <Text style={{ color: C.muted, fontSize: 12 }}>Nothing is muted.</Text> : null}
        {live.map((s) => (
          <SilenceRow key={s.id} s={s} now={now} canMute={canMute} act={act} api={api} C={C} />
        ))}
      </Card>

      {past.length ? (
        <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="Past silences">
          <PanelLabel>Ended</PanelLabel>
          {past.slice(0, 15).map((s) => (
            <SilenceRow key={s.id} s={s} now={now} canMute={false} act={act} api={api} C={C} />
          ))}
        </Card>
      ) : null}

      <RulesPanel rules={rules} isAdmin={isAdmin} act={act} api={api} confirm={confirm} C={C} setError={setError} />
    </ScrollView>
  );
}

function SilenceRow({ s, now, canMute, act, api, C }) {
  const status = silenceStatus(s, now);
  return (
    <View
      accessibilityLabel={`Silence ${s.name || formatMatchers(s.matchers)}, ${status}`}
      style={{ paddingVertical: S[2] + 2, borderTopWidth: 1, borderTopColor: C.line, opacity: status === 'expired' ? 0.6 : 1 }}
    >
      <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{s.name || formatMatchers(s.matchers)}</Text>
      <Text style={{ color: C.muted, fontSize: 12, marginTop: 2 }}>{s.reason}</Text>
      <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono, marginTop: 2 }}>
        {formatMatchers(s.matchers)} · {status} · {untilText(s, now)}{windowText(s) ? ` · ${windowText(s)}` : ''}{s.created_by ? ` · by ${s.created_by}` : ''}
      </Text>
      {canMute && status !== 'expired' ? (
        <View style={{ flexDirection: 'row', marginTop: S[2] }}>
          <Button title="End now" compact kind="secondary" onPress={() => act(() => api.expireSilence(s.id), 'Silence ended')} />
        </View>
      ) : null}
    </View>
  );
}

function CreatePanel({ api, act, C, setError }) {
  const [reason, setReason] = useState('');
  const [name, setName] = useState('');
  const [matchers, setMatchers] = useState('');
  const [duration, setDuration] = useState('4h');
  const [preview, setPreview] = useState(null);

  const check = async () => {
    const parsed = parseMatchers(matchers);
    if (parsed.error) return setError?.(parsed.error);
    if (!parsed.matchers.length) return setError?.('Choose what to mute first, for example tag.site=north.');
    try {
      setPreview(await api.previewSilence(parsed.matchers));
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const create = async () => {
    const built = buildSilence({ reason, name, matchersText: matchers, duration });
    if (built.error) return setError?.(built.error);
    await act(() => api.createSilence(built.body), 'Silence created');
    setReason('');
    setName('');
    setMatchers('');
    setPreview(null);
  };
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="New silence">
      <PanelLabel>New silence</PanelLabel>
      <Field label="WHAT TO MUTE (key=value, comma-separated)" value={matchers} onChangeText={setMatchers} mono placeholder="tag.site=north, type~hvac.*" />
      <Text style={{ color: C.muted, fontSize: 11, marginTop: S[1], lineHeight: 16 }}>
        Keys: type, severity, source, tag.name, data.name. Use = (is), != (is not), ~ (matches a pattern like hvac.*), !~ (does not match).
      </Text>
      <Field label="WHY" value={reason} onChangeText={setReason} placeholder="e.g. replacing pump P7" />
      <Field label="NAME (OPTIONAL)" value={name} onChangeText={setName} placeholder="e.g. Pump P7 swap" />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>FOR</Text>
      <View accessibilityRole="radiogroup" accessibilityLabel="Duration" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {DURATIONS.map((d) => (
          <Choice key={d.id} label={d.label} checked={duration === d.id} onPress={() => setDuration(d.id)} />
        ))}
      </View>
      {preview ? (
        <Text accessibilityLabel="Silence preview" style={{ color: preview.recent ? C.amber : C.muted, fontSize: 12, marginTop: S[3] }}>
          {preview.recent
            ? `Would cover ${preview.recent} event${preview.recent === 1 ? '' : 's'} from the last 24 hours (${preview.open} still open): ${preview.sample.map((e) => e.type).join(', ')}`
            : 'Matches nothing from the last 24 hours. It would only affect events that arrive from now on.'}
        </Text>
      ) : null}
      <View style={{ flexDirection: 'row', gap: 8, marginTop: S[3] }}>
        <Button title="See what it would cover" icon="eye" compact kind="secondary" onPress={check} />
        <Button title="Mute" icon="volume-x" compact onPress={create} />
      </View>
    </Card>
  );
}

function RulesPanel({ rules, isAdmin, act, api, confirm, C, setError }) {
  const [name, setName] = useState('');
  const [source, setSource] = useState('');
  const [target, setTarget] = useState('');
  const [equal, setEqual] = useState('');
  const add = async () => {
    const built = buildInhibition({ name, sourceText: source, targetText: target, equalText: equal });
    if (built.error) return setError?.(built.error);
    await act(() => api.putInhibition(built.id, built.body), 'Rule saved');
    setName('');
    setSource('');
    setTarget('');
    setEqual('');
  };
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="Inhibition rules">
      <PanelLabel>Related alerts</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[2] }}>
        While one kind of event is open, hide another that it explains. For example, while "site down" is open, hide "sensor offline" at the same site.
      </Text>
      {rules.length === 0 ? <Text style={{ color: C.muted, fontSize: 12 }}>No rules yet.</Text> : null}
      {rules.map((r) => (
        <View key={r.id} accessibilityLabel={`Rule ${r.name}`} style={{ flexDirection: 'row', alignItems: 'center', gap: 10, paddingVertical: S[2], borderTopWidth: 1, borderTopColor: C.line }}>
          <View style={{ flex: 1, minWidth: 0 }}>
            <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{r.name}{r.enabled ? '' : '  (off)'}</Text>
            <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono }}>
              while {formatMatchers(r.source)} is open, hide {formatMatchers(r.target)}{r.equal?.length ? ` when ${r.equal.join(', ')} match` : ''}
            </Text>
          </View>
          {isAdmin ? (
            <Button
              title="Delete"
              compact
              kind="danger"
              onPress={async () => {
                if (await confirm('Delete rule?', `"${r.name}" stops hiding related events.`)) act(() => api.deleteInhibition(r.id), 'Rule deleted');
              }}
            />
          ) : null}
        </View>
      ))}
      {isAdmin ? (
        <View style={{ marginTop: S[3] }}>
          <Field label="RULE NAME" value={name} onChangeText={setName} placeholder="e.g. Site down hides sensors" />
          <Field label="WHILE THIS IS OPEN" value={source} onChangeText={setSource} mono placeholder="type=site.down" />
          <Field label="HIDE THESE" value={target} onChangeText={setTarget} mono placeholder="type~sensor.*" />
          <Field label="ONLY WHEN THESE MATCH ON BOTH (OPTIONAL)" value={equal} onChangeText={setEqual} mono placeholder="tag.site" />
          <View style={{ flexDirection: 'row', marginTop: S[3] }}>
            <Button title="Save rule" compact onPress={add} />
          </View>
        </View>
      ) : null}
    </Card>
  );
}
