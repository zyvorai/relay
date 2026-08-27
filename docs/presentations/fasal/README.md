# Fasal presentation PDFs

Colorful landscape decks for fasal.co sessions (teal/coral deck theme — **not** the operator console palette; see [UX.md](../../UX.md) for console colors).

| File | Use |
|------|-----|
| [Zyvor-Relay-Fasal-E2E-Demo.odt](Zyvor-Relay-Fasal-E2E-Demo.odt) | **OpenDocument brief** — what we show Fasal (lab, talk track, SQL, CTA) |
| [FASAL_E2E_DEMO.md](FASAL_E2E_DEMO.md) | Same content as markdown source |
| [DEMO_RUNBOOK.md](DEMO_RUNBOOK.md) | Live lab operator one-pager |
| [Zyvor-for-Fasal-Edge-Stack.pdf](Zyvor-for-Fasal-Edge-Stack.pdf) | Opening: k3s edge + Relay stack |
| [Zyvor-Relay-Fasal-Control-Loop.pdf](Zyvor-Relay-Fasal-Control-Loop.pdf) | Deep dive: Accept→Verify + policies |

Sources: `edge-stack.html`, `control-loop.html`

Rebuild:

```bash
make fasal-pdfs
# or
node scripts/build-fasal-pdfs.mjs
```
