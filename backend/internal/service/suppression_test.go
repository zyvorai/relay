// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

var t0 = time.Date(2026, 11, 4, 10, 0, 0, 0, time.UTC)

func groupPolicy(t *testing.T, st *memory.Store, by []string, window int) {
	t.Helper()
	p := domain.Policy{ID: "gp", TenantID: "acme", Name: "G", EventTypes: []string{"alert.HighTemp", "alert.Dry", "alert.X", "alert.A", "alert.B", "alert.Both", "alert.Storm", "site.down", "sensor.offline"}, Enabled: true, AckRequired: true,
		AckTimeoutSeconds: 600, InitialChannels: []string{"fcm"}, MaxAttempts: 3, GroupBy: by, GroupWindowSeconds: window, CreatedAt: t0, UpdatedAt: t0}
	if err := st.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func accept(t *testing.T, s *Service, typ, key string, tags map[string]string, data map[string]any) domain.Event {
	t.Helper()
	e, _, err := s.AcceptEvent(context.Background(), domain.Event{TenantID: "acme", Type: typ, Severity: "high", IdempotencyKey: key, Tags: tags, Data: data})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

// publish runs the publish and notify stages for everything pending, at the service clock.
func publish(t *testing.T, s *Service, st *memory.Store) {
	t.Helper()
	runAll(t, s, st, s.Now().Add(time.Minute), "publish_event", "notify_initial")
}

func paged(st *memory.Store, id string) int {
	ns, _ := st.ListNotifications(context.Background(), "acme", id)
	return len(ns)
}

func stateOf(t *testing.T, st *memory.Store, id string) string {
	t.Helper()
	e, err := st.GetEvent(context.Background(), "acme", id)
	if err != nil {
		t.Fatal(err)
	}
	return e.State
}

func hasAudit(st *memory.Store, id, kind, state, contains string) bool {
	tl, _ := st.Timeline(context.Background(), "acme", id)
	for _, a := range tl {
		if a.Kind == kind && a.State == state && strings.Contains(a.Message, contains) {
			return true
		}
	}
	return false
}

func TestSilenceMutesMatchingEventsButKeepsThemAndExplainsWhy(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, nil, 0)
	sil, err := s.CreateSilence(ctx, domain.Silence{TenantID: "acme", Name: "Pump swap", Reason: "replacing pump P7", To: t0.Add(2 * time.Hour),
		Matchers: []domain.Matcher{{Key: "tag.site", Op: "=", Value: "north"}}})
	if err != nil {
		t.Fatal(err)
	}

	muted := accept(t, s, "alert.HighTemp", "m1", map[string]string{"site": "north"}, nil)
	other := accept(t, s, "alert.HighTemp", "o1", map[string]string{"site": "south"}, nil)
	publish(t, s, st)

	if got := stateOf(t, st, muted.ID); got != domain.StateSuppressed {
		t.Fatalf("muted event state = %s", got)
	}
	if paged(st, muted.ID) != 0 {
		t.Fatal("a silenced event paged someone")
	}
	e, _ := st.GetEvent(ctx, "acme", muted.ID)
	if e.Tags[domain.TagSuppressedBy] != "silence:"+sil.ID {
		t.Fatalf("tag = %v", e.Tags)
	}
	if !hasAudit(st, muted.ID, "suppress", "silence", "replacing pump P7") {
		t.Fatal("the reason must be on the timeline")
	}
	if paged(st, other.ID) == 0 || stateOf(t, st, other.ID) == domain.StateSuppressed {
		t.Fatal("an unrelated event must page normally")
	}
	// No acknowledgement timer was started for the muted event, so nothing escalates later.
	timers, _ := st.ClaimDueJobs(ctx, t0.Add(48*time.Hour), []string{"ack_timeout"}, 50, time.Minute)
	for _, j := range timers {
		if j.EventID == muted.ID {
			t.Fatal("a silenced event got an ack_timeout")
		}
	}

	// After the silence ends, the same kind of event pages again.
	s.Now = func() time.Time { return t0.Add(3 * time.Hour) }
	later := accept(t, s, "alert.HighTemp", "m2", map[string]string{"site": "north"}, nil)
	publish(t, s, st)
	if paged(st, later.ID) == 0 {
		t.Fatal("an event after the silence ended must page")
	}
}

func TestExpiredEarlyStopsMuting(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, nil, 0)
	sil, _ := s.CreateSilence(ctx, domain.Silence{TenantID: "acme", Reason: "x", To: t0.Add(2 * time.Hour), Matchers: []domain.Matcher{{Key: "type", Op: "glob", Value: "alert.*"}}})
	s.Now = func() time.Time { return t0.Add(10 * time.Minute) }
	if _, err := s.ExpireSilence(ctx, "acme", sil.ID); err != nil {
		t.Fatal(err)
	}
	e := accept(t, s, "alert.X", "e1", nil, nil)
	publish(t, s, st)
	if paged(st, e.ID) == 0 {
		t.Fatal("an expired silence still muted")
	}
	// Expiring again, or expiring one that already ended, is harmless.
	if _, err := s.ExpireSilence(ctx, "acme", sil.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.ListSilences(ctx, "acme"); len(list) != 1 {
		t.Fatal("an expired silence must stay on record")
	}
}

func TestRepeatsAreGroupedUnderTheFirstAndTheWindowAndLeaderStateEndTheGroup(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, []string{"type", "data.zone"}, 300)

	a := accept(t, s, "alert.Dry", "g1", nil, map[string]any{"zone": "A4"})
	publish(t, s, st)
	s.Now = func() time.Time { return t0.Add(60 * time.Second) }
	b := accept(t, s, "alert.Dry", "g2", nil, map[string]any{"zone": "A4"})
	c := accept(t, s, "alert.Dry", "g3", nil, map[string]any{"zone": "B1"}) // a different group
	publish(t, s, st)

	if paged(st, a.ID) == 0 || stateOf(t, st, a.ID) == domain.StateSuppressed {
		t.Fatal("the first event of a group must page")
	}
	if stateOf(t, st, b.ID) != domain.StateSuppressed || paged(st, b.ID) != 0 {
		t.Fatalf("the repeat must be folded: state=%s paged=%d", stateOf(t, st, b.ID), paged(st, b.ID))
	}
	if paged(st, c.ID) == 0 {
		t.Fatal("a different group must page")
	}
	be, _ := st.GetEvent(ctx, "acme", b.ID)
	if be.Tags[domain.TagSuppressedBy] != "group:"+a.ID {
		t.Fatalf("grouped under %q", be.Tags[domain.TagSuppressedBy])
	}
	if !hasAudit(st, a.ID, "group", "member", b.ID) {
		t.Fatal("the leader's timeline should name the event grouped under it")
	}

	// Past the window, the next repeat is a new leader and pages.
	s.Now = func() time.Time { return t0.Add(10 * time.Minute) }
	d := accept(t, s, "alert.Dry", "g4", nil, map[string]any{"zone": "A4"})
	publish(t, s, st)
	if paged(st, d.ID) == 0 {
		t.Fatal("after the window a repeat must page again")
	}

	// When the leader is finished, the group is closed: the next repeat pages.
	_ = st.UpdateEventState(ctx, "acme", d.ID, domain.StateVerified, s.Now())
	s.Now = func() time.Time { return t0.Add(11 * time.Minute) }
	f := accept(t, s, "alert.Dry", "g5", nil, map[string]any{"zone": "A4"})
	publish(t, s, st)
	if paged(st, f.ID) == 0 {
		t.Fatal("a finished leader must not keep absorbing repeats")
	}
}

