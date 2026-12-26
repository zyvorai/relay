# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Zyvor Revati client. Standard library only (Python 3.10+).

    from zyvor_revati import Revati
    revati = Revati("https://revati.example", token)
    result = revati.accept({"type": "irrigation.required", "severity": "high", "data": {"zone": "A4"}})

accept() retries transient failures with the SAME idempotency key, so a request whose answer was
lost cannot create a second event.
"""
from __future__ import annotations

import base64
import binascii
import hashlib
import hmac
import json
import os
import random
import time
import urllib.error
import urllib.parse
import urllib.request
from typing import Any, Callable, Mapping, Optional, Union

__all__ = ["Revati", "RevatiError", "verify_webhook"]


class RevatiError(Exception):
    def __init__(self, status: int, message: str, body: Optional[dict] = None, retry_after: float = 0.0):
        super().__init__(f"revati: {status} {message}")
        self.status = status
        self.message = message
        self.body = body or {}
        self.retry_after = retry_after


def _backoff(attempt: int) -> float:
    d = min(0.2 * 2 ** min(attempt - 1, 5), 5.0)
    return d / 2 + random.random() * d / 2


class Revati:
    def __init__(self, base_url: str, token: str = "", *, retries: int = 3, timeout: float = 30.0,
                 sleep: Callable[[float], None] = time.sleep, opener: Any = None):
        self.base_url = base_url.rstrip("/")
        self.token = token
        self.retries = retries
        self.timeout = timeout
        self._sleep = sleep
        self._open = opener.open if opener else urllib.request.urlopen

    def _once(self, method: str, path: str, body: Any) -> dict:
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(self.base_url + path, data=data, method=method)
        req.add_header("Accept", "application/json")
        if data is not None:
            req.add_header("Content-Type", "application/json")
        if self.token:
            req.add_header("Authorization", "Bearer " + self.token)
        try:
            with self._open(req, timeout=self.timeout) as resp:
                raw = resp.read()
        except urllib.error.HTTPError as e:
            raw = e.read()
            try:
                parsed = json.loads(raw) if raw else {}
            except ValueError:
                parsed = {}
            try:
                ra = float(e.headers.get("Retry-After", "0"))
            except (TypeError, ValueError):
                ra = 0.0
            raise RevatiError(e.code, parsed.get("error") or e.reason or "error", parsed, ra) from None
        return json.loads(raw) if raw else {}

    def _request(self, method: str, path: str, body: Any = None, retry: bool = True) -> dict:
        attempts = 1 + (self.retries if retry else 0)
        last: Optional[BaseException] = None
        for i in range(attempts):
            if i:
                ra = last.retry_after if isinstance(last, RevatiError) else 0.0
                self._sleep(min(ra, 30.0) if ra > 0 else _backoff(i))
            try:
                return self._once(method, path, body)
            except RevatiError as e:
                if e.status != 429 and e.status < 500:
                    raise
                last = e
            except (urllib.error.URLError, TimeoutError, ConnectionError, OSError) as e:
                last = e
        assert last is not None
        raise last

    def accept(self, event: Mapping[str, Any]) -> dict:
        """Submit an event. Returns {"event", "created", "duplicate"}."""
        if not event.get("type"):
            raise ValueError("revati: event type is required")
        body = dict(event)
        if not body.get("idempotency_key"):
            body["idempotency_key"] = "sdk-" + binascii.hexlify(os.urandom(12)).decode()
        out = self._request("POST", "/v1/events", body)
        return {"event": out.get("event"), "created": bool(out.get("created")), "duplicate": bool(out.get("duplicate"))}

    def event(self, event_id: str) -> dict:
        return self._request("GET", "/v1/events/" + urllib.parse.quote(event_id, safe=""))

    def events(self, limit: int = 100) -> list:
        return self._request("GET", f"/v1/events?limit={int(limit)}").get("items", [])

    def ack(self, event_id: str, decision: str = "acknowledge", note: str = "") -> dict:
        return self._request("POST", f"/v1/events/{urllib.parse.quote(event_id, safe='')}/ack", {"decision": decision, "note": note})

    def replay(self, event_id: str, stage: str, reason: str) -> dict:
        """stage: "notify" or "restart". Not retried: a lost answer would be ambiguous."""
        return self._request("POST", f"/v1/events/{urllib.parse.quote(event_id, safe='')}/replay",
                             {"stage": stage, "reason": reason}, retry=False)


def verify_webhook(secret: str, headers: Mapping[str, str], body: Union[bytes, str],
                   now: Optional[float] = None, tolerance: int = 300) -> bool:
    """Verify a webhook Revati sent you (Standard Webhooks). Pass the RAW body. Raises ValueError."""
    h = {k.lower(): v for k, v in headers.items()}
    wid, ts, sigs = h.get("webhook-id"), h.get("webhook-timestamp"), h.get("webhook-signature")
    if not (wid and ts and sigs):
        raise ValueError("missing webhook headers")
    if not ts.isdigit():
        raise ValueError("bad webhook-timestamp")
    if abs((time.time() if now is None else now) - int(ts)) > tolerance:
        raise ValueError("webhook timestamp outside tolerance")
    try:
        key = base64.b64decode(secret.removeprefix("whsec_"), validate=True)
    except (binascii.Error, ValueError):
        raise ValueError("malformed webhook secret") from None
    if not key:
        raise ValueError("malformed webhook secret")
    raw = body.encode() if isinstance(body, str) else body
    mac = hmac.new(key, f"{wid}.{ts}.".encode() + raw, hashlib.sha256).digest()
    want = "v1," + base64.b64encode(mac).decode()
    if any(hmac.compare_digest(s, want) for s in sigs.split()):
        return True
    raise ValueError("no matching signature")
