# Client libraries

Three small clients, each standard-library only, each with the same behaviour:

| Language | Where | Install |
|---|---|---|
| Go | `backend/pkg/revati` | `import "github.com/zyvorai/zyvor-revati/backend/pkg/revati"` |
| TypeScript / JavaScript (Node 22+) | `sdk/typescript` | copy `revati.mjs` (+ `revati.d.ts`), or `npm i ./sdk/typescript` |
| Python 3.10+ | `sdk/python` | `pip install ./sdk/python` |

They are not published to npm, PyPI or a Go proxy yet. They are hand-written against the stable core
of the API (`openapi.yaml` describes the whole surface), not generated, so each one is a single file
you can read in a few minutes.

```go
c := revati.New("https://revati.example", os.Getenv("REVATI_TOKEN"))   // an operator API key
res, err := c.Accept(ctx, revati.Event{Type: "irrigation.required", Severity: "high", Data: map[string]any{"zone": "A4"}})
```

```ts
const revati = new Revati('https://revati.example', process.env.REVATI_TOKEN);
const { event, created } = await revati.accept({ type: 'irrigation.required', severity: 'high', data: { zone: 'A4' } });
```

```python
revati = Revati("https://revati.example", token)
result = revati.accept({"type": "irrigation.required", "severity": "high", "data": {"zone": "A4"}})
```

## What they do for you

- **Safe retries.** `accept` retries network errors, `429` (honouring `Retry-After`) and `5xx`, with
  jittered backoff. The idempotency key is chosen **once per call** (random `sdk-…` if you gave none) and
  reused on every attempt, so a request that reached Revati but whose answer was lost cannot create a
  second event. `4xx` other than `429` is never retried; `422` carries the policy's `violations`.
- **Your own key deduplicates across calls.** A generated key only protects the retries of one call. If the
  same real-world occurrence can reach you twice (a sensor that re-sends), pass a stable
  `idempotency_key` derived from it.
- **`replay` is not retried.** A lost answer to a replay is ambiguous; look at the event, then decide.
- `event`, `events`, `ack` (`acknowledge`, `approve` or `reject`), and in Go `Tail` for the live stream.
- **`verifyWebhook` / `verify_webhook` / `revati.VerifyWebhook`** check the [Standard Webhooks](WEBHOOKS.md)
  signature of a message Revati sent you: raw body, five-minute tolerance, constant-time comparison,
  several signatures accepted.

## How they are tested

- Unit tests with fakes: retries, key reuse, `Retry-After`, error mapping, path encoding.
- One signature vector computed independently with `openssl` is asserted by all three implementations.
- `scripts/sdk-test.sh` starts a real Revati and drives all three SDKs against it: accept, the duplicate
  on a repeated key, read, ack, a refused replay, a rejected token, and a webhook message **really signed
  by the server** (captured by the Go test, verified by the TypeScript and Python SDKs as well). It runs in CI.

## API keys

Use an API key with the **operator** role for services (Settings → API keys). Keys cannot manage
webhooks or other keys, by design.

## Command line: `revatictl`

`revatictl` (shipped in the release tarballs) uses the Go client, so scripts get the same safe retries.

```sh
export REVATI_URL=https://revati.example REVATI_TOKEN=zrk_…          # an operator API key
revatictl accept --type irrigation.required --severity high --key plc7-2026-11-04T10:00 --data '{"zone":"A4"}'
revatictl get evt_…                       # event + timeline, notifications, actions, verifications
revatictl list --limit 20
revatictl ack evt_… --decision approve --note "checked on site"
revatictl replay evt_… --stage notify --reason "operator never got the page"
revatictl tail                            # live updates, one JSON line each
```

`--data` takes a JSON object, `@file`, or `-` for standard input. Output is JSON, so it pipes into `jq`.
Exit codes: `0` ok, `1` the server refused (a `422` also prints the policy's violations), `2` bad usage.