// Two repeats accepted in the same instant and processed in either order must produce exactly one page.
func TestSimultaneousRepeatsAgreeOnASingleLeader(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		s, st := newPayloadSvc(t)
		ctx := context.Background()
		s.Now = func() time.Time { return t0 }
		groupPolicy(t, st, []string{"type"}, 300)
		a := accept(t, s, "alert.Storm", "s1", nil, nil)
		b := accept(t, s, "alert.Storm", "s2", nil, nil)

		jobs, _ := st.ClaimDueJobs(ctx, t0.Add(time.Minute), []string{"publish_event"}, 10, time.Minute)
		if reverse {
			jobs[0], jobs[1] = jobs[1], jobs[0]
		}
		for _, j := range jobs {
			if err := s.ProcessJob(ctx, j); err != nil {
				t.Fatal(err)
			}
		}
		runAll(t, s, st, t0.Add(time.Minute), "notify_initial")
		total := paged(st, a.ID) + paged(st, b.ID)
		if total != 1 {
			t.Fatalf("reverse=%v: %d events paged, want exactly 1 (a=%d b=%d)", reverse, total, paged(st, a.ID), paged(st, b.ID))
		}
	}
}

func TestInhibitionSuppressesRelatedEventsWhileTheCauseIsOpen(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, nil, 0)
	if _, err := s.PutInhibition(ctx, domain.InhibitRule{ID: "site-down", TenantID: "acme", Name: "Site down hides sensors", Enabled: true,
		Source: []domain.Matcher{{Key: "type", Op: "=", Value: "site.down"}}, Target: []domain.Matcher{{Key: "type", Op: "glob", Value: "sensor.*"}}, Equal: []string{"tag.site"}}); err != nil {
		t.Fatal(err)
	}
	down := accept(t, s, "site.down", "d1", map[string]string{"site": "north"}, nil)
	publish(t, s, st)
	s.Now = func() time.Time { return t0.Add(time.Minute) }
	north := accept(t, s, "sensor.offline", "n1", map[string]string{"site": "north"}, nil)
	south := accept(t, s, "sensor.offline", "n2", map[string]string{"site": "south"}, nil)
	publish(t, s, st)

	if paged(st, down.ID) == 0 {
		t.Fatal("the cause must page")
	}
	if stateOf(t, st, north.ID) != domain.StateSuppressed || !hasAudit(st, north.ID, "suppress", "inhibit", "Site down hides sensors") {
		t.Fatal("a related event at the same site must be inhibited, with the rule named")
	}
	if paged(st, south.ID) == 0 {
		t.Fatal("another site must still page")
	}

	// Once the cause is resolved, related events page again.
	_ = st.UpdateEventState(ctx, "acme", down.ID, domain.StateVerified, s.Now())
	s.Now = func() time.Time { return t0.Add(2 * time.Minute) }
	again := accept(t, s, "sensor.offline", "n3", map[string]string{"site": "north"}, nil)
	publish(t, s, st)
	if paged(st, again.ID) == 0 {
		t.Fatal("after the cause is resolved the inhibition must lift")
	}
}

