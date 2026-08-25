import React, { useCallback, useEffect, useState } from 'react';
import { Pressable, ScrollView, Text, View, useWindowDimensions } from 'react-native';
import { C } from '../theme';
import { useApp } from '../state/AppContext';
import { Badge, Button, Card, Empty, SectionTitle } from '../components/UI';

export function DLQScreen() {
  const { width } = useWindowDimensions();
  const { api, setError } = useApp();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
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
    try {
      await api.replayDLQ(id);
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };
  const resolve = async (id) => {
    try {
      await api.resolveDLQ(id);
      await load();
    } catch (e) {
      setError?.(String(e.message || e));
    }
  };

  return (
    <ScrollView contentContainerStyle={{ padding: wide ? 28 : 18, paddingBottom: 100 }}>
      <View style={{ flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', marginBottom: 18 }}>
        <SectionTitle title="Dead letter queue" subtitle="Failed jobs past max attempts — replay or resolve" />
        <Button label={loading ? '…' : 'Refresh'} onPress={load} />
      </View>
      {!items.length ? (
        <Empty title="DLQ empty" body="No dead-lettered jobs for this tenant." />
      ) : (
        <View style={{ gap: 12 }}>
          {items.map((j) => (
            <Card key={j.id} style={{ padding: 16 }}>
              <View style={{ flexDirection: 'row', justifyContent: 'space-between', gap: 12 }}>
                <View style={{ flex: 1 }}>
                  <Text style={{ color: C.text, fontWeight: '800' }}>{j.kind}</Text>
                  <Text style={{ color: C.muted, fontSize: 12, marginTop: 4 }}>
                    job {j.id} · event {j.event_id} · attempts {j.attempts}/{j.max_attempts}
                  </Text>
                  {j.last_error ? (
                    <Text style={{ color: C.red || '#FF6B78', fontSize: 12, marginTop: 8 }}>{j.last_error}</Text>
                  ) : null}
                </View>
                <Badge state="failed" label="DLQ" />
              </View>
              <View style={{ flexDirection: 'row', gap: 10, marginTop: 14 }}>
                <Pressable
                  onPress={() => replay(j.id)}
                  style={{ backgroundColor: C.green, paddingHorizontal: 14, paddingVertical: 10, borderRadius: 10 }}
                >
                  <Text style={{ color: '#000', fontWeight: '800', fontSize: 12 }}>REPLAY</Text>
                </Pressable>
                <Pressable
                  onPress={() => resolve(j.id)}
                  style={{ borderWidth: 1, borderColor: C.line, paddingHorizontal: 14, paddingVertical: 10, borderRadius: 10 }}
                >
                  <Text style={{ color: C.text, fontWeight: '800', fontSize: 12 }}>RESOLVE</Text>
                </Pressable>
              </View>
            </Card>
          ))}
        </View>
      )}
    </ScrollView>
  );
}
