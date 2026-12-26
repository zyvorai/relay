// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// A minimal Node ESM loader hook that strips JSX from this project's own
// source files so `node --test` (no bundler, no Jest) can import them
// directly — e.g. state/AppContext.js, which contains
// `<AppContext.Provider>`. Reuses @babel/core + @babel/plugin-transform-
// react-jsx, both already present transitively (via Expo/Metro's own
// Babel pipeline) — no new dependency beyond react-test-renderer itself.
// Classic runtime (default), matching this codebase's `import React` +
// JSX style everywhere.
import { transformSync } from '@babel/core';
import jsxPlugin from '@babel/plugin-transform-react-jsx';

// This project's source uses Metro-style extensionless relative imports
// (`from '../api/client'`), which Metro resolves but Node's native ESM
// resolver does not. Retry with an explicit `.js` before giving up.
export async function resolve(specifier, context, nextResolve) {
  try {
    return await nextResolve(specifier, context);
  } catch (err) {
    if (err.code === 'ERR_MODULE_NOT_FOUND' && (specifier.startsWith('./') || specifier.startsWith('../'))) {
      return nextResolve(specifier + '.js', context);
    }
    throw err;
  }
}

export async function load(url, context, nextLoad) {
  if (url.endsWith('.js') && url.includes('/frontend/src/')) {
    const result = await nextLoad(url, context);
    const code = result.source.toString();
    const out = transformSync(code, {
      filename: url,
      babelrc: false,
      configFile: false,
      sourceType: 'module',
      plugins: [jsxPlugin],
    });
    return { ...result, source: out.code, format: 'module' };
  }
  return nextLoad(url, context);
}
