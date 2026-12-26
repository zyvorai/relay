# AI agents and Revati (MCP)

Revati can sit between an AI agent and the physical world. The agent proposes; Revati notifies a person,
waits for approval, runs the action through the Action Gateway with an idempotency key, and verifies
the outcome with evidence. The agent can watch all of it. It can never approve or run anything itself.

## Set it up

1. Create an API key with the **Agent** role (Settings → API keys).
2. Register `revati-mcp` (in the release tarball) with your agent as a stdio MCP server:

```json
{ "mcpServers": { "revati": {
    "command": "revati-mcp",
    "env": { "REVATI_URL": "https://revati.example", "REVATI_TOKEN": "zrk_…", "REVATI_MCP_NAME": "planner" } } } }
```

## What the agent can do

| Tool | Does |
|---|---|
| `accept_event` | Propose an event, optionally with a `recommended_action {target, command, payload}`. Safe to retry with the same `idempotency_key`. |
| `get_event_status` | State, who approved, actions and whether they were verified, the latest timeline. |
| `list_pending_approvals` | Events with a recommended action still waiting for a person. Read-only. |
| `list_events` | Recent events, optionally one state. |
| resource `revati://events/{id}` | One event with its full history. |

There is no tool to acknowledge, approve, execute, replay, verify or change configuration. A test asserts
the tool list so one cannot be added by accident.

## Why an agent cannot talk its way past the gate

The limits are enforced by Revati, not by the MCP server, so an agent that bypasses `revati-mcp` and calls
the API with its key hits the same walls:

- The **agent** role has only `read events`, `read policies` and `propose events`. Acknowledging,
  approving, running an action, verifying, replaying, and all configuration return `403`. (The older
  `events:write` permission, which an operator has, also lets you run an action by hand on a
  single-approval policy; agents do not have it.)
- Events an agent proposes are tagged `origin=agent` and `proposed_by=key:<name>` by the server, from the
  authenticated role. A tag sent in the request body is discarded. The tag stays on restarts of the event.
- **Auto-approval never applies to an agent's event.** A policy with `approval: auto` normally runs
  low-risk actions without a person. An agent chooses the event type and the action, so for its events a
  person always decides; the timeline records `auto_skipped`.
- A caller cannot choose an event's `state`, `id`, `policy_id` or Forge link; the server resets them
  (previously a client could post an event already `verified`; that is fixed).
- Dual-approval, the target allow-list (`REVATI_ACTION_TARGETS`), payload schemas, idempotency and
  verification all apply unchanged.

## Prompt injection

Event text can come from outside (a sensor's name, an alert annotation, an email subject), so what the
agent reads back may contain instructions aimed at it. Every tool result that includes event content
carries a notice saying to treat it as data, listings omit action payloads, and the agent has no tool that
acts, so a successful injection can at worst cause a bad *proposal*, which a person still has to approve.
Keep the approval tier at `single` or `dual` for anything that matters.

## Not done

- No HTTP/SSE transport yet; it is stdio only (how local agents start MCP servers).
- No AI triage inside Revati (summaries or suggested policy changes). The `agentops/` prototype is still unwired.
- An agent can still fill the event list: it is rate limited like any client, but there is no per-key quota.

Proof: `scripts/mcp-test.sh` runs the real binaries (agent key → `revati-mcp` → Revati) and asserts that a
proposal does not run, that the agent key gets `403` on approve/acknowledge/run/replay, that it runs only
after a person approves, and that an auto-approval policy runs a person's event but not the agent's.
