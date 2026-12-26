// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Persists an explicit light/dark choice across reloads. Web-only (same
// localStorage-guarded pattern as sessionStorage.js) — until the user picks
// one, AppContext falls back to the hardcoded light default (see
// initialThemeMode in state/AppContext.js).
const KEY = 'revati_theme_v2';

export function loadStoredTheme() {
  try {
    if (typeof localStorage === 'undefined') return null;
    const v = localStorage.getItem(KEY);
    return v === 'light' || v === 'dark' ? v : null;
  } catch {
    return null;
  }
}

export function saveStoredTheme(mode) {
  try {
    if (typeof localStorage === 'undefined') return;
    localStorage.setItem(KEY, mode);
  } catch {
    // private mode / storage disabled — falls back to the light default next load
  }
}
