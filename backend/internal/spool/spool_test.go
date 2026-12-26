// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package spool

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 4, 12, 0, 0, 0, time.UTC)

func open(t *testing.T, dir string, l Limits) *Spool {
	t.Helper()
	s, err := Open(dir, l)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func put(t *testing.T, s *Spool, key string, at time.Time) Entry {
	t.Helper()
	e, dup, err := s.Put(key, []byte(fmt.Sprintf(`{"type":"x","idempotency_key":%q}`, key)), at)
	if err != nil || dup {
		t.Fatalf("put %s: dup=%v err=%v", key, dup, err)
	}
	return e
}

func keys(es []Entry) string {
	var k []string
	for _, e := range es {
		k = append(k, e.IdempotencyKey)
	}
	return strings.Join(k, ",")
}

func TestEntriesComeBackOldestFirstAndSurviveARestart(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	for _, k := range []string{"a", "b", "c"} {
		put(t, s, k, t0)
	}
	if got := keys(s.Due(t0, 0)); got != "a,b,c" {
		t.Fatalf("order: %s", got)
	}
	if got := keys(s.Due(t0, 2)); got != "a,b" {
		t.Fatalf("limit: %s", got)
	}

	// A new process over the same directory sees exactly the same queue, in the same order,
	// and keeps numbering after the highest sequence so order is preserved for new entries.
	s2 := open(t, dir, Limits{})
	if got := keys(s2.Due(t0, 0)); got != "a,b,c" {
		t.Fatalf("after restart: %s", got)
	}
	put(t, s2, "d", t0)
	if got := keys(s2.Due(t0, 0)); got != "a,b,c,d" {
		t.Fatalf("new entry must queue behind the old ones: %s", got)
	}
}

func TestADuplicateKeyIsNotQueuedTwice(t *testing.T) {
	s := open(t, t.TempDir(), Limits{})
	first := put(t, s, "k", t0)
	again, dup, err := s.Put("k", []byte(`{"type":"other"}`), t0.Add(time.Hour))
	if err != nil || !dup || again.ID != first.ID {
		t.Fatalf("dup=%v err=%v id=%s/%s", dup, err, again.ID, first.ID)
	}
	if st := s.Stats(); st.Pending != 1 {
		t.Fatalf("pending %d", st.Pending)
	}
	if _, _, err := s.Put("", []byte(`{}`), t0); err == nil {
		t.Fatal("an empty key must be refused: it could never be deduplicated")
	}
	// Once delivered, the key can be queued again (the upstream dedupes by key).
	if err := s.Done(first.ID); err != nil {
		t.Fatal(err)
	}
	if _, dup, err := s.Put("k", []byte(`{"type":"x"}`), t0); err != nil || dup {
		t.Fatalf("after Done: dup=%v err=%v", dup, err)
	}
}

func TestLimitsRefuseInsteadOfDropping(t *testing.T) {
	s := open(t, t.TempDir(), Limits{MaxEvents: 2})
	put(t, s, "a", t0)
	put(t, s, "b", t0)
	if _, _, err := s.Put("c", []byte(`{"type":"x"}`), t0); !errors.Is(err, ErrFull) {
		t.Fatalf("got %v, want ErrFull", err)
	}
	if got := keys(s.Due(t0, 0)); got != "a,b" {
		t.Fatalf("a refused put must not disturb what is queued: %s", got)
	}
	// Room again after delivery.
	e := s.Due(t0, 1)[0]
	_ = s.Done(e.ID)
	if _, _, err := s.Put("c", []byte(`{"type":"x"}`), t0); err != nil {
		t.Fatalf("after freeing a slot: %v", err)
	}

	b := open(t, t.TempDir(), Limits{MaxBytes: 600})
	big := []byte(`{"type":"x","pad":"` + strings.Repeat("p", 300) + `"}`)
	if _, _, err := b.Put("one", big, t0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.Put("two", big, t0); !errors.Is(err, ErrFull) {
		t.Fatalf("byte limit: got %v", err)
	}
	if b.Stats().Bytes <= 0 || b.Stats().Pending != 1 {
		t.Fatalf("stats: %+v", b.Stats())
	}
}

func TestRetrySchedulesAndPersistsTheAttempt(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	e := put(t, s, "k", t0)
	next := t0.Add(30 * time.Second)
	if err := s.Retry(e.ID, next, "upstream 503"); err != nil {
		t.Fatal(err)
	}
	if len(s.Due(t0, 0)) != 0 {
		t.Fatal("an entry waiting for its next try must not be due")
	}
	due := s.Due(next, 0)
	if len(due) != 1 || due[0].Attempts != 1 || due[0].LastError != "upstream 503" {
		t.Fatalf("due: %+v", due)
	}
	// The attempt count and schedule survive a restart.
	s2 := open(t, dir, Limits{})
	got := s2.Due(next, 0)
	if len(got) != 1 || got[0].Attempts != 1 || !got[0].NextTry.Equal(next) {
		t.Fatalf("after restart: %+v", got)
	}
	if files, _ := os.ReadDir(filepath.Join(dir, "pending")); len(files) != 1 {
		t.Fatalf("a retry must rewrite the entry, not add another file: %d files", len(files))
	}
}

func TestRejectAndExpireSetEntriesAsideForAHuman(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	old := put(t, s, "old", t0.Add(-100*time.Hour))
	bad := put(t, s, "bad", t0)
	put(t, s, "fresh", t0)

	if err := s.Reject(bad.ID, "422: payload schema"); err != nil {
		t.Fatal(err)
	}
	n, err := s.Expire(t0.Add(-72 * time.Hour))
	if err != nil || n != 1 {
		t.Fatalf("expired %d err=%v", n, err)
	}
	_ = old
	if got := keys(s.Due(t0, 0)); got != "fresh" {
		t.Fatalf("pending: %s", got)
	}
	st := s.Stats()
	if st.Pending != 1 || st.Rejected != 1 || st.Expired != 1 {
		t.Fatalf("stats: %+v", st)
	}
	// Nothing was deleted: the reason is on the file.
	files, _ := os.ReadDir(filepath.Join(dir, "rejected"))
	b, _ := os.ReadFile(filepath.Join(dir, "rejected", files[0].Name()))
	var e Entry
	_ = json.Unmarshal(b, &e)
	if e.IdempotencyKey != "bad" || e.LastError != "422: payload schema" {
		t.Fatalf("rejected entry: %+v", e)
	}
	// Rejected keys are not remembered as pending: the same key can be sent again.
	if _, dup, err := s.Put("bad", []byte(`{"type":"x"}`), t0); err != nil || dup {
		t.Fatalf("dup=%v err=%v", dup, err)
	}
	// A restart does not resurrect rejected or expired entries.
	if got := keys(open(t, dir, Limits{}).Due(t0, 0)); got != "fresh,bad" {
		t.Fatalf("after restart: %s", got)
	}
}

func TestOpenCleansInterruptedWritesAndQuarantinesDamagedFiles(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	put(t, s, "good", t0)
	pending := filepath.Join(dir, "pending")

	// A write that never reached its rename, a truncated file, an empty entry, and a stray file.
	_ = os.WriteFile(filepath.Join(pending, ".tmp-123"), []byte(`{"id":"half`), 0o600)
	_ = os.WriteFile(filepath.Join(pending, "00000000000000000099-trunc.json"), []byte(`{"id":"trunc","body":{"type"`), 0o600)
	_ = os.WriteFile(filepath.Join(pending, "00000000000000000098-nokey.json"), []byte(`{"id":"nokey","body":{"type":"x"}}`), 0o600)
	_ = os.WriteFile(filepath.Join(pending, "notes.txt"), []byte("hello"), 0o600)

	s2 := open(t, dir, Limits{})
	if got := keys(s2.Due(t0, 0)); got != "good" {
		t.Fatalf("only the intact entry should load: %s", got)
	}
	if _, err := os.Stat(filepath.Join(pending, ".tmp-123")); !os.IsNotExist(err) {
		t.Fatal("an interrupted write must be cleaned up")
	}
	if st := s2.Stats(); st.Corrupt != 2 {
		t.Fatalf("damaged entries are kept for a human, not deleted: %+v", st)
	}
}

func TestTwoFilesForOneKeyKeepOnlyTheFirst(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	e := put(t, s, "k", t0)
	// Simulate a crash between writing a copy and cleaning the original.
	src := filepath.Join(dir, "pending", s.fileName(&e))
	b, _ := os.ReadFile(src)
	var dupe Entry
	_ = json.Unmarshal(b, &dupe)
	dupe.ID, dupe.Seq = "dupe", e.Seq+5
	data, _ := json.Marshal(dupe)
	_ = os.WriteFile(filepath.Join(dir, "pending", fmt.Sprintf("%020d-dupe.json", dupe.Seq)), data, 0o600)

	s2 := open(t, dir, Limits{})
	if st := s2.Stats(); st.Pending != 1 || st.Corrupt != 1 {
		t.Fatalf("stats: %+v", st)
	}
}

func TestDoneAndMovesAreIdempotent(t *testing.T) {
	s := open(t, t.TempDir(), Limits{})
	e := put(t, s, "k", t0)
	for i := 0; i < 2; i++ {
		if err := s.Done(e.ID); err != nil {
			t.Fatalf("Done #%d: %v", i, err)
		}
	}
	if err := s.Reject("nope", "x"); err != nil {
		t.Fatalf("rejecting an unknown id: %v", err)
	}
	if err := s.Retry("nope", t0, "x"); err != nil {
		t.Fatalf("retrying an unknown id: %v", err)
	}
	if st := s.Stats(); st.Pending != 0 || st.Bytes != 0 {
		t.Fatalf("stats should be back to zero: %+v", st)
	}
}

func TestConcurrentPutsAreSafe(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir, Limits{})
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			// Half the keys collide on purpose.
			if _, _, err := s.Put(fmt.Sprintf("k%d", i%25), []byte(`{"type":"x"}`), t0); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	if st := s.Stats(); st.Pending != 25 {
		t.Fatalf("pending %d, want 25 distinct keys", st.Pending)
	}
	if files, _ := os.ReadDir(filepath.Join(dir, "pending")); len(files) != 25 {
		t.Fatalf("%d files for 25 keys", len(files))
	}
	if got := open(t, dir, Limits{}).Stats().Pending; got != 25 {
		t.Fatalf("after restart: %d", got)
	}
}
