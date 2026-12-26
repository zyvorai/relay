#!/usr/bin/env python3
# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Lab notify catcher — SMS webhook + FCM/Google-token stub for Revati test envs.

  GET  /healthz
  GET  /token                         → {"access_token":"lab-token"}
  POST /v1/projects/{id}/messages:send → FCM-shaped success
  POST /sms                           → SMS webhook (any 2xx)
  GET  /inbox                         → recent captures (JSON)
"""
from __future__ import annotations

import json
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import urlparse

ADDR = ("0.0.0.0", 18084)
LOCK = threading.Lock()
INBOX: list[dict] = []
MAX = 200


def record(kind: str, path: str, body: bytes, headers: dict) -> None:
    entry = {
        "ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
        "kind": kind,
        "path": path,
        "headers": {k: v for k, v in headers.items() if k.lower() in ("content-type", "authorization", "idempotency-key")},
        "body": body.decode("utf-8", "replace")[:4096],
    }
    with LOCK:
        INBOX.insert(0, entry)
        del INBOX[MAX:]


class Handler(BaseHTTPRequestHandler):
    def log_message(self, fmt: str, *args) -> None:  # quieter
        pass

    def _json(self, code: int, obj: dict) -> None:
        raw = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(raw)))
        self.end_headers()
        self.wfile.write(raw)

    def do_GET(self) -> None:
        path = urlparse(self.path).path
        if path in ("/healthz", "/"):
            self._json(200, {"status": "ok", "product": "lab-notify-catcher", "inbox": len(INBOX)})
            return
        if path == "/token" or path.endswith("/token"):
            # Shape matches GCE metadata token response used by notify.TokenSource.
            self._json(200, {"access_token": "lab-fcm-token", "expires_in": 3600, "token_type": "Bearer"})
            return
        if path == "/inbox":
            with LOCK:
                items = list(INBOX)
            self._json(200, {"items": items, "count": len(items)})
            return
        self._json(404, {"error": "not found"})

    def do_POST(self) -> None:
        path = urlparse(self.path).path
        length = int(self.headers.get("Content-Length") or 0)
        body = self.rfile.read(length) if length else b""
        if path.startswith("/v1/projects/") and path.endswith("/messages:send"):
            record("fcm", path, body, dict(self.headers))
            proj = path.split("/")[3] if len(path.split("/")) > 3 else "lab"
            self._json(200, {"name": f"projects/{proj}/messages/lab-{int(time.time())}"})
            return
        if path in ("/sms", "/v1/sms", "/webhook/sms"):
            record("sms", path, body, dict(self.headers))
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("X-Message-ID", f"sms-lab-{int(time.time())}")
            self.end_headers()
            self.wfile.write(b'{"ok":true}')
            return
        record("other", path, body, dict(self.headers))
        self._json(200, {"ok": True})


if __name__ == "__main__":
    httpd = ThreadingHTTPServer(ADDR, Handler)
    print(f"lab-notify-catcher listening on {ADDR[0]}:{ADDR[1]}", flush=True)
    httpd.serve_forever()