func TestSilenceBeatsGroupingInTheReason(t *testing.T) {
	s, st := newPayloadSvc(t)
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, []string{"type"}, 300)
	a := accept(t, s, "alert.Both", "b1", nil, nil)
	publish(t, s, st)
	if _, err := s.CreateSilence(context.Background(), domain.Silence{TenantID: "acme", Reason: "maintenance", To: t0.Add(time.Hour), Matchers: []domain.Matcher{{Key: "type", Op: "=", Value: "alert.Both"}}}); err != nil {
		t.Fatal(err)
	}
	b := accept(t, s, "alert.Both", "b2", nil, nil)
	publish(t, s, st)
	e, _ := st.GetEvent(context.Background(), "acme", b.ID)
	if !strings.HasPrefix(e.Tags[domain.TagSuppressedBy], "silence:") || paged(st, a.ID) == 0 {
		t.Fatalf("the deliberate silence should be the stated reason, got %q", e.Tags[domain.TagSuppressedBy])
	}
}

func TestSilenceValidationAndPreview(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	s.Now = func() time.Time { return t0 }
	groupPolicy(t, st, nil, 0)
	for name, sil := range map[string]domain.Silence{
		"no reason":   {TenantID: "acme", To: t0.Add(time.Hour), Matchers: []domain.Matcher{{Key: "type", Op: "=", Value: "x"}}},
		"no matchers": {TenantID: "acme", Reason: "r", To: t0.Add(time.Hour)},
		"no end":      {TenantID: "acme", Reason: "r", Matchers: []domain.Matcher{{Key: "type", Op: "=", Value: "x"}}},
	} {
		if _, err := s.CreateSilence(ctx, sil); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	accept(t, s, "alert.A", "p1", map[string]string{"site": "north"}, map[string]any{"secret": "do-not-copy"})
	accept(t, s, "alert.B", "p2", map[string]string{"site": "south"}, nil)
	pv, err := s.PreviewSilence(ctx, "acme", []domain.Matcher{{Key: "tag.site", Op: "=", Value: "north"}})
	if err != nil || pv.Recent != 1 || pv.Open != 1 || len(pv.Sample) != 1 {
		t.Fatalf("%+v %v", pv, err)
	}
	if pv.Sample[0].Data != nil {
		t.Fatal("a preview must not carry event payloads")
	}
	if _, err := s.PreviewSilence(ctx, "acme", nil); err == nil {
		t.Fatal("an empty preview (everything) must be refused")
	}
}
