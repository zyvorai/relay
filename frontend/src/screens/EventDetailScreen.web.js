// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { View } from 'react-native';
import { useApp } from '../state/AppContext';
import { Empty } from '../components/UI';
import { FlowProgress } from '../components/FlowProgress';
import { EventDetailConsole } from './EventDetailScreen.js';
import { StoreChapterShell, scrollToChapter } from '../components/StoreChapterShell';
import { useChapterAutoSkip } from '../utils/chapterSession';
import { DARK } from '../theme';

const CONSOLE_ID = 'event-detail-console';

export function EventDetailScreen() {
  const { selectedEvent: x } = useApp();

  // No event selected yet — nothing to chapter, just show the plain empty state.
  if (!x) {
    return (
      <View style={{ padding: 28 }}>
        <Empty title="No event selected" body="Open an event from the ledger or run a simulator scenario." />
      </View>
    );
  }

  return <EventDetailChapters event={x.event} />;
}

function EventDetailChapters({ event: e }) {
  useChapterAutoSkip('event-detail', CONSOLE_ID);

  return (
    <StoreChapterShell
      localNav={[
        { id: 'event-detail-story', label: 'The control loop' },
        { id: CONSOLE_ID, label: 'Details' },
      ]}
      heroKicker="Event"
      heroTitle={e.type}
      heroTagline={e.source}
      heroCta={
        <button type="button" className="chapter-cta-primary" onClick={() => scrollToChapter('event-detail-story')}>
          See the control loop
        </button>
      }
      chapters={[
        {
          id: 'event-detail-story',
          tone: 'ink',
          kicker: 'The control loop',
          title: 'Accept. Notify. Acknowledge. Act. Verify.',
          tagline: `This event is tracked through every stage of the reliability contract — currently ${e.state}.`,
          visual: <FlowProgress state={e.state} C={DARK} />,
          spec: [
            { label: 'Accept', value: 'Durable intake' },
            { label: 'Notify', value: 'Provider delivery' },
            { label: 'Ack', value: 'Operator confirms' },
            { label: 'Act', value: 'Safe execution' },
            { label: 'Verify', value: 'Closed-loop proof' },
          ],
          cta: (
            <button type="button" className="chapter-cta-primary" onClick={() => scrollToChapter(CONSOLE_ID)}>
              Open the details
            </button>
          ),
        },
      ]}
      consoleId={CONSOLE_ID}
    >
      <EventDetailConsole />
    </StoreChapterShell>
  );
}
