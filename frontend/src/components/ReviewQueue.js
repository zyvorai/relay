// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Automatic approvals that a policy picked for a person to look at afterwards.

import React, { useCallback, useEffect, useState } from 'react';
import { Text, View } from 'react-native';
import { FONT, S } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Field } from './UI';
import { Nudge } from './Calm';
import { ago } from '../utils/reliability.mjs';

export function ReviewQueue() {
  const { C, api, session, isAdmin, openEvent, setError, showToast } = useApp();
  const canReview = isAdmin || session?.role === 'operator';
  const [items, setItems] = useState([]);
  const [notes, setNotes] = useState({});

  const load = useCallback(async () => {
    try {
      const d = await api.reviews('pending');
      setItems(d.items || []);
    } catch (e) {
      setError?.(String(e.message || e));
    }
  }, [api, setError]);
  useEffect(() => {
    load();
  }, [load]);

  const record = async (r, verdict) => {
    try {
      await api.reviewEvent(r.event_id, verdict, (notes[r.event_id] || '').trim());
      showToast?.(verdict === 'ok' ? 'Marked as right' : 'Problem recorded', verdict === 'ok' ? 'green' : 'amber');
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };

  if (!items.length) return null;
  return (
    <Nudge
      title={items.length === 1 ? 'Check 1 automatic approval.' : `Check ${items.length} automatic approvals.`}
      body="No person approved these before they ran. Your answer is recorded on the event and changes nothing else."
    >
      {items.map((r) => (
        <View key={r.event_id} accessibilityLabel={`Review ${r.event_id}`} style={{ borderTopWidth: 1, borderTopColor: C.line, marginTop: S[4], paddingTop: S[4] }}>
          <Text style={{ color: C.text, fontSize: 16, fontWeight: '600', fontFamily: FONT.body }}>{r.policy_id}</Text>
          <Text style={{ color: C.muted, fontSize: 12, marginTop: 2, fontFamily: FONT.mono }}>{r.event_id} · {ago(r.created_at)}</Text>
          {canReview ? <Field label="NOTE (OPTIONAL)" value={notes[r.event_id] || ''} onChangeText={(v) => setNotes((n) => ({ ...n, [r.event_id]: v }))} /> : null}
          <View style={{ flexDirection: 'row', flexWrap: 'wrap', gap: S[2], marginTop: S[3] }}>
            <Button title="Open event" kind="secondary" compact onPress={() => openEvent(r.event_id)} />
            {canReview ? (
              <>
                <Button title="Looks right" icon="check" compact onPress={() => record(r, 'ok')} />
                <Button title="Report a problem" kind="danger" compact onPress={() => record(r, 'problem')} />
              </>
            ) : null}
          </View>
        </View>
      ))}
    </Nudge>
  );
}
