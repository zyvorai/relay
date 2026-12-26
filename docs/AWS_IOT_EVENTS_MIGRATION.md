# Migrating from AWS IoT Events

AWS IoT Events reached end of support on **20 May 2026** (no new customers since 20 May 2025; the console and resources are no longer accessible). `revatictl import aws-iot-events` reads a detector model or alarm model and produces the Revati policies that carry its notifications over, plus a plain account of what it could not.

It is a translation, not a clone, because the two systems work differently:

| AWS IoT Events | Revati |
|---|---|
| Evaluates conditions (`$input.Sensor.temp > 80`) inside the service | **Does not evaluate conditions.** Your sender emits an event when its own condition is true |
| Keeps a state machine, variables and timers per device | Event-driven; no per-device state |
| Runs actions (Lambda, MQTT, SNS, ...) automatically | Asks a person to approve first by default, and watches the outcome |
| No acknowledgement, no verification, no rollback (alarm models can have an acknowledge flow) | Acknowledgement, verification and rollback are built in |

## Use it

1. Get the model as JSON. Any of these work: the `detectorModelDefinition` from `aws iotevents describe-detector-model`, a `CreateDetectorModel` request body, an alarm model, or a CloudFormation template converted to JSON (`yq -o=json template.yaml`). Both camelCase (API/CLI) and PascalCase (CloudFormation) keys are accepted.
2. Run it. This only **reads** the file and prints a report; nothing is written or sent:

```bash
revatictl import aws-iot-events tank-monitor.json
revatictl import aws-iot-events tank-monitor.json --out ./migration     # policies.json, samples.ndjson, report.md
```

3. Read the report. Then, when you are happy:

```bash
REVATI_TOKEN=<an admin login token or admin API key> \
  revatictl import aws-iot-events tank-monitor.json --apply --url https://revati.example
```

Options: `--channel` (notification channel for what AWS sent through SNS/SQS/Lambda, default `webhook`), `--severities` (default `critical,high`), `--ack-timeout`, `--json`.

## What you get

For every event or transition in the model that **notifies something** (SNS, SQS, Lambda, IoT topic publish, IoT Events input), one policy:

- Event type `<model>.<state>.<event>` (lower-case, dotted). **Your sender must emit this type** when the condition is true. The policy is `PUT /v1/policies/aws-<model>-<state>-<event>`.
- The original condition, state and next state are kept in the description and labels (`aws_condition`, `aws_state`, ...).
- A **payload schema** from the `$input.<Input>.<attribute>` references in the condition, typed from what each is compared with, so events missing those attributes are refused. One input gives flat attributes; several give one nested object per input so names cannot collide.
- Severities guessed from names (`Alarm`, `Fault` → critical/high; `Warning` → high/medium; a recovery such as `Recovered` or a transition back to `Normal` → info), otherwise `--severities`. AWS detector models have no severity, so check them.
- A **sample event** per policy in `samples.ndjson`, valid against its own schema.

Alarm models become one policy each, with acknowledgement required if `acknowledgeFlow` is enabled, `sms`/`email` channels where recipients were configured, and a schema requiring the input property.

### Safe by default

Anything AWS did **automatically** (a Lambda or an MQTT publish) becomes a policy with `approval: single`, a 10-minute verification deadline, acknowledgement required, and a sample event whose `recommended_action` carries an obvious placeholder (`REPLACE-WITH-ACTION-TARGET`). That is deliberate: an imported automation should not start acting on its own in a new system. You then set the real action target and command, add verification probes and a rollback (see [VERIFICATION.md](VERIFICATION.md), [ROLLBACK.md](ROLLBACK.md)), and decide whether a low-risk event can move to `approval: auto` ([APPROVALS.md](APPROVALS.md)).

## What does not carry over (and the report says so)

- **Conditions are not evaluated.** Every policy is listed with the condition your sender now owns.
- **Variables and timers** (`setVariable`, `setTimer`, `clearTimer`, `resetTimer`, `$variable.x`, `timeout()`): Revati has none. Use the event's own data, and a policy's acknowledgement timeout and escalation steps for timing.
- **Data sinks** (DynamoDB, Firehose, IoT SiteWise): Revati is not a data store. Keep those writes in your pipeline; events can be exported (`GET /v1/events/export`).
- Per-device state, `evaluationMethod` and `key` semantics, and alarm `alarmCapabilities`.
- SNS topics and Lambda functions are **not called**: Revati notifies through its own providers. The targets are recorded in the policy description so you can see what each one did.

## How far to trust it

The importer is conservative: where it is unsure it puts the item under "needs your review" or "not translated" instead of guessing, and the same input always gives byte-identical output so you can review it as a diff. It was built against the documented IoT Events detector and alarm model shapes (including their CloudFormation form) and tested on models covering notifications, actions, timers, variables, data sinks, several inputs and alarm rules. AWS removed its own API reference when the service ended, so it has **not** been run against a large corpus of real customer models: expect to meet constructs it reports as untranslated, and run it on a copy of your model first.
