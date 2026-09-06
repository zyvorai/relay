// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React, { useMemo } from 'react';
import { DashboardConsole } from './DashboardScreen.js';
import { StoreChapterShell, scrollToChapter } from '../components/StoreChapterShell';
import { useChapterAutoSkip } from '../utils/chapterSession';
import { useApp } from '../state/AppContext';
import { DARK } from '../theme';
import { ControlLoopRings, dashboardRingsFromData } from '../components/dashboard/ControlLoopRings';
import { integrityScore } from '../utils/reliability.mjs';

const CONSOLE_ID = 'dashboard-console';

export function DashboardScreen() {
  useChapterAutoSkip('dashboard', CONSOLE_ID);
  const { dashboard: d } = useApp();
  const score = d ? integrityScore(d) : null;
  const rings = useMemo(() => (d ? dashboardRingsFromData(d, DARK).filter((r) => r.id !== 'queue') : []), [d]);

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
          visual: rings.length ? <ControlLoopRings C={DARK} rings={rings} score={score} /> : null,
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
