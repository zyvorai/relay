// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

import React from 'react';
import { View } from 'react-native';
import { S } from '../theme';
import { eventStoreCardProps, StoreCard } from './StoreCard';
import { FlowProgress } from './FlowProgress';

/** Event list card with control-loop stepper. */
export function EventCard({ event, onPress, style }) {
  const props = eventStoreCardProps(event);
  return (
    <View style={style}>
      <StoreCard {...props} onPress={onPress} />
      <View style={{ marginTop: S[3], paddingHorizontal: 2 }}>
        <FlowProgress state={event.state} compact />
      </View>
    </View>
  );
}
