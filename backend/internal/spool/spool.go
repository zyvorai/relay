// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

// Package spool is a small crash-safe, on-disk queue of events waiting to be forwarded.
//
// Every entry is one JSON file. A file only ever appears under its final name complete and
// fsynced (it is written to a temporary name, synced, renamed, and the directory is synced),
// so after a crash or power loss an entry is either wholly there or not there. Nothing is
// acknowledged to a caller before Put returns.
//
// Layout under the spool directory:
//
//	pending/   entries still to deliver, named <sequence>-<id>.json so a directory listing is FIFO
//	rejected/  entries the upstream refused permanently (bad payload); kept for a human
//	expired/   entries older than the maximum age; kept for a human to replay or discard
//	corrupt/   files that could not be read; kept, never silently deleted
package spool

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// ErrFull means the spool is at its configured limit. The caller must refuse new work
// (the agent answers 503) rather than drop anything.
var ErrFull = errors.New("spool is full")

// Limits bound the spool. Zero means unlimited for that dimension.
type Limits struct {
	MaxEvents int
	MaxBytes  int64
}

// Entry is one queued event.
type Entry struct {
	ID             string          `json:"id"`
	Seq            int64           `json:"seq"`
	ReceivedAt     time.Time       `json:"received_at"`
	IdempotencyKey string          `json:"idempotency_key"`
	Body           json.RawMessage `json:"body"`
	Attempts       int             `json:"attempts"`
	NextTry        time.Time       `json:"next_try"`
	LastError      string          `json:"last_error,omitempty"`
	size           int64
}

// Stats is a snapshot for status endpoints and metrics.
type Stats struct {
	Pending  int
	Bytes    int64
	Oldest   time.Time // zero when empty
	Rejected int
	Expired  int
	Corrupt  int
}

type Spool struct {
	dir    string
	limits Limits

	mu      sync.Mutex
	pending map[string]*Entry // id -> entry
	byKey   map[string]string // idempotency key -> id (pending only)
	bytes   int64
	seq     int64
}

func (s *Spool) sub(name string) string { return filepath.Join(s.dir, name) }

// Open creates the directory layout if needed, removes leftovers of interrupted writes, and
// loads every pending entry. Unreadable files are moved to corrupt/, not deleted.
func Open(dir string, limits Limits) (*Spool, error) {
	s := &Spool{dir: dir, limits: limits, pending: map[string]*Entry{}, byKey: map[string]string{}}
	for _, d := range []string{"pending", "rejected", "expired", "corrupt"} {
		if err := os.MkdirAll(s.sub(d), 0o700); err != nil {
			return nil, err
		}
	}
	names, err := os.ReadDir(s.sub("pending"))
	if err != nil {
		return nil, err
	}
	for _, n := range names {
		name := n.Name()
		path := filepath.Join(s.sub("pending"), name)
		if strings.HasPrefix(name, ".tmp-") { // an interrupted write: never became an entry
			_ = os.Remove(path)
			continue
		}
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		e, size, err := readEntry(path)
		if err != nil || e.IdempotencyKey == "" {
			_ = os.Rename(path, filepath.Join(s.sub("corrupt"), name))
			continue
		}
		if _, dup := s.byKey[e.IdempotencyKey]; dup {
			// Two files for one key can only come from a crash between rename and cleanup; keep the first.
			_ = os.Rename(path, filepath.Join(s.sub("corrupt"), name))
			continue
		}
		e.size = size
		s.pending[e.ID] = e
		s.byKey[e.IdempotencyKey] = e.ID
		s.bytes += size
		if e.Seq > s.seq {
			s.seq = e.Seq
		}
	}
	return s, nil
}

func readEntry(path string) (*Entry, int64, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	var e Entry
	if err := json.Unmarshal(b, &e); err != nil {
		return nil, 0, err
	}
	if e.ID == "" || len(e.Body) == 0 {
		return nil, 0, errors.New("incomplete entry")
	}
	return &e, int64(len(b)), nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Spool) fileName(e *Entry) string { return fmt.Sprintf("%020d-%s.json", e.Seq, e.ID) }

// writeAtomic writes data to dir/name so that it appears complete or not at all.
func writeAtomic(dir, name string, data []byte) error {
	tmp := filepath.Join(dir, ".tmp-"+newID())
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, filepath.Join(dir, name)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return syncDir(dir)
}

func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync() // best effort on platforms where directories cannot be synced
}

