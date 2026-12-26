// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useCallback, useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Card, Empty, Field } from '../components/UI';
import { PageHeader, PanelLabel } from '../components/PageHeader';
import { Choice } from '../components/Choice';
import { COMMON_ZONES, buildContact, buildOverride, buildRotation, buildTeam, formatShift } from '../utils/oncall.mjs';

const todayISO = () => new Date().toISOString().slice(0, 10);

// Who is on call, who can be reached, and how pages are routed. Anyone can look; admins edit people,
// teams and rotations; operators can arrange a swap.
export function OnCallScreen() {
  const { width } = useWindowDimensions();
  const { C, api, session, isAdmin, setError, showToast, confirm } = useApp();
  const canSwap = isAdmin || session?.role === 'operator';
  const [data, setData] = useState(null);

  const load = useCallback(async () => {
    try {
      const [c, t, s] = await Promise.all([api.contacts(), api.teams(), api.schedules()]);
      const schedules = s.items || [];
      const detail = {};
      await Promise.all(
        schedules.map(async (sc) => {
          const [now, sh, ov] = await Promise.all([api.scheduleOnCall(sc.id), api.scheduleShifts(sc.id), api.scheduleOverrides(sc.id)]);
          detail[sc.id] = { now: now.on_call, shifts: sh.shifts || [], overrides: ov.items || [] };
        }),
      );
      setData({ contacts: c.items || [], teams: t.items || [], schedules, detail });
    } catch (e) {
      setData((d) => d || { contacts: [], teams: [], schedules: [], detail: {} });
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
  if (!data) {
    return (
      <ScrollView contentContainerStyle={{ padding: pad }}>
        <PageHeader eyebrow="Who gets paged" title="On-call" sub="Loading…" />
      </ScrollView>
    );
  }
  const nameOf = (id) => data.contacts.find((c) => c.id === id)?.name || id;

  return (
    <ScrollView contentContainerStyle={{ padding: pad, paddingBottom: 100 }}>
      <PageHeader
        eyebrow="Who gets paged"
        title="On-call"
        sub="Schedules decide who is paged when an escalation runs. Point a policy at a schedule, a team or a person."
      />

      {data.schedules.length === 0 ? (
        <Empty title="No schedules yet" body={isAdmin ? 'Add people, then create a rotation below.' : 'An admin has not set up an on-call schedule.'} icon="calendar" />
      ) : (
        data.schedules.map((sc) => (
          <ScheduleCard key={sc.id} sc={sc} d={data.detail[sc.id]} contacts={data.contacts} nameOf={nameOf} canSwap={canSwap} isAdmin={isAdmin} act={act} api={api} confirm={confirm} C={C} />
        ))
      )}

      <PeoplePanel data={data} isAdmin={isAdmin} act={act} api={api} confirm={confirm} C={C} />
      <TeamsPanel data={data} isAdmin={isAdmin} act={act} api={api} confirm={confirm} C={C} />
      {isAdmin ? <RotationPanel data={data} act={act} api={api} C={C} /> : null}
    </ScrollView>
  );
}

function ScheduleCard({ sc, d, contacts, nameOf, canSwap, isAdmin, act, api, confirm, C }) {
  const { setError } = useApp();
  const [open, setOpen] = useState(false);
  const [who, setWho] = useState('');
  const [fromDate, setFromDate] = useState(todayISO());
  const [fromTime, setFromTime] = useState('09:00');
  const [toDate, setToDate] = useState(todayISO());
  const [toTime, setToTime] = useState('18:00');
  const [note, setNote] = useState('');
  const submit = async () => {
    const built = buildOverride({ contact: who, fromDate, fromTime, toDate, toTime, timezone: sc.timezone, note });
    if (built.error) return setError?.(built.error);
    await act(() => api.addScheduleOverride(sc.id, built.body), 'Cover arranged');
    setOpen(false);
  };
  const now = d?.now;
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel={`Schedule ${sc.name}`}>
      <PanelLabel>{sc.name} · {sc.timezone}</PanelLabel>
      <Text accessibilityLabel="On call now" style={{ color: C.text, fontSize: 20, fontWeight: '700', fontFamily: FONT.display }}>
        {now ? `${now.name} is on call` : 'Nobody is on call right now'}
      </Text>
      {now ? <Text style={{ color: C.muted, fontSize: 12, marginTop: 2 }}>{now.source === 'override' ? 'covering (override)' : now.source === 'fallback' ? 'fallback contact' : 'from the rotation'}</Text> : null}
      <View accessibilityLabel="Upcoming shifts" style={{ marginTop: S[3] }}>
        {(d?.shifts || []).slice(0, 8).map((s, i) => (
          <Text key={i} style={{ color: C.muted, fontSize: 12, fontFamily: FONT.mono, lineHeight: 20 }}>
            {s.name || nameOf(s.contact)} · {formatShift(s, sc.timezone)}{s.source === 'override' ? ' · cover' : ''}
          </Text>
        ))}
      </View>
      {(d?.overrides || []).length ? (
        <View accessibilityLabel="Overrides" style={{ marginTop: S[3] }}>
          {d.overrides.map((o) => (
            <View key={o.id} style={{ flexDirection: 'row', alignItems: 'center', gap: 10, marginTop: 4 }}>
              <Text style={{ color: C.text, fontSize: 12, flex: 1 }}>
                {nameOf(o.contact)} covers {formatShift({ from: o.from, to: o.to }, sc.timezone)}{o.note ? ` — ${o.note}` : ''}
              </Text>
              {canSwap ? <Button title="Remove" compact kind="secondary" onPress={() => act(() => api.deleteScheduleOverride(sc.id, o.id), 'Cover removed')} /> : null}
            </View>
          ))}
        </View>
      ) : null}
      <View style={{ flexDirection: 'row', gap: 8, marginTop: S[3], flexWrap: 'wrap' }}>
        {canSwap ? <Button title={open ? 'Close' : 'Arrange cover'} icon="repeat" compact kind="secondary" onPress={() => setOpen(!open)} /> : null}
        {isAdmin ? (
          <Button
            title="Delete schedule"
            compact
            kind="danger"
            onPress={async () => {
              if (await confirm('Delete schedule?', `"${sc.name}" and its cover arrangements are removed. A policy that escalates to it blocks this.`)) {
                act(() => api.deleteSchedule(sc.id), 'Schedule deleted');
              }
            }}
          />
        ) : null}
      </View>
      {open ? (
        <View accessibilityLabel="Arrange cover" style={{ marginTop: S[3] }}>
          <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1 }}>WHO COVERS (times are in {sc.timezone})</Text>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginTop: S[2] }}>
            {contacts.filter((c) => c.enabled).map((c) => (
              <Choice key={c.id} label={c.name} checked={who === c.id} onPress={() => setWho(c.id)} />
            ))}
          </View>
          <Field label="FROM DATE" value={fromDate} onChangeText={setFromDate} placeholder="2026-11-02" />
          <Field label="FROM TIME" value={fromTime} onChangeText={setFromTime} placeholder="09:00" />
          <Field label="TO DATE" value={toDate} onChangeText={setToDate} placeholder="2026-11-02" />
          <Field label="TO TIME" value={toTime} onChangeText={setToTime} placeholder="18:00" />
          <Field label="NOTE (OPTIONAL)" value={note} onChangeText={setNote} placeholder="e.g. Ann is at a conference" />
          <View style={{ flexDirection: 'row', marginTop: S[3] }}>
            <Button title="Arrange cover" compact onPress={submit} />
          </View>
        </View>
      ) : null}
    </Card>
  );
}

