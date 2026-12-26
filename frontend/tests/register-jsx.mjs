// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
//
// Bootstrap: registers jsx-loader.mjs as an ESM loader hook. `--import`
// alone only pre-imports a module — it does not register loader hooks, so
// this indirection is required (see node:module's `register`).
import { register } from 'node:module';

register('./jsx-loader.mjs', import.meta.url);
