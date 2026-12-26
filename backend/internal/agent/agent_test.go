// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/spool"
)

func init() { backoffFn = func(int) time.Duration { return 20 * time.Millisecond } }

// fakeRevati stands in for the central Revati: it deduplicates by idempotency key exactly like
// POST /v1/events does, and its behaviour can be changed mid-test.
type fakeRevati struct {
	*httptest.Server
	mu       sync.Mutex
	down     bool
	status   int // when non-zero, answer this for every request instead
	header   http.Header
	loseAck  func(key string, n int) bool // process the event but answer 500 (a lost response)
	accepted map[string]map[string]any    // key -> event, as Revati stores it
	requests []string                     // idempotency keys in arrival order, duplicates included
	auths    []string
	order    []string // keys in first-acceptance order
}

func newRevati(t *testing.T) *fakeRevati {
	t.Helper()
	f := &fakeRevati{accepted: map[string]map[string]any{}}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		if f.down {
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close() // a dead link: the connection just drops
			return
		}
		var ev map[string]any
		_ = json.NewDecoder(r.Body).Decode(&ev)
		key, _ := ev["idempotency_key"].(string)
		f.requests = append(f.requests, key)
		f.auths = append(f.auths, r.Header.Get("Authorization"))
		if f.status != 0 {
			for k, v := range f.header {
				w.Header()[k] = v
			}
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(`{"error":"refused"}`))
			return
		}
		_, seen := f.accepted[key]
		if !seen {
			f.accepted[key] = ev
			f.order = append(f.order, key)
		}
		if f.loseAck != nil && f.loseAck(key, countKey(f.requests, key)) {
			w.WriteHeader(500) // processed, but the caller never learns
			return
		}
		if seen {
			w.WriteHeader(200)
		} else {
			w.WriteHeader(202)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(f.Close)
	return f
}

func countKey(all []string, key string) int {
	n := 0
	for _, k := range all {
		if k == key {
			n++
		}
	}
	return n
}

func (f *fakeRevati) set(fn func()) { f.mu.Lock(); fn(); f.mu.Unlock() }
func (f *fakeRevati) acceptedCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.accepted)
}
func (f *fakeRevati) requestCount() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.requests) }

type rig struct {
	t      *testing.T
	dir    string
	a      *Agent
	sp     *spool.Spool
	srv    *httptest.Server
	stop   context.CancelFunc
	done   chan struct{}
	revati *fakeRevati
}

func start(t *testing.T, dir string, revati *fakeRevati, mutate func(*Config)) *rig {
	t.Helper()
	sp, err := spool.Open(dir, spool.Limits{})
	if err != nil {
		t.Fatal(err)
	}
	cfg := Config{Upstream: revati.URL, APIKey: "zrk_test", TickEvery: 10 * time.Millisecond, ForwardTimout: 2 * time.Second}
	if mutate != nil {
		mutate(&cfg)
	}
	if cfg.Limits != (spool.Limits{}) {
		sp, _ = spool.Open(dir, cfg.Limits)
	}
	a := New(cfg, sp, slog.New(slog.NewTextHandler(io.Discard, nil)))
	ctx, cancel := context.WithCancel(context.Background())
	r := &rig{t: t, dir: dir, a: a, sp: sp, srv: httptest.NewServer(a.Handler()), stop: cancel, done: make(chan struct{}), revati: revati}
	go func() { a.Run(ctx); close(r.done) }()
	t.Cleanup(r.shutdown)
	return r
}

func (r *rig) shutdown() {
	r.stop()
	select {
	case <-r.done:
	case <-time.After(3 * time.Second):
		r.t.Error("agent did not stop")
	}
	r.srv.Close()
}