// Put durably queues body under key. dup is true (and nothing new is written) when an entry
// with that idempotency key is already pending. It returns ErrFull at the configured limits.
func (s *Spool) Put(key string, body []byte, now time.Time) (e Entry, dup bool, err error) {
	if key == "" {
		return Entry{}, false, errors.New("spool: idempotency key required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if id, ok := s.byKey[key]; ok {
		return *s.pending[id], true, nil
	}
	if s.limits.MaxEvents > 0 && len(s.pending) >= s.limits.MaxEvents {
		return Entry{}, false, ErrFull
	}
	s.seq++
	ent := &Entry{ID: newID(), Seq: s.seq, ReceivedAt: now.UTC(), IdempotencyKey: key, Body: json.RawMessage(body), NextTry: now.UTC()}
	data, err := json.Marshal(ent)
	if err != nil {
		s.seq--
		return Entry{}, false, err
	}
	if s.limits.MaxBytes > 0 && s.bytes+int64(len(data)) > s.limits.MaxBytes {
		s.seq--
		return Entry{}, false, ErrFull
	}
	if err := writeAtomic(s.sub("pending"), s.fileName(ent), data); err != nil {
		s.seq--
		return Entry{}, false, err
	}
	ent.size = int64(len(data))
	s.pending[ent.ID] = ent
	s.byKey[key] = ent.ID
	s.bytes += ent.size
	return *ent, false, nil
}

// Due returns up to n pending entries whose next try is at or before now, oldest first.
func (s *Spool) Due(now time.Time, n int) []Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	all := make([]*Entry, 0, len(s.pending))
	for _, e := range s.pending {
		if !e.NextTry.After(now) {
			all = append(all, e)
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i].Seq < all[j].Seq })
	if n > 0 && len(all) > n {
		all = all[:n]
	}
	out := make([]Entry, len(all))
	for i, e := range all {
		out[i] = *e
	}
	return out
}

// Done removes a delivered entry.
func (s *Spool) Done(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pending[id]
	if !ok {
		return nil
	}
	if err := os.Remove(filepath.Join(s.sub("pending"), s.fileName(e))); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.drop(e)
	return nil
}

func (s *Spool) drop(e *Entry) {
	delete(s.pending, e.ID)
	delete(s.byKey, e.IdempotencyKey)
	s.bytes -= e.size
}

// Retry records a failed attempt and schedules the next one.
func (s *Spool) Retry(id string, next time.Time, errMsg string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pending[id]
	if !ok {
		return nil
	}
	cp := *e
	cp.Attempts++
	cp.NextTry = next.UTC()
	cp.LastError = errMsg
	data, err := json.Marshal(&cp)
	if err != nil {
		return err
	}
	if err := writeAtomic(s.sub("pending"), s.fileName(e), data); err != nil {
		return err
	}
	s.bytes += int64(len(data)) - e.size
	cp.size = int64(len(data))
	s.pending[id] = &cp
	return nil
}

// move transfers an entry to another directory with a reason recorded in the file.
func (s *Spool) move(id, dest, reason string) error {
	e, ok := s.pending[id]
	if !ok {
		return nil
	}
	cp := *e
	cp.LastError = reason
	data, err := json.Marshal(&cp)
	if err != nil {
		return err
	}
	if err := writeAtomic(s.sub(dest), s.fileName(e), data); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(s.sub("pending"), s.fileName(e))); err != nil && !os.IsNotExist(err) {
		return err
	}
	s.drop(e)
	return nil
}

// Reject sets an entry aside because the upstream refused it for good; it is never retried.
func (s *Spool) Reject(id, reason string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.move(id, "rejected", reason)
}

// Expire sets aside every pending entry received before cutoff and returns how many.
func (s *Spool) Expire(cutoff time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var ids []string
	for id, e := range s.pending {
		if e.ReceivedAt.Before(cutoff) {
			ids = append(ids, id)
		}
	}
	for _, id := range ids {
		if err := s.move(id, "expired", "older than the maximum spool age"); err != nil {
			return 0, err
		}
	}
	return len(ids), nil
}

func countJSON(dir string) int {
	n := 0
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".json") {
			n++
		}
	}
	return n
}

// Stats returns a snapshot.
func (s *Spool) Stats() Stats {
	s.mu.Lock()
	st := Stats{Pending: len(s.pending), Bytes: s.bytes}
	for _, e := range s.pending {
		if st.Oldest.IsZero() || e.ReceivedAt.Before(st.Oldest) {
			st.Oldest = e.ReceivedAt
		}
	}
	s.mu.Unlock()
	st.Rejected = countJSON(s.sub("rejected"))
	st.Expired = countJSON(s.sub("expired"))
	st.Corrupt = countJSON(s.sub("corrupt"))
	return st
}
