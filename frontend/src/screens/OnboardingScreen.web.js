// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

import React from 'react';
import { OnboardingConsole } from './OnboardingScreen.js';
import { StoreChapterShell, scrollToChapter } from '../components/StoreChapterShell';
import { useChapterAutoSkip } from '../utils/chapterSession';
import { ControlLoopRings, idleRings } from '../components/dashboard/ControlLoopRings';
import { DARK } from '../theme';

const CONSOLE_ID = 'onboarding-console';

export function OnboardingScreen() {
  useChapterAutoSkip('onboarding', CONSOLE_ID);

  return (
    <StoreChapterShell
      localNav={[
        { id: 'onboarding-story', label: 'How it works' },
        { id: CONSOLE_ID, label: 'Set up' },
      ]}
      heroKicker="Onboarding"
      heroTitle="Set up in two steps."
      heroTagline="A reliability contract and one sample event — that's all Relay needs to start proving your control loop."
      heroCta={
        <button type="button" className="chapter-cta-primary" onClick={() => scrollToChapter('onboarding-story')}>
          See how it works
        </button>
      }
      chapters={[
        {
          id: 'onboarding-story',
          tone: 'ink',
          kicker: 'How it works',
          title: 'A policy, and a scenario.',
          tagline:
            'A policy is the reliability contract that governs your events — escalation rules, ack timeouts, action targets. A scenario is a sample event you can replay from the Simulator to exercise that contract end to end.',
          visual: <ControlLoopRings C={DARK} rings={idleRings(DARK)} score={null} />,
          spec: [
            { label: 'Step 1', value: 'Reliability policy' },
            { label: 'Step 2', value: 'Sample scenario' },
          ],
          cta: (
            <button type="button" className="chapter-cta-primary" onClick={() => scrollToChapter(CONSOLE_ID)}>
              Start setup
            </button>
          ),
        },
      ]}
      consoleId={CONSOLE_ID}
    >
      <OnboardingConsole />
    </StoreChapterShell>
  );
}
