// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package webhook

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)

func TestSignMatchesStandardWebhooksVector(t *testing.T) {
	// Expected value computed independently with:
	//   printf 'msg_1.1700000000.{"a":1}' | openssl dgst -sha256 -mac HMAC -macopt key:0123456789abcdef0123456789abcdef -binary | base64
	secret := "whsec_MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY="
	got, err := Sign(secret, "msg_1", time.Unix(1700000000, 0), []byte(`{"a":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if got != "v1,rkwp5YuvdrMkcu0ZhuMsXoTg44mHAr1Q0+FFgFpXsjY=" {
		t.Fatalf("signature differs from the independently computed HMAC: %q", got)
	}
	if again, _ := Sign(secret, "msg_1", time.Unix(1700000000, 0), []byte(`{"a":1}`)); again != got {
		t.Fatal("signing is not deterministic")
	}
	for name, other := range map[string]string{
		"id":   mustSign(t, secret, "msg_2", time.Unix(1700000000, 0), `{"a":1}`),
		"time": mustSign(t, secret, "msg_1", time.Unix(1700000001, 0), `{"a":1}`),
		"body": mustSign(t, secret, "msg_1", time.Unix(1700000000, 0), `{"a":2}`),
		"key":  mustSign(t, "whsec_"+"QUJDREVGR0hJSktMTU5PUFFSU1RVVldYWVowMTIzNDU=", "msg_1", time.Unix(1700000000, 0), `{"a":1}`),
	} {
		if other == got {
			t.Errorf("changing the %s did not change the signature", name)
		}
	}
}

func mustSign(t *testing.T, secret, id string, ts time.Time, body string) string {
	t.Helper()
	s, err := Sign(secret, id, ts, []byte(body))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestVerify(t *testing.T) {
	secret, _ := NewSecret()
	body := []byte(`{"type":"event.accepted"}`)
	sig := mustSign(t, secret, "msg_1", now, string(body))
	h := func(id string, ts time.Time, sigs string) http.Header {
		x := http.Header{}
		x.Set("webhook-id", id)
		x.Set("webhook-timestamp", strconv.FormatInt(ts.Unix(), 10))
		x.Set("webhook-signature", sigs)
		return x
	}
	if err := Verify(secret, h("msg_1", now, sig), body, now); err != nil {
		t.Fatalf("valid rejected: %v", err)
	}
	// Rotation: several signatures, one good.
	if err := Verify(secret, h("msg_1", now, "v1,AAAA "+sig), body, now); err != nil {
		t.Fatalf("multi-signature rejected: %v", err)
	}
	if Verify(secret, h("msg_1", now, sig), []byte(`{"type":"tampered"}`), now) == nil {
		t.Fatal("tampered body accepted")
	}
	if Verify(secret, h("msg_1", now, sig), body, now.Add(Tolerance+time.Second)) == nil {
		t.Fatal("stale timestamp accepted (replay)")
	}
	if Verify(secret, h("msg_1", now, sig), body, now.Add(-Tolerance-time.Second)) == nil {
		t.Fatal("future timestamp accepted")
	}
	if Verify(secret, http.Header{}, body, now) == nil {
		t.Fatal("missing headers accepted")
	}
	other, _ := NewSecret()
	if Verify(other, h("msg_1", now, sig), body, now) == nil {
		t.Fatal("wrong secret accepted")
	}
}

func TestMatches(t *testing.T) {
	cases := []struct {
		pat   []string
		topic string
		want  bool
	}{
		{[]string{"*"}, "event.accepted", true},
		{[]string{"event.accepted"}, "event.accepted", true},
		{[]string{"event.accepted"}, "event.failed", false},
		{[]string{"verification.*"}, "verification.failed", true},
		{[]string{"verification.*"}, "action.failed", false},
		{[]string{"event.*", "action.failed"}, "action.failed", true},
		{nil, "event.accepted", false},
	}
	for _, c := range cases {
		if got := Matches(c.pat, c.topic); got != c.want {
			t.Errorf("Matches(%v,%q)=%v", c.pat, c.topic, got)
		}
	}
}

func TestValidatePatterns(t *testing.T) {
	for _, ok := range [][]string{{"*"}, {"event.*"}, {"verification.verified", "action.failed"}} {
		if err := ValidatePatterns(ok); err != nil {
			t.Errorf("%v: %v", ok, err)
		}
	}
	for _, bad := range [][]string{nil, {}, {"nope.*"}, {"event.nonexistent"}, {"["}} {
		if ValidatePatterns(bad) == nil {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"https://hooks.example.com/revati", "http://10.0.0.5:9000/x", "http://localhost:8080/h"} {
		if err := ValidateURL(ok); err != nil {
			t.Errorf("%s: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "ftp://x/y", "javascript:alert(1)", "https://user:pw@x.example/h", "/relative", "https://"} {
		if ValidateURL(bad) == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestSendSignsAndClassifies(t *testing.T) {
	secret, _ := NewSecret()
	var gotHdr http.Header
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHdr = r.Header.Clone()
		gotBody, _ = io.ReadAll(r.Body)
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(204)
		case "/redirect":
			http.Redirect(w, r, "/ok", 302)
		default:
			w.WriteHeader(500)
			_, _ = w.Write([]byte("boom"))
		}
	}))
	defer srv.Close()
	c := NewClient(2 * time.Second)
	body := []byte(`{"x":1}`)

	res, err := Send(context.Background(), c, srv.URL+"/ok", secret, "msg_9", time.Now(), body)
	if err != nil || res.Status != 204 {
		t.Fatalf("ok: %v %+v", err, res)
	}
	if verr := Verify(secret, gotHdr, gotBody, time.Now()); verr != nil {
		t.Fatalf("receiver could not verify what we sent: %v", verr)
	}
	if res, err = Send(context.Background(), c, srv.URL+"/fail", secret, "m", time.Now(), body); err == nil || res.Status != 500 || res.Body != "boom" {
		t.Fatalf("500 must be an error carrying the response: %v %+v", err, res)
	}
	if _, err = Send(context.Background(), c, srv.URL+"/redirect", secret, "m", time.Now(), body); err == nil {
		t.Fatal("a redirect must not be followed or treated as success")
	}
}

func TestClientRefusesLinkLocal(t *testing.T) {
	c := NewClient(2 * time.Second)
	secret, _ := NewSecret()
	// The cloud metadata address. Nothing listens, but it must be refused before connecting.
	_, err := Send(context.Background(), c, "http://169.254.169.254/latest/meta-data/", secret, "m", time.Now(), []byte("{}"))
	if err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Fatalf("link-local target was not refused: %v", err)
	}
}
