// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

// Chapter screens (Dashboard/Onboarding/Event Detail web variants) show a
// cinematic scroll-story on first visit each browser session, then jump
// straight to the live console on repeat visits so operators aren't forced
// through the same chapters every time they open the app.

import { useEffect } from 'react';

const PREFIX = 'relay-chapters-seen:';

export function hasSeenChapters(key) {
  if (typeof window === 'undefined') return false;
  try {
    return window.sessionStorage.getItem(PREFIX + key) === 'true';
  } catch {
    return false;
  }
}

export function markChaptersSeen(key) {
  if (typeof window === 'undefined') return;
  try {
    window.sessionStorage.setItem(PREFIX + key, 'true');
  } catch {
    // sessionStorage unavailable (private mode, etc.) — chapters just replay each visit.
  }
}

// On repeat visits within a session, jump straight past the story chapters to
// the live console; first visit of the session gets the full scroll story.
export function useChapterAutoSkip(key, consoleId) {
  useEffect(() => {
    if (hasSeenChapters(key)) {
      document.getElementById(consoleId)?.scrollIntoView({ block: 'start' });
    } else {
      markChaptersSeen(key);
    }
  }, [key, consoleId]);
}
