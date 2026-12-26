# Source license headers

All **source files** in this repository carry Zyvor Production Licence v2.0 SPDX metadata at the top of the file.

← [Docs index](README.md)

---

## Required header

```text
Copyright 2026 Zyvor AI Labs
SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
```

| File type | Prefix |
|-----------|--------|
| `.go` | `//` |
| `.sh`, `.py`, `.mjs`, `Dockerfile` | `#` or `//` for `.mjs` |
| `.html` | `<!-- … -->` |

---

## Scope

| Included | Excluded |
|----------|----------|
| `backend/`, `agentops/`, `examples/`, `frontend/` sources | Markdown under `docs/` |
| Scripts under `scripts/` | `node_modules/`, `.chrome-ui-deps/` |
| Presentation decks | Generated webui embed build artifacts (gitignored) |

Some older scripts list SPDX before Copyright — both orders are acceptable.

Full license: [LICENSE](../LICENSE).
