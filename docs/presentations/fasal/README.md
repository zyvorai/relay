# Fasal presentation PDFs

Colorful landscape decks for fasal.co sessions.

| File | Use |
|------|-----|
| [Zyvor-Relay-Fasal-Demo-Explained.pdf](Zyvor-Relay-Fasal-Demo-Explained.pdf) | **Non-tech guide** — what Relay does, how we simulate, talk track |
| [Zyvor-Relay-Fasal-Demo-Technical.pdf](Zyvor-Relay-Fasal-Demo-Technical.pdf) | **Technical architecture** — ports, wire contract, state machine, SQL, redeploy |
| [Zyvor-for-Fasal-Edge-Stack.pdf](Zyvor-for-Fasal-Edge-Stack.pdf) | Opening: k3s edge + Relay stack |
| [Zyvor-Relay-Fasal-Control-Loop.pdf](Zyvor-Relay-Fasal-Control-Loop.pdf) | Deep dive: Accept→Verify + policies |
| [DEMO_RUNBOOK.md](DEMO_RUNBOOK.md) | How to run the live lab |
| [Zyvor-Relay-Fasal-E2E-Demo.odt](Zyvor-Relay-Fasal-E2E-Demo.odt) | OpenDocument brief |

Also see product architecture: [../relay/Zyvor-Relay-Architecture.pdf](../relay/Zyvor-Relay-Architecture.pdf)

Sources: `demo-explained.html`, `demo-technical.html`, `edge-stack.html`, `control-loop.html`

Rebuild:

```bash
make fasal-pdfs
# or
node scripts/build-fasal-pdfs.mjs
```