function PeoplePanel({ data, isAdmin, act, api, confirm, C }) {
  const { setError } = useApp();
  const [name, setName] = useState('');
  const [channels, setChannels] = useState('');
  const add = async () => {
    const built = buildContact({ name, channelsText: channels });
    if (built.error) return setError?.(built.error);
    await act(() => api.putContact(built.id, built.body), 'Person added');
    setName('');
    setChannels('');
  };
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="People">
      <PanelLabel>People</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[2] }}>
        Anyone Revati can notify. They do not need a login. Addresses are shown masked unless you are an admin.
      </Text>
      {data.contacts.length === 0 ? <Text style={{ color: C.muted, fontSize: 12 }}>No people yet.</Text> : null}
      {data.contacts.map((c) => (
        <View key={c.id} accessibilityLabel={`Person ${c.name}${c.enabled ? '' : ', off'}`} style={{ flexDirection: 'row', alignItems: 'center', gap: 10, paddingVertical: S[2], borderTopWidth: 1, borderTopColor: C.line, opacity: c.enabled ? 1 : 0.6 }}>
          <View style={{ flex: 1, minWidth: 0 }}>
            <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{c.name}{c.enabled ? '' : '  (off)'}</Text>
            <Text style={{ color: C.muted, fontSize: 11, fontFamily: FONT.mono }}>{Object.entries(c.channels || {}).map(([k, v]) => `${k}: ${v}`).join(' · ')}</Text>
          </View>
          {isAdmin ? (
            <>
              <Button title={c.enabled ? 'Turn off' : 'Turn on'} compact kind="secondary" onPress={() => act(() => api.putContact(c.id, { name: c.name, channels: c.channels, preferred: c.preferred, enabled: !c.enabled }))} />
              <Button
                title="Delete"
                compact
                kind="danger"
                onPress={async () => {
                  if (await confirm('Delete person?', `"${c.name}" is removed. A team, schedule or policy that uses them blocks this.`)) {
                    act(() => api.deleteContact(c.id), 'Person deleted');
                  }
                }}
              />
            </>
          ) : null}
        </View>
      ))}
      {isAdmin ? (
        <View style={{ marginTop: S[3] }}>
          <Field label="NAME" value={name} onChangeText={setName} placeholder="e.g. Ann Lee" />
          <Field label="WAYS TO REACH THEM (channel=address, one per line)" value={channels} onChangeText={setChannels} multiline mono placeholder={'sms=+4915100123\nemail=ann@example.com'} />
          <View style={{ flexDirection: 'row', marginTop: S[3] }}>
            <Button title="Add person" icon="user-plus" compact onPress={add} />
          </View>
        </View>
      ) : null}
    </Card>
  );
}

