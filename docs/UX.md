# UX design system

The React Native console is designed as an enterprise reliability command center rather than an admin CRUD app.

## Information hierarchy

- **Overview:** control-loop integrity, accepted events, ACK backlog, verified actions, DLQ and provider health.
- **Events:** filterable ledger with a five-stage Accept → Notify → Ack → Act → Verify progress rail.
- **Event detail:** operator controls, delivery attempts, action intents, evidence and forensic timeline.
- **Policies:** buyer-readable reliability contracts that show match rules, ACK window, escalation channels, approval and verification.
- **Providers:** makes GCP/notification dependencies explicit and replaceable.
- **Simulator:** PoV-ready failure scenarios for provider failure and verification failure.

## Visual language

Dark near-black surfaces, restrained borders and one luminous reliability green keep attention on state. Amber means operator attention; red means a broken contract or DLQ; blue is in-progress infrastructure state. The layout becomes a sidebar command center on tablet/desktop and a bottom-navigation app on phones.
