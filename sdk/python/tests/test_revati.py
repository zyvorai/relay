# Copyright 2026 Zyvor AI Labs
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
import io
import json
import os
import sys
import unittest
import urllib.error
from email.message import Message

sys.path.insert(0, os.path.join(os.path.dirname(__file__), ".."))
from zyvor_revati import Revati, RevatiError, verify_webhook  # noqa: E402


class Resp:
    def __init__(self, body):
        self._b = json.dumps(body).encode()

    def read(self):
        return self._b

    def __enter__(self):
        return self

    def __exit__(self, *a):
        return False


def http_error(code, body=None, retry_after=None):
    h = Message()
    if retry_after:
        h["Retry-After"] = str(retry_after)
    return urllib.error.HTTPError("http://x", code, "err", h, io.BytesIO(json.dumps(body or {}).encode()))


class FakeOpener:
    """Plays back a list of results; an Exception instance is raised, anything else is returned."""

    def __init__(self, *script):
        self.script = list(script)
        self.requests = []

    def open(self, req, timeout=None):
        self.requests.append(req)
        r = self.script.pop(0)
        if isinstance(r, Exception):
            raise r
        return Resp(r)


def revati(op, **kw):
    sleeps = []
    return Revati("http://x/", "tok", opener=op, sleep=sleeps.append, **kw), sleeps


class AcceptTests(unittest.TestCase):
    def test_one_generated_key_reused_across_retries(self):
        ok = {"event": {"id": "evt_1"}, "created": True, "duplicate": False}
        op = FakeOpener(http_error(503), http_error(503), ok)
        r, sleeps = revati(op)
        out = r.accept({"type": "x", "severity": "high"})
        self.assertEqual(out, {"event": {"id": "evt_1"}, "created": True, "duplicate": False})
        keys = [json.loads(q.data)["idempotency_key"] for q in op.requests]
        self.assertEqual(len(keys), 3)
        self.assertTrue(keys[0].startswith("sdk-") and len(keys[0]) == 28)
        self.assertEqual(len(set(keys)), 1)
        self.assertEqual(len(sleeps), 2)
        self.assertEqual(op.requests[0].get_header("Authorization"), "Bearer tok")

    def test_caller_key_kept_and_duplicate_reported(self):
        op = FakeOpener({"event": {"id": "e"}, "created": False, "duplicate": True})
        out = revati(op)[0].accept({"type": "x", "idempotency_key": "mine"})
        self.assertEqual(json.loads(op.requests[0].data)["idempotency_key"], "mine")
        self.assertFalse(out["created"])
        self.assertTrue(out["duplicate"])

    def test_client_error_not_retried(self):
        op = FakeOpener(http_error(422, {"error": "payload does not match", "violations": ["zone"]}))
        with self.assertRaises(RevatiError) as cm:
            revati(op)[0].accept({"type": "x"})
        self.assertEqual(cm.exception.status, 422)
        self.assertEqual(cm.exception.body["violations"], ["zone"])
        self.assertEqual(len(op.requests), 1)

    def test_429_honours_retry_after_then_gives_up(self):
        op = FakeOpener(*[http_error(429, retry_after=7) for _ in range(3)])
        r, sleeps = revati(op, retries=2)
        with self.assertRaises(RevatiError) as cm:
            r.accept({"type": "x"})
        self.assertEqual(cm.exception.status, 429)
        self.assertEqual(sleeps, [7.0, 7.0])
        self.assertEqual(len(op.requests), 3)

    def test_network_failure_retried(self):
        op = FakeOpener(urllib.error.URLError("refused"), {"event": {"id": "e"}, "created": True})
        self.assertEqual(revati(op)[0].accept({"type": "x"})["event"]["id"], "e")

    def test_type_required(self):
        with self.assertRaises(ValueError):
            revati(FakeOpener())[0].accept({})

    def test_replay_not_retried(self):
        op = FakeOpener(http_error(503))
        with self.assertRaises(RevatiError):
            revati(op)[0].replay("e", "notify", "why")
        self.assertEqual(len(op.requests), 1)

    def test_paths_are_encoded(self):
        op = FakeOpener({}, {"items": []}, {})
        r = revati(op)[0]
        r.event("a b")
        r.events(5)
        r.ack("e/1", "approve", "ok")
        urls = [(q.get_method(), q.full_url) for q in op.requests]
        self.assertEqual(urls, [("GET", "http://x/v1/events/a%20b"), ("GET", "http://x/v1/events?limit=5"), ("POST", "http://x/v1/events/e%2F1/ack")])


SECRET = "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
HEADERS = {"webhook-id": "msg_1", "webhook-timestamp": "1700000000",
           "webhook-signature": "v1,rkwp5YuvdrMkcu0ZhuMsXoTg44mHAr1Q0+FFgFpXsjY="}


class VerifyTests(unittest.TestCase):
    """The vector was computed independently with openssl (see backend/internal/webhook tests)."""

    def test_valid(self):
        self.assertTrue(verify_webhook(SECRET, HEADERS, b'{"a":1}', now=1700000000))
        self.assertTrue(verify_webhook(SECRET, HEADERS, '{"a":1}', now=1700000000))
        multi = dict(HEADERS, **{"webhook-signature": "v1,AAAA " + HEADERS["webhook-signature"]})
        self.assertTrue(verify_webhook(SECRET, multi, b'{"a":1}', now=1700000100))
        upper = {k.title(): v for k, v in HEADERS.items()}
        self.assertTrue(verify_webhook(SECRET, upper, b'{"a":1}', now=1700000000))

    def test_rejections(self):
        for kw, msg in [
            (dict(body=b'{"a":2}', now=1700000000), "no matching"),
            (dict(body=b'{"a":1}', now=1700000301), "tolerance"),
            (dict(body=b'{"a":1}', now=1699999699), "tolerance"),
        ]:
            with self.assertRaisesRegex(ValueError, msg):
                verify_webhook(SECRET, HEADERS, kw["body"], now=kw["now"])
        with self.assertRaisesRegex(ValueError, "missing"):
            verify_webhook(SECRET, {}, b"{}")
        with self.assertRaisesRegex(ValueError, "no matching"):
            verify_webhook("whsec_QUJD", HEADERS, b'{"a":1}', now=1700000000)
        with self.assertRaisesRegex(ValueError, "malformed"):
            verify_webhook("whsec_!!!", HEADERS, b'{"a":1}', now=1700000000)


if __name__ == "__main__":
    unittest.main()