function TeamsPanel({ data, isAdmin, act, api, confirm, C }) {
  const { setError } = useApp();
  const [name, setName] = useState('');
  const [members, setMembers] = useState([]);
  const add = async () => {
    const built = buildTeam({ name, members });
    if (built.error) return setError?.(built.error);
    await act(() => api.putTeam(built.id, built.body), 'Team saved');
    setName('');
    setMembers([]);
  };
  const toggle = (id) => setMembers((m) => (m.includes(id) ? m.filter((x) => x !== id) : [...m, id]));
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="Teams">
      <PanelLabel>Teams</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[2] }}>Paging a team pages every member who is switched on.</Text>
      {data.teams.length === 0 ? <Text style={{ color: C.muted, fontSize: 12 }}>No teams yet.</Text> : null}
      {data.teams.map((t) => (
        <View key={t.id} accessibilityLabel={`Team ${t.name}`} style={{ flexDirection: 'row', alignItems: 'center', gap: 10, paddingVertical: S[2], borderTopWidth: 1, borderTopColor: C.line }}>
          <View style={{ flex: 1 }}>
            <Text style={{ color: C.text, fontSize: 14, fontWeight: '600', fontFamily: FONT.body }}>{t.name}</Text>
            <Text style={{ color: C.muted, fontSize: 11 }}>{t.members.map((m) => data.contacts.find((c) => c.id === m)?.name || m).join(', ')}</Text>
          </View>
          {isAdmin ? (
            <Button
              title="Delete"
              compact
              kind="danger"
              onPress={async () => {
                if (await confirm('Delete team?', `"${t.name}" is removed. A policy that pages it blocks this.`)) act(() => api.deleteTeam(t.id), 'Team deleted');
              }}
            />
          ) : null}
        </View>
      ))}
      {isAdmin && data.contacts.length ? (
        <View style={{ marginTop: S[3] }}>
          <Field label="TEAM NAME" value={name} onChangeText={setName} placeholder="e.g. Plant operations" />
          <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>MEMBERS</Text>
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
            {data.contacts.map((c) => (
              <Choice key={c.id} multi label={c.name} checked={members.includes(c.id)} onPress={() => toggle(c.id)} />
            ))}
          </View>
          <View style={{ flexDirection: 'row', marginTop: S[3] }}>
            <Button title="Save team" compact onPress={add} />
          </View>
        </View>
      ) : null}
    </Card>
  );
}

