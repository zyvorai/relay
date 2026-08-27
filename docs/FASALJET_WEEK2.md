# FasalJet Week-2 — live credentials integration

**Customer-owned credentials.** This repo ships the adapter; Fasal supplies API base URL + key.

## Modes

| `FASALJET_MODE` | Behavior |
|-----------------|----------|
| `stub` (default) | Local record + telemetry — PoV / staging without credentials |
| `live` | Proxy Relay Action Gateway calls to `FASALJET_API_BASE_URL` |

## Env

```bash
export FASALJET_MODE=live
export FASALJET_API_BASE_URL=https://api.customer-fasal.example
export FASALJET_API_KEY='…'                    # or full "Bearer …"
export FASALJET_API_KEY_HEADER=Authorization   # optional
# Optional path overrides:
# FASALJET_PATH_IRRIGATION_START=/v1/irrigation/start
# FASALJET_PATH_FERTIGATION_START=/v1/fertigation/start
# FASALJET_PATH_DEFAULT=/v1/commands

export FASALJET_STUB_ADDR=:8091
cd examples/fasaljet-adapter && go run .
```

Point Relay:

```bash
export RELAY_ACTION_TARGETS=farm-controller=http://127.0.0.1:8091/v1/actions
export RELAY_VERIFY_PROBE_URL=https://telemetry.customer.example/zones/A4
# or event data.verification_probe
```

## Contract preserved

- `POST /v1/actions` + `Idempotency-Key` (local store before/after live call)  
- 2xx only when FasalJet accepts or idempotent replay  
- Relay code unchanged — swap stub → live via env  

## Checklist before claiming production Act

- [ ] Live mode smoke: irrigation.start against staging FasalJet  
- [ ] Duplicate Idempotency-Key does not re-actuate  
- [ ] Verify probe reads real soil/flow/valve telemetry  
- [ ] `scripts/check-prod-config.sh` passes (incl. probe URL + OIDC)  
- [ ] Full customer path: [CUSTOMER_DEPLOY.md](CUSTOMER_DEPLOY.md) · [FASAL_PILOT_WEEKS.md](FASAL_PILOT_WEEKS.md) Week 2  

Related: [ACTION_GATEWAY_CONTRACT.md](ACTION_GATEWAY_CONTRACT.md) · [examples/fasaljet-adapter](../examples/fasaljet-adapter)
