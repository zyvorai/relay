// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useCallback, useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, SectionTitle } from '../components/UI';

export function DLQScreen() {
  const { width } = useWindowDimensions();
  const { C, api, setError, showToast, confirm } = useApp();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState(null);
  const wide = width > 900;

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const d = await api.dlq();
      setItems(d.items || []);
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setLoading(false);
    }
  }, [api, setError]);

  useEffect(() => {
    load();
  }, [load]);

  const replay = async (id) => {
    setBusyId(id);
    try {
      await api.replayDLQ(id);
      await load();
      showToast?.('Job queued for replay', 'blue');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setBusyId(null);
    }
  };
  const resolve = async (id) => {
    if (!(await confirm('Resolve job?', 'This drops it from the dead letter queue without retrying.'))) return;
    setBusyId(id);
    try {
      await api.resolveDLQ(id);
      await load();
      showToast?.('Job resolved', 'green');
    } catch (e) {
      setError?.(String(e.message || e));
    } finally {
      setBusyId(null);
    }
  };

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? S[6] : S[4] + 2, paddingBottom: 100 }}>
      <SectionTitle
        eyebrow="Failure recovery"
        title="Dead letter queue"
        right={<Button title={loading ? '…' : 'REFRESH'} kind="secondary" compact onPress={load} />}
      />
      <Text style={{ color: C.muted, fontSize: 13, lineHeight: 20, maxWidth: 640, marginTop: -6, marginBottom: S[4] + 2 }}>
        Jobs that failed past their max attempts — replay to retry, or resolve once handled out of band.
      </Text>
      {!items.length ? (
        <Empty title="DLQ empty" body="No dead-lettered jobs for this tenant." />
      ) : (
        <View style={{ gap: S[3] }}>
          {items.map((j) => (
            <Card key={j.id} style={{ padding: S[4] }}>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: S[3] }}>
                <View style={{ flex: 1 }}>
                  <Text style={{ color: C.text, fontWeight: '800' }}>{j.kind}</Text>
                  <Text style={{ color: C.muted, fontSize: 12, marginTop: 4 }}>
                    job {j.id} · event {j.event_id} · attempts {j.attempts}/{j.max_attempts}
                  </Text>
                  {j.last_error ? (
                    <Text style={{ color: C.red, fontSize: 12, marginTop: S[2] }}>{j.last_error}</Text>
                  ) : null}
                </View>
                <Badge state="failed" label="DLQ" />
              </View>
              <View style={{ flexDirection: 'row', gap: S[2] + 2, marginTop: S[3] + 2 }}>
                <Button
                  title="REPLAY"
                  icon="refresh-cw"
                  compact
                  disabled={busyId === j.id}
                  onPress={() => replay(j.id)}
                />
                <Button
                  title="RESOLVE"
                  icon="check"
                  kind="secondary"
                  compact
                  disabled={busyId === j.id}
                  onPress={() => resolve(j.id)}
                />
              </View>
            </Card>
          ))}
        </View>
      )}
    </ScrollView>
  );
}