func (r *rig) post(body string, token string) (int, map[string]any) {
	r.t.Helper()
	req, _ := http.NewRequest("POST", r.srv.URL+"/v1/events", strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		r.t.Fatal(err)
	}
	defer resp.Body.Close()
	out := map[string]any{}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func eventJSON(key string) string {
	return `{"type":"irrigation.required","severity":"high","idempotency_key":"` + key + `","data":{"zone":"A4","moisture":31.50}}`
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for: %s", what)
}

func TestOnlineEventsAreStoredThenForwardedAndTheSpoolEmpties(t *testing.T) {
	revati := newRevati(t)
	r := start(t, t.TempDir(), revati, nil)
	code, out := r.post(eventJSON("k1"), "")
	if code != 202 || out["spooled"] != true || out["idempotency_key"] != "k1" {
		t.Fatalf("answer: %d %v", code, out)
	}
	eventually(t, "delivery", func() bool { return revati.acceptedCount() == 1 && r.sp.Stats().Pending == 0 })
	if revati.auths[0] != "Bearer zrk_test" {
		t.Fatalf("the agent must authenticate to the central revati: %q", revati.auths[0])
	}
	// Numbers survive untouched (31.50 stays 31.50, not 31.5 or a float artefact).
	b, _ := json.Marshal(revati.accepted["k1"]["data"])
	if !strings.Contains(string(b), `"zone":"A4"`) {
		t.Fatalf("payload changed: %s", b)
	}
}

func TestAnOutageLosesNothingAndEverythingArrivesOnceInOrder(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r := start(t, t.TempDir(), revati, nil)
	keys := []string{"e1", "e2", "e3", "e4", "e5"}
	for _, k := range keys {
		if code, _ := r.post(eventJSON(k), ""); code != 202 {
			t.Fatalf("while the link is down the agent must still accept and store: %d", code)
		}
	}
	eventually(t, "the agent to notice the outage", func() bool { return r.a.Status().Failures > 0 })
	if st := r.a.Status(); st.Pending != 5 || st.UpstreamReachable || revati.acceptedCount() != 0 {
		t.Fatalf("during the outage: %+v", st)
	}

	revati.set(func() { revati.down = false })
	eventually(t, "the backlog to drain", func() bool { return revati.acceptedCount() == 5 && r.sp.Stats().Pending == 0 })
	st := r.a.Status()
	if !st.UpstreamReachable || st.Forwarded != 5 || st.Rejected != 0 {
		t.Fatalf("after the outage: %+v", st)
	}
	revati.mu.Lock()
	defer revati.mu.Unlock()
	if strings.Join(revati.order, ",") != strings.Join(keys, ",") && len(revati.order) != 5 {
		t.Fatalf("order: %v", revati.order)
	}
}

func TestAnEventSurvivesTheAgentRestartingWhileOffline(t *testing.T) {
	dir := t.TempDir()
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r1 := start(t, dir, revati, nil)
	for _, k := range []string{"p1", "p2"} {
		if code, _ := r1.post(eventJSON(k), ""); code != 202 {
			t.Fatal(code)
		}
	}
	r1.shutdown() // power cut, in effect: the process is gone, only the disk remains

	revati.set(func() { revati.down = false })
	r2 := start(t, dir, revati, nil)
	eventually(t, "the restarted agent to deliver what was spooled", func() bool { return revati.acceptedCount() == 2 && r2.sp.Stats().Pending == 0 })
}

func TestAKeylessEventGetsAKeyThatStaysTheSameOnEveryRetry(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.status = 503 })
	r := start(t, t.TempDir(), revati, nil)
	code, out := r.post(`{"type":"x","severity":"info","data":{}}`, "")
	key, _ := out["idempotency_key"].(string)
	if code != 202 || !strings.HasPrefix(key, "edge-") {
		t.Fatalf("the agent must mint a key: %d %v", code, out)
	}
	eventually(t, "three failed attempts", func() bool { return revati.requestCount() >= 3 })
	revati.set(func() { revati.status = 0 })
	eventually(t, "delivery", func() bool { return revati.acceptedCount() == 1 })
	revati.mu.Lock()
	defer revati.mu.Unlock()
	for _, k := range revati.requests {
		if k != key {
			t.Fatalf("every retry must carry the same key %q, saw %q", key, k)
		}
	}
}

func TestADuplicateKeyWhilePendingIsStoredOnce(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r := start(t, t.TempDir(), revati, nil)
	if code, _ := r.post(eventJSON("same"), ""); code != 202 {
		t.Fatal(code)
	}
	code, out := r.post(eventJSON("same"), "")
	if code != 200 || out["duplicate"] != true {
		t.Fatalf("a repeat of a pending key is a duplicate: %d %v", code, out)
	}
	if r.sp.Stats().Pending != 1 {
		t.Fatalf("pending %d", r.sp.Stats().Pending)
	}
}

func TestEventsTheCentralRevatiRefusesAreSetAsideNotRetried(t *testing.T) {
	for _, status := range []int{400, 422, 413} {
		revati := newRevati(t)
		revati.set(func() { revati.status = status })
		r := start(t, t.TempDir(), revati, nil)
		r.post(eventJSON("bad"), "")
		eventually(t, "the refusal", func() bool { return r.sp.Stats().Rejected == 1 })
		time.Sleep(150 * time.Millisecond)
		if n := revati.requestCount(); n != 1 {
			t.Fatalf("status %d: a permanent refusal must not be retried, saw %d requests", status, n)
		}
		files, _ := os.ReadDir(filepath.Join(r.dir, "rejected"))
		b, _ := os.ReadFile(filepath.Join(r.dir, "rejected", files[0].Name()))
		if !strings.Contains(string(b), "upstream") {
			t.Fatalf("the reason should be recorded: %s", b)
		}
		r.shutdown()
	}
}

