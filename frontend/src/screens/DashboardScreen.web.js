// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { DashboardConsole } from './DashboardScreen.js';
import { StoreChapterShell, scrollToChapter } from '../components/StoreChapterShell';
import { useChapterAutoSkip } from '../utils/chapterSession';

const CONSOLE_ID = 'dashboard-console';

export function DashboardScreen() {
  useChapterAutoSkip('dashboard', CONSOLE_ID);

  return (
    <StoreChapterShell
      localNav={[
        { id: 'dashboard-loop', label: 'Control loop' },
        { id: CONSOLE_ID, label: 'Console' },
      ]}
      heroKicker="Overview"
      heroTitle="Reliability you can prove."
      heroTagline="Every event tracked from acceptance through verification — durable, idempotent, verified."
      heroCta={
        <button
          type="button"
          className="chapter-cta-primary"
          onClick={() => scrollToChapter('dashboard-loop')}
        >
          See the control loop
        </button>
      }
      chapters={[
        {
          id: 'dashboard-loop',
          tone: 'ink',
          kicker: 'The control loop',
          title: 'Accept. Notify. Acknowledge. Act. Verify.',
          tagline: 'Every event moves through the same reliability contract, end to end, with evidence at each step.',
          spec: [
            { label: 'Accept', value: 'Durable intake' },
            { label: 'Notify', value: 'Provider delivery' },
            { label: 'Ack', value: 'Operator confirms' },
            { label: 'Act', value: 'Safe execution' },
            { label: 'Verify', value: 'Closed-loop proof' },
          ],
          cta: (
            <button type="button" className="chapter-cta-primary" onClick={() => scrollToChapter(CONSOLE_ID)}>
              Open the console
            </button>
          ),
        },
      ]}
      consoleId={CONSOLE_ID}
    >
      <DashboardConsole />
    </StoreChapterShell>
  );
}
