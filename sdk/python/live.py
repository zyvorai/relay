# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Live contract check against a running Revati; run by scripts/sdk-test.sh."""
import json
import os
import sys
import time

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from zyvor_revati import Revati, RevatiError, verify_webhook  # noqa: E402

url, token, cap = os.environ["REVATI_URL"], os.environ["REVATI_TOKEN"], os.environ["REVATI_CAPTURE_DIR"]
r = Revati(url, token)
key = f"py-live-{time.time_ns()}"

first = r.accept({"type": "sdk.live", "severity": "info", "idempotency_key": key, "data": {"from": "py"}})
assert first["created"] is True, first
again = r.accept({"type": "sdk.live", "severity": "info", "idempotency_key": key})
assert again["created"] is False and again["duplicate"] is True and again["event"]["id"] == first["event"]["id"], again

assert r.event(first["event"]["id"])["event"]["type"] == "sdk.live"
assert any(e["id"] == first["event"]["id"] for e in r.events(50))
r.ack(first["event"]["id"], "acknowledge", "py live")

try:
    r.replay(first["event"]["id"], "notify", "")
    raise SystemExit("replay without a reason should have been refused")
except RevatiError as e:
    assert e.status == 409, e
try:
    Revati(url, "bad").accept({"type": "x"})
    raise SystemExit("a bad token should have been refused")
except RevatiError as e:
    assert e.status == 401, e

secret = open(f"{cap}/secret").read()
headers = json.load(open(f"{cap}/headers.json"))
assert verify_webhook(secret, headers, open(f"{cap}/body", "rb").read()) is True
print("python sdk live: ok")
