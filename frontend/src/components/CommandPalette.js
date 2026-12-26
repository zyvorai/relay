// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React, { useEffect, useMemo, useRef, useState } from 'react';
import { useFocusTrap } from '../hooks/useFocusTrap';
import { Pressable, Text, TextInput, View } from 'react-native';
import { Feather } from '@expo/vector-icons';
import { MOTION, R, S, finishTone } from '../theme';
import { useApp } from '../state/AppContext';

const ITEM_TONE = {
  dashboard: 'blue',
  events: 'mistBlue',
  dlq: 'red',
  policies: 'deepBlue',
  providers: 'sage',
  simulator: 'lavender',
  onboarding: 'lavender',
  attention: 'amber',
  failed: 'red',
};

function matches(item, query) {
  if (!query) return true;
  const haystack = `${item.label} ${item.group ?? ''}`.toLowerCase();
  return haystack.includes(query.toLowerCase());
}

export function CommandPalette({ open, onClose, items, title = 'Jump to…' }) {
  const { C } = useApp();
  const [query, setQuery] = useState('');
  const [activeIndex, setActiveIndex] = useState(0);
  const [visible, setVisible] = useState(false);
  const inputRef = useRef(null);
  const panelRef = useRef(null);
  useFocusTrap(panelRef, open, { initialFocus: () => inputRef.current });

  const filtered = useMemo(() => items.filter((item) => matches(item, query)), [items, query]);

  const groups = useMemo(() => {
    const order = [];
    const byGroup = new Map();
    for (const item of filtered) {
      const group = item.group ?? '';
      if (!byGroup.has(group)) {
        byGroup.set(group, []);
        order.push(group);
      }
      byGroup.get(group).push(item);
    }
    return order.map((group) => ({ group, items: byGroup.get(group) }));
  }, [filtered]);

  useEffect(() => {
    if (open) {
      setQuery('');
      setActiveIndex(0);
      setVisible(true);
      requestAnimationFrame(() => inputRef.current?.focus?.());
    } else {
      const t = setTimeout(() => setVisible(false), 150);
      return () => clearTimeout(t);
    }
    return undefined;
  }, [open]);

  useEffect(() => {
    setActiveIndex(0);
  }, [query]);

  useEffect(() => {
    if (!open || typeof window === 'undefined') return undefined;
    function onKeyDown(e) {
      if (e.key === 'Escape') {
        e.preventDefault();
        onClose();
      } else if (e.key === 'ArrowDown') {
        e.preventDefault();
        setActiveIndex((i) => Math.min(i + 1, filtered.length - 1));
      } else if (e.key === 'ArrowUp') {
        e.preventDefault();
        setActiveIndex((i) => Math.max(i - 1, 0));
      } else if (e.key === 'Enter') {
        e.preventDefault();
        const item = filtered[activeIndex];
        if (item) {
          onClose();
          item.onSelect();
        }
      }
    }
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [open, filtered, activeIndex, onClose]);

  if (!visible) return null;

  let flatIndex = -1;

  return (
    <Pressable
      onPress={onClose}
      style={{
        position: 'fixed',
        top: 0,
        left: 0,
        right: 0,
        bottom: 0,
        zIndex: 100,
        backgroundColor: 'rgba(0,0,0,0.25)',
        backdropFilter: 'blur(4px)',
        WebkitBackdropFilter: 'blur(4px)',
        alignItems: 'center',
        paddingTop: '15vh',
        paddingHorizontal: S[4],
        opacity: open ? 1 : 0,
        ...MOTION.fast,
      }}
    >
      <Pressable
        ref={panelRef}
        onPress={(e) => e.stopPropagation?.()}
        accessibilityRole="dialog"
        accessibilityLabel={title}
        aria-modal="true"
        style={{
          width: '100%',
          maxWidth: 512,
          backgroundColor: C.panel,
          borderWidth: 1,
          borderColor: C.glassBorder,
          borderRadius: 20,
          overflow: 'hidden',
          ...MOTION.base,
        }}
      >
        <View
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            gap: S[2],
            borderBottomWidth: 1,
            borderColor: C.glassBorder,
            paddingHorizontal: S[4],
            paddingVertical: S[3],
          }}
        >
          <Feather name="search" size={16} color={C.muted} />
          <TextInput
            ref={inputRef}
            value={query}
            onChangeText={setQuery}
            accessibilityLabel={title}
            placeholder={title}
            placeholderTextColor={C.muted}
            style={{
              flex: 1,
              backgroundColor: 'transparent',
              color: C.text,
              fontSize: 15,
              outlineStyle: 'none',
            }}
          />
        </View>

        <View style={{ maxHeight: 320, overflow: 'scroll', paddingVertical: S[2] }}>
          {filtered.length === 0 ? (
            <Text style={{ color: C.muted, fontSize: 13, textAlign: 'center', paddingVertical: S[6] }}>No matches</Text>
          ) : (
            groups.map(({ group, items: groupItems }) => (
              <View key={group || 'ungrouped'}>
                {group ? (
                  <Text
                    style={{
                      paddingHorizontal: S[4],
                      paddingTop: S[2],
                      paddingBottom: S[1],
                      fontSize: 11,
                      fontWeight: '600',
                      letterSpacing: 0.5,
                      textTransform: 'uppercase',
                      color: C.muted,
                    }}
                  >
                    {group}
                  </Text>
                ) : null}
                {groupItems.map((item) => {
                  flatIndex += 1;
                  const isActive = flatIndex === activeIndex;
                  const tone = finishTone(C, ITEM_TONE[item.id] || 'blue');
                  return (
                    <Pressable
                      key={item.id}
                      accessibilityRole="button"
                      accessibilityLabel={item.label}
                      onPress={() => {
                        onClose();
                        item.onSelect();
                      }}
                      onHoverIn={() => setActiveIndex(flatIndex)}
                      style={{
                        flexDirection: 'row',
                        alignItems: 'center',
                        gap: S[2],
                        paddingHorizontal: S[4],
                        paddingVertical: S[2],
                        backgroundColor: isActive ? C.accentTint : 'transparent',
                        ...MOTION.fast,
                      }}
                    >
                      <View
                        style={{
                          width: 28,
                          height: 28,
                          borderRadius: R.sm,
                          backgroundColor: tone.bg,
                          alignItems: 'center',
                          justifyContent: 'center',
                          borderWidth: 1,
                          borderColor: tone.fg + '33',
                        }}
                      >
                        <Feather name="corner-down-right" size={14} color={tone.fg} />
                      </View>
                      <Text style={{ color: isActive ? C.accent : C.text, fontSize: 14, flex: 1 }}>{item.label}</Text>
                    </Pressable>
                  );
                })}
              </View>
            ))
          )}
        </View>
      </Pressable>
    </Pressable>
  );
}
