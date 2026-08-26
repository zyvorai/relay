# Fasal presentation PDFs

Colorful landscape decks for fasal.co sessions (teal/coral deck theme — **not** the operator console palette; see [UX.md](../../UX.md) for console colors).

| File | Use |
|------|-----|
| [Zyvor-for-Fasal-Edge-Stack.pdf](Zyvor-for-Fasal-Edge-Stack.pdf) | Opening: k3s edge + Relay stack |
| [Zyvor-Relay-Fasal-Control-Loop.pdf](Zyvor-Relay-Fasal-Control-Loop.pdf) | Deep dive: Accept→Verify + policies |

Sources: `edge-stack.html`, `control-loop.html`

Rebuild:

```bash
make fasal-pdfs
# or
node scripts/build-fasal-pdfs.mjs
```