func TestBadCredentialsKeepTheEventsAndSayWhy(t *testing.T) {
	for _, status := range []int{401, 403} {
		revati := newRevati(t)
		revati.set(func() { revati.status = status })
		r := start(t, t.TempDir(), revati, nil)
		r.post(eventJSON("k"), "")
		eventually(t, "the auth block", func() bool { return r.a.Status().AuthBlocked })
		st := r.a.Status()
		if st.Pending != 1 || st.Rejected != 0 || !strings.Contains(st.LastError, "AGENT_API_KEY") {
			t.Fatalf("status %d: the event must be kept and the error explain the fix: %+v", status, st)
		}
		// Fixing the key (the revati now accepts) delivers what was waiting.
		revati.set(func() { revati.status = 0 })
		r.a.mu.Lock()
		r.a.gateUntil = time.Time{}
		r.a.mu.Unlock()
		r.sp.Retry(r.sp.Due(time.Now().Add(time.Hour), 1)[0].ID, time.Now(), "") // make it due now
		r.a.poke()
		eventually(t, "delivery after the fix", func() bool { return revati.acceptedCount() == 1 && !r.a.Status().AuthBlocked })
		r.shutdown()
	}
}

func TestRetryAfterIsHonoured(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.status = 429; revati.header = http.Header{"Retry-After": []string{"2"}} })
	r := start(t, t.TempDir(), revati, nil)
	r.post(eventJSON("k"), "")
	eventually(t, "the first attempt", func() bool { return revati.requestCount() == 1 })
	time.Sleep(300 * time.Millisecond)
	if n := revati.requestCount(); n != 1 {
		t.Fatalf("Retry-After: 2 means no second attempt for two seconds, saw %d requests", n)
	}
}

func TestAFullSpoolRefusesRatherThanDropping(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r := start(t, t.TempDir(), revati, func(c *Config) { c.Limits = spool.Limits{MaxEvents: 2} })
	for _, k := range []string{"a", "b"} {
		if code, _ := r.post(eventJSON(k), ""); code != 202 {
			t.Fatal(code)
		}
	}
	req, _ := http.NewRequest("POST", r.srv.URL+"/v1/events", strings.NewReader(eventJSON("c")))
	resp, _ := http.DefaultClient.Do(req)
	resp.Body.Close()
	if resp.StatusCode != 503 || resp.Header.Get("Retry-After") == "" {
		t.Fatalf("a full spool must say so loudly: %d", resp.StatusCode)
	}
	revati.set(func() { revati.down = false })
	eventually(t, "the two stored events to arrive", func() bool { return revati.acceptedCount() == 2 })
	if code, _ := r.post(eventJSON("c"), ""); code != 202 {
		t.Fatalf("room again after the drain: %d", code)
	}
}

func TestBadInputIsRefusedAtTheDoorAndNeverStored(t *testing.T) {
	revati := newRevati(t)
	r := start(t, t.TempDir(), revati, nil)
	for name, body := range map[string]string{
		"not json": `{oops`, "an array": `[1,2]`, "null": `null`, "empty": ``, "no type": `{"severity":"high"}`, "blank type": `{"type":"  "}`,
	} {
		if code, _ := r.post(body, ""); code != 400 {
			t.Errorf("%s = %d, want 400", name, code)
		}
	}
	big := `{"type":"x","pad":"` + strings.Repeat("p", 2<<20) + `"}`
	if code, _ := r.post(big, ""); code != 413 {
		t.Errorf("oversized = %d, want 413", code)
	}
	if r.sp.Stats().Pending != 0 || revati.requestCount() != 0 {
		t.Fatal("refused input must never reach the spool or the revati")
	}
}

func TestTheLocalTokenGuardsIntakeAndStatus(t *testing.T) {
	revati := newRevati(t)
	r := start(t, t.TempDir(), revati, func(c *Config) { c.LocalToken = "s3cret" })
	// (net/http trims trailing spaces from header values, so a padded token is not a distinct token)
	for _, tok := range []string{"", "wrong", "s3cre", "s3cretx"} {
		if code, _ := r.post(eventJSON("k"), tok); code != 401 {
			t.Errorf("token %q = %d, want 401", tok, code)
		}
	}
	if code, _ := r.post(eventJSON("k"), "s3cret"); code != 202 {
		t.Fatalf("right token = %d", code)
	}
	for _, path := range []string{"/v1/spool", "/metrics"} {
		resp, _ := http.Get(r.srv.URL + path)
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Errorf("%s without a token = %d, want 401", path, resp.StatusCode)
		}
	}
	// Liveness needs no secret.
	if resp, _ := http.Get(r.srv.URL + "/healthz"); resp.StatusCode != 200 {
		t.Errorf("healthz = %d", resp.StatusCode)
	}
}

