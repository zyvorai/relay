// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { Text, View } from 'react-native';
import { FONT } from '../theme';
import { useApp } from '../state/AppContext';
import { progressForState } from '../utils/reliability.mjs';

const steps = ['Accept', 'Notify', 'Ack', 'Act', 'Verify'];

export function FlowProgress({ state, compact = false, C: colorOverride }) {
  const { C: contextC } = useApp();
  const C = colorOverride || contextC;
  const p = progressForState(state);
  const failed = state === 'failed';
  const verified = state === 'verified';
  // Rolled back (or rolling back) is neither success nor plain failure: show it in amber.
  const rolledBack = state === 'compensating' || state === 'compensated';
  const activeColor = failed ? C.red : verified ? C.green : rolledBack ? C.amber : C.accent;
  const activeSoft = failed ? C.red + '33' : verified ? C.greenSoft : rolledBack ? C.amber + '33' : C.accent + '33';

  return (
    <View style={{ flexDirection: 'row', alignItems: 'center', width: '100%', gap: 4 }}>
      {steps.map((s, i) => {
        const active = i < p;
        const current = i === p - 1;
        return (
          <React.Fragment key={s}>
            <View style={{ alignItems: 'center', minWidth: compact ? 24 : 44 }}>
              <View
                style={{
                  width: compact ? 8 : 10,
                  height: compact ? 8 : 10,
                  borderRadius: 10,
                  backgroundColor: active ? activeColor : C.line,
                  borderWidth: current ? 2 : 0,
                  borderColor: current ? activeSoft : 'transparent',
                }}
              />
              {compact ? null : (
                <Text
                  style={{
                    color: active ? C.text : C.muted2,
                    fontSize: 10,
                    fontWeight: '600',
                    marginTop: 6,
                    fontFamily: FONT.body,
                  }}
                >
                  {s}
                </Text>
              )}
            </View>
            {i < steps.length - 1 ? (
              <View style={{ flex: 1, height: 2, backgroundColor: i < p - 1 ? activeColor : C.line, borderRadius: 1 }} />
            ) : null}
          </React.Fragment>
        );
      })}
    </View>
  );
}
