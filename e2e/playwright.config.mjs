// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
//
// Browser e2e for the operator console. The revati (with the console embedded)
// is started by scripts/e2e-ui.sh; this config only points at it.
//
// Browser: no download — uses an installed Chrome. CHROME_PATH wins (the CI
// runner sets it); otherwise the stable "chrome" channel is used.
import { defineConfig } from '@playwright/test';

const port = process.env.E2E_UI_PORT || '18756';

export default defineConfig({
  testDir: './tests',
  // Tests share one seeded revati and read each other's data; keep them ordered.
  fullyParallel: false,
  workers: 1,
  retries: process.env.CI ? 1 : 0,
  timeout: 45_000,
  expect: { timeout: 10_000 },
  reporter: process.env.CI ? [['list'], ['html', { open: 'never' }]] : 'list',
  use: {
    baseURL: `http://127.0.0.1:${port}`,
    viewport: { width: 1440, height: 900 },
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    launchOptions: process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : undefined,
    channel: process.env.CHROME_PATH ? undefined : 'chrome',
  },
});