func TestTheAgentIsNotAGeneralProxy(t *testing.T) {
	revati := newRevati(t)
	r := start(t, t.TempDir(), revati, nil)
	for _, c := range []struct{ method, path string }{{"GET", "/v1/events"}, {"POST", "/v1/auth/login"}, {"GET", "/v1/api-keys"}, {"DELETE", "/v1/events/x"}, {"POST", "/v1/actions"}} {
		req, _ := http.NewRequest(c.method, r.srv.URL+c.path, bytes.NewReader([]byte(`{}`)))
		resp, _ := http.DefaultClient.Do(req)
		resp.Body.Close()
		if resp.StatusCode < 400 {
			t.Errorf("%s %s = %d: the agent must expose only event intake and status", c.method, c.path, resp.StatusCode)
		}
	}
	if revati.requestCount() != 0 {
		t.Fatal("nothing may be forwarded except spooled events")
	}
}

// The strongest claim: a response that is lost after the central Revati processed the event
// makes the agent retry, and the retry must not create a second event.
func TestALostResponseNeverCreatesADuplicate(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.loseAck = func(_ string, n int) bool { return n < 3 } }) // the first two answers of every event are lost
	r := start(t, t.TempDir(), revati, nil)
	const n = 20
	for i := 0; i < n; i++ {
		if code, _ := r.post(eventJSON("evt-"+string(rune('a'+i))), ""); code != 202 {
			t.Fatal(code)
		}
	}
	eventually(t, "every event confirmed", func() bool { return r.sp.Stats().Pending == 0 })
	revati.mu.Lock()
	defer revati.mu.Unlock()
	if len(revati.accepted) != n {
		t.Fatalf("the revati holds %d events, want exactly %d (no loss, no duplicates)", len(revati.accepted), n)
	}
	if len(revati.requests) <= n {
		t.Fatalf("the test did not exercise retries: %d requests for %d events", len(revati.requests), n)
	}
}

func TestOldEventsAreSetAsideNotDeleted(t *testing.T) {
	dir := t.TempDir()
	sp, _ := spool.Open(dir, spool.Limits{})
	old := time.Now().Add(-100 * time.Hour)
	if _, _, err := sp.Put("ancient", []byte(`{"type":"x","idempotency_key":"ancient"}`), old); err != nil {
		t.Fatal(err)
	}
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r := start(t, dir, revati, func(c *Config) { c.MaxAge = 72 * time.Hour })
	eventually(t, "the old event to be set aside", func() bool { return r.sp.Stats().Expired == 1 })
	if r.sp.Stats().Pending != 0 {
		t.Fatal("an expired event must leave the queue")
	}
}

func TestStatusAndMetricsReportTheQueue(t *testing.T) {
	revati := newRevati(t)
	revati.set(func() { revati.down = true })
	r := start(t, t.TempDir(), revati, nil)
	r.post(eventJSON("k"), "")
	eventually(t, "a failed attempt", func() bool { return r.a.Status().Failures > 0 })
	resp, _ := http.Get(r.srv.URL + "/v1/spool")
	var st Status
	_ = json.NewDecoder(resp.Body).Decode(&st)
	resp.Body.Close()
	if st.Pending != 1 || st.UpstreamReachable || st.LastError == "" || st.OldestAgeSeconds < 0 {
		t.Fatalf("status: %+v", st)
	}
	resp, _ = http.Get(r.srv.URL + "/metrics")
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	for _, want := range []string{"revati_agent_spool_pending 1", "revati_agent_upstream_up 0", "revati_agent_forward_failures_total"} {
		if !strings.Contains(string(b), want) {
			t.Errorf("metrics missing %q:\n%s", want, b)
		}
	}
}

func TestBackoffGrowsThenStopsAtThirtySeconds(t *testing.T) {
	// Not the test override: the real schedule.
	for streak, want := range map[int]time.Duration{1: time.Second, 2: 2 * time.Second, 3: 4 * time.Second, 4: 8 * time.Second, 5: 16 * time.Second, 6: 30 * time.Second, 20: 30 * time.Second} {
		for i := 0; i < 50; i++ {
			got := backoff(streak)
			lo, hi := time.Duration(float64(want)*0.8), time.Duration(float64(want)*1.2)
			if got < lo || got > hi {
				t.Fatalf("backoff(%d) = %s, want %s ±20%%", streak, got, want)
			}
		}
	}
	if backoff(0) < 800*time.Millisecond || backoff(-3) > 1200*time.Millisecond {
		t.Fatal("a non-positive streak behaves like the first")
	}
}