function RotationPanel({ data, act, api, C }) {
  const { setError } = useApp();
  const [name, setName] = useState('');
  const [zone, setZone] = useState('UTC');
  const [people, setPeople] = useState([]);
  const [every, setEvery] = useState('7');
  const [unit, setUnit] = useState('days');
  const [startDate, setStartDate] = useState(todayISO());
  const [startTime, setStartTime] = useState('09:00');
  const [fallback, setFallback] = useState('');
  const toggle = (id) => setPeople((m) => (m.includes(id) ? m.filter((x) => x !== id) : [...m, id]));
  const create = async () => {
    const built = buildRotation({ name, timezone: zone, people, every, unit, startDate, startTime, fallback });
    if (built.error) return setError?.(built.error);
    await act(() => api.putSchedule(built.id, built.body), 'Rotation created');
    setName('');
  };
  if (data.contacts.length === 0) return null;
  return (
    <Card elevated style={{ marginBottom: S[4], padding: S[4] + 2 }} accessibilityLabel="New rotation">
      <PanelLabel>New rotation</PanelLabel>
      <Text style={{ color: C.muted, fontSize: 12, lineHeight: 18, marginBottom: S[2] }}>
        People take turns in the order you pick them. With days, the handoff stays at the same local time across daylight saving. Layers, night windows and several rotations are available through the API.
      </Text>
      <Field label="SCHEDULE NAME" value={name} onChangeText={setName} placeholder="e.g. Plant primary" />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>TIME ZONE</Text>
      <View accessibilityRole="radiogroup" accessibilityLabel="Time zone" style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {COMMON_ZONES.map((z) => (
          <Choice key={z} label={z} checked={zone === z} onPress={() => setZone(z)} />
        ))}
      </View>
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>IN ROTATION (TAP IN ORDER)</Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {data.contacts.map((c) => (
          <Choice key={c.id} multi label={people.includes(c.id) ? `${people.indexOf(c.id) + 1}. ${c.name}` : c.name} checked={people.includes(c.id)} onPress={() => toggle(c.id)} />
        ))}
      </View>
      <Field label="ROTATE EVERY" value={every} onChangeText={setEvery} placeholder="7" />
      <View accessibilityRole="radiogroup" accessibilityLabel="Rotation unit" style={{ flexDirection: 'row', gap: 8, marginTop: S[2] }}>
        <Choice label="days" checked={unit === 'days'} onPress={() => setUnit('days')} />
        <Choice label="hours" checked={unit === 'hours'} onPress={() => setUnit('hours')} />
      </View>
      <Field label="FIRST PERSON STARTS (DATE)" value={startDate} onChangeText={setStartDate} placeholder="2026-11-02" />
      <Field label="FIRST PERSON STARTS (LOCAL TIME)" value={startTime} onChangeText={setStartTime} placeholder="09:00" />
      <Text style={{ color: C.muted2, fontSize: 9, fontWeight: '900', letterSpacing: 1, marginTop: S[3], marginBottom: S[2] }}>IF NOBODY IS ON CALL, PAGE (OPTIONAL)</Text>
      <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8 }}>
        {data.contacts.map((c) => (
          <Choice key={c.id} label={c.name} checked={fallback === c.id} onPress={() => setFallback(fallback === c.id ? '' : c.id)} />
        ))}
      </View>
      <View style={{ flexDirection: 'row', marginTop: S[3] }}>
        <Button title="Create rotation" icon="calendar" compact onPress={create} />
      </View>
    </Card>
  );
}
