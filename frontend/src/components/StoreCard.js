// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { Platform, Pressable, ScrollView, Text, View } from 'react-native';
import { FONT, MOTION, R, S, SHADOW } from '../theme';
import { useApp } from '../state/AppContext';
import { ago, humanState } from '../utils/reliability.mjs';

/** Apple Store category rail — quick nav pills on Overview. */
export function StoreCategoryRail({ items }) {
  const { C, screen, setScreen } = useApp();
  return (
    <View
      className={Platform.OS === 'web' ? 'store-category-rail' : undefined}
      style={{ flexDirection: 'row', flexWrap: 'wrap', gap: 8, marginBottom: S[4] }}
    >
      {items.map((item) => {
        const active = screen === item.id;
        return (
          <Pressable
            key={item.id}
            onPress={() => setScreen(item.id)}
            className={Platform.OS === 'web' && active ? 'store-category-pill store-category-pill-active' : Platform.OS === 'web' ? 'store-category-pill' : undefined}
            style={({ pressed, hovered }) => ({
              paddingHorizontal: 14,
              paddingVertical: 8,
              borderRadius: 980,
              borderWidth: 1,
              borderColor: active ? C.accent : C.hairline,
              backgroundColor: active ? C.accentTint : hovered ? C.panel2 : C.panel,
              opacity: pressed ? 0.85 : 1,
              ...MOTION.fast,
            })}
          >
            <Text style={{ color: active ? C.accent : C.text, fontSize: 13, fontWeight: '600', fontFamily: FONT.body }}>
              {item.label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

export function StoreCard({ eyebrow, eyebrowColor, title, tagline, meta, onPress, style, width, children }) {
  const { C } = useApp();
  const body = (
    <View
      style={[
        {
          ...(width != null ? { width } : { alignSelf: 'stretch' }),
          backgroundColor: C.panel,
          borderRadius: R.card,
          padding: S[4] + 4,
          borderWidth: 1,
          borderColor: C.hairline,
          ...SHADOW.card,
        },
        style,
      ]}
    >
      {eyebrow ? (
        <Text
          style={{
            color: eyebrowColor || C.accent,
            fontSize: 11,
            fontWeight: '600',
            letterSpacing: 0.5,
            textTransform: 'uppercase',
            marginBottom: 4,
          }}
        >
          {eyebrow}
        </Text>
      ) : null}
      <Text style={{ color: C.text, fontSize: 18, fontWeight: '600', letterSpacing: -0.3, fontFamily: FONT.display }} numberOfLines={2}>
        {title}
      </Text>
      {tagline ? (
        <Text style={{ color: C.muted, fontSize: 14, lineHeight: 20, marginTop: 4 }} numberOfLines={3}>
          {tagline}
        </Text>
      ) : null}
      {meta ? <Text style={{ color: C.muted2, fontSize: 13, marginTop: 10 }} numberOfLines={2}>{meta}</Text> : null}
      {children ? <View style={{ marginTop: S[3] }}>{children}</View> : null}
    </View>
  );
  if (!onPress) return body;
  return (
    <Pressable onPress={onPress} style={({ pressed }) => ({ opacity: pressed ? 0.85 : 1, ...MOTION.fast })}>
      {body}
    </Pressable>
  );
}

/** Horizontal scroll row — Apple Store “The latest.” carousel. */
export function StoreCarousel({ children, style }) {
  return (
    <ScrollView
      horizontal
      showsHorizontalScrollIndicator={false}
      className={Platform.OS === 'web' ? 'store-carousel' : undefined}
      contentContainerStyle={{ flexDirection: 'row', gap: S[4], paddingBottom: S[2], paddingRight: S[4] }}
      style={[{ marginHorizontal: -4 }, style]}
    >
      {children}
    </ScrollView>
  );
}

const STATE_EYEBROW = {
  verified: 'VERIFIED',
  failed: 'FAILED',
  escalated: 'ESCALATED',
  awaiting_ack: 'AWAITING ACK',
  notifying: 'NOTIFYING',
  acknowledged: 'ACKNOWLEDGED',
  action_pending: 'ACTION PENDING',
  action_executed: 'ACTION RUN',
  verifying: 'VERIFYING',
  accepted: 'ACCEPTED',
};

export function eventStoreCardProps(event) {
  const eyebrow = STATE_EYEBROW[event.state] || humanState(event.state).toUpperCase();
  const severity = event.severity ? String(event.severity).toUpperCase() : null;
  const meta = [severity, ago(event.updated_at || event.accepted_at)].filter(Boolean).join(' · ');
  return {
    eyebrow,
    title: event.type || 'Event',
    tagline: event.source || event.correlation_id || 'No source',
    meta,
  };
}

/** Recent event as a Store product card. */
export function EventStoreCard({ event, onPress, width = 280 }) {
  const props = eventStoreCardProps(event);
  return <StoreCard {...props} onPress={onPress} width={width} />;
}

export function policyStoreCardProps(policy) {
  const match = [...(policy.event_types || []), ...(policy.severities || [])].slice(0, 4);
  return {
    eyebrow: policy.enabled ? 'ENABLED' : 'DISABLED',
    eyebrowColor: policy.enabled ? undefined : '#ff3b30',
    title: policy.name || policy.id,
    tagline: policy.description || 'Reliability contract',
    meta: match.length ? match.join(' · ') : 'No match rules',
  };
}

export function PolicyStoreCard({ policy, children, style }) {
  return (
    <StoreCard {...policyStoreCardProps(policy)} style={[{ minHeight: 200 }, style]}>
      {children}
    </StoreCard>
  );
}

export function dlqStoreCardProps(job) {
  return {
    eyebrow: 'FAILED',
    eyebrowColor: '#ff3b30',
    title: job.kind || 'Job',
    tagline: job.last_error || 'Dead-lettered — replay or resolve',
    meta: `attempts ${job.attempts}/${job.max_attempts} · event ${job.event_id}`,
  };
}

export function DLQStoreCard({ job, children, style }) {
  return <StoreCard {...dlqStoreCardProps(job)} style={style}>{children}</StoreCard>;
}

export function scenarioStoreCardProps(scenario) {
  const tag = (scenario.tag || scenario.type || 'SCENARIO').toUpperCase();
  return {
    eyebrow: scenario.enabled ? tag : `${tag} · OFF`,
    title: scenario.label || scenario.id,
    tagline: scenario.description || scenario.type,
    meta: scenario.type,
  };
}

export function ScenarioStoreCard({ scenario, children, style }) {
  return (
    <StoreCard {...scenarioStoreCardProps(scenario)} style={[{ minHeight: 210, opacity: scenario.enabled ? 1 : 0.55 }, style]}>
      {children}
    </StoreCard>
  );
}

export function StoreCardSkeleton({ width = 280 }) {
  const { C } = useApp();
  return (
    <View
      style={{
        width,
        height: 140,
        borderRadius: R.card,
        backgroundColor: C.panel2,
        borderWidth: 1,
        borderColor: C.hairline,
      }}
    />
  );
}
