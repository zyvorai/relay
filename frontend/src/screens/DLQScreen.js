// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useCallback, useEffect, useState } from 'react';
import { ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { S, gridCols } from '../theme';
import { useApp } from '../state/AppContext';
import { Button, Empty } from '../components/UI';
import { PageHeader } from '../components/PageHeader';
import { DLQStoreCard } from '../components/StoreCard';

export function DLQScreen() {
  const { width } = useWindowDimensions();
  const { api, setError, showToast, confirm } = useApp();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState(null);
  const wide = width > 900;
  const cols = gridCols(width);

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
      <PageHeader
        eyebrow="Recovery queue"
        title="DLQ"
        sub="Dead-lettered jobs need replay or resolution before the loop can recover."
        right={<Button title={loading ? '…' : 'Refresh'} kind="secondary" compact onPress={load} />}
      />
      {!items.length ? (
        <Empty icon="archive" title="DLQ empty" body="No dead-lettered jobs for this tenant." />
      ) : (
        <View style={{ flexDirection: 'row', flexWrap: 'wrap', marginHorizontal: -7 }}>
          {items.map((j) => (
            <View key={j.id} style={{ width: `${100 / cols}%`, padding: 7 }}>
              <DLQStoreCard job={j} style={{ height: '100%' }}>
                <View style={{ flexDirection: 'row', gap: S[2] + 2 }}>
                  <Button
                    title="Replay"
                    icon="refresh-cw"
                    compact
                    disabled={busyId === j.id}
                    onPress={() => replay(j.id)}
                  />
                  <Button
                    title="Resolve"
                    icon="check"
                    kind="danger"
                    compact
                    disabled={busyId === j.id}
                    onPress={() => resolve(j.id)}
                  />
                </View>
              </DLQStoreCard>
            </View>
          ))}
        </View>
      )}
    </ScrollView>
  );
}
