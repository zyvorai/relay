// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build live

package revati

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Live contract test against a running Revati. scripts/sdk-test.sh starts one and sets:
//
//	REVATI_URL            base URL
//	REVATI_TOKEN          an operator API key
//	REVATI_ADMIN_TOKEN    a signed-in admin token (webhooks are not manageable with an API key)
//	REVATI_CAPTURE_DIR    where to leave a real signed delivery for the TypeScript and Python SDKs to verify
func TestLive(t *testing.T) {
	url, tok, admin, capture := os.Getenv("REVATI_URL"), os.Getenv("REVATI_TOKEN"), os.Getenv("REVATI_ADMIN_TOKEN"), os.Getenv("REVATI_CAPTURE_DIR")
	if url == "" || tok == "" || admin == "" || capture == "" {
		t.Skip("REVATI_URL / REVATI_TOKEN / REVATI_ADMIN_TOKEN / REVATI_CAPTURE_DIR not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	c := New(url, tok)

	key := fmt.Sprintf("go-live-%d", time.Now().UnixNano())
	res, err := c.Accept(ctx, Event{Type: "sdk.live", Severity: "info", IdempotencyKey: key, Data: map[string]any{"from": "go"}})
	if err != nil || !res.Created || res.Event.ID == "" {
		t.Fatalf("accept: %v %+v", err, res)
	}
	again, err := c.Accept(ctx, Event{Type: "sdk.live", Severity: "info", IdempotencyKey: key})
	if err != nil || again.Created || !again.Duplicate || again.Event.ID != res.Event.ID {
		t.Fatalf("second accept must be a duplicate of the first: %v %+v", err, again)
	}
	d, err := c.Event(ctx, res.Event.ID)
	if err != nil || d.Event.Type != "sdk.live" || len(d.Timeline) == 0 {
		t.Fatalf("event: %v %+v", err, d)
	}
	evs, err := c.Events(ctx, 50)
	found := false
	for _, e := range evs {
		found = found || e.ID == res.Event.ID
	}
	if err != nil || !found {
		t.Fatalf("events: %v found=%v", err, found)
	}
	if err := c.Ack(ctx, res.Event.ID, "acknowledge", "sdk live"); err != nil {
		t.Fatalf("ack: %v", err)
	}

	var ae *APIError
	if _, err := c.Replay(ctx, res.Event.ID, "notify", ""); !errors.As(err, &ae) || !ae.IsConflict() {
		t.Fatalf("replay without a reason must be a 409, got %v", err)
	}
	if _, err := c.Accept(ctx, Event{Type: "sdk.live", Severity: "info", IdempotencyKey: "", Data: map[string]any{}}); err != nil {
		t.Fatalf("generated-key accept: %v", err)
	}
	if _, err := New(url, "not-a-token").Accept(ctx, Event{Type: "x"}); !errors.As(err, &ae) || ae.Status != 401 {
		t.Fatalf("bad token must be 401, got %v", err)
	}

	// Real webhook round trip: Revati signs, this process receives and verifies.
	type msg struct {
		hdr  http.Header
		body []byte
	}
	got := make(chan msg, 8)
	recv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		got <- msg{r.Header.Clone(), b}
		w.WriteHeader(200)
	}))
	defer recv.Close()
	reqBody, _ := json.Marshal(map[string]any{"name": "sdk-live", "url": recv.URL, "events": []string{"webhook.test", "event.accepted"}})
	req, _ := http.NewRequestWithContext(ctx, "POST", url+"/v1/webhooks", bytes.NewReader(reqBody))
	req.Header.Set("Authorization", "Bearer "+admin)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var hook struct{ ID, Secret string }
	_ = json.NewDecoder(resp.Body).Decode(&hook)
	resp.Body.Close()
	if resp.StatusCode != 201 || hook.Secret == "" {
		t.Fatalf("create webhook: %d", resp.StatusCode)
	}
	treq, _ := http.NewRequestWithContext(ctx, "POST", url+"/v1/webhooks/"+hook.ID+"/test", nil)
	treq.Header.Set("Authorization", "Bearer "+admin)
	tresp, err := http.DefaultClient.Do(treq)
	if err != nil || tresp.StatusCode != 202 {
		t.Fatalf("test webhook: %v %v", err, tresp)
	}
	tresp.Body.Close()

	select {
	case m := <-got:
		if err := VerifyWebhook(hook.Secret, m.hdr, m.body); err != nil {
			t.Fatalf("a message really signed by the server did not verify: %v", err)
		}
		_ = os.WriteFile(filepath.Join(capture, "secret"), []byte(hook.Secret), 0o600)
		_ = os.WriteFile(filepath.Join(capture, "body"), m.body, 0o600)
		hdr, _ := json.Marshal(map[string]string{
			"webhook-id": m.hdr.Get("webhook-id"), "webhook-timestamp": m.hdr.Get("webhook-timestamp"), "webhook-signature": m.hdr.Get("webhook-signature"),
		})
		_ = os.WriteFile(filepath.Join(capture, "headers.json"), hdr, 0o600)
	case <-time.After(30 * time.Second):
		t.Fatal("no webhook delivery within 30s")
	}
}
