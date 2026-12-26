// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/action"
	"github.com/zyvorai/zyvor-revati/backend/internal/bus"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/notify"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func mustContact(t *testing.T, s *Service, id, name string, ch map[string]string, enabled bool) {
	t.Helper()
	if _, err := s.PutContact(context.Background(), domain.Contact{ID: id, TenantID: "acme", Name: name, Channels: ch, Enabled: enabled}); err != nil {
		t.Fatalf("contact %s: %v", id, err)
	}
}

// dailyTwo: a, b alternate daily at 00:00 UTC starting 2026-11-01 (a on odd days from the 1st).
func dailyTwo(t *testing.T, s *Service) {
	t.Helper()
	_, err := s.PutSchedule(context.Background(), domain.Schedule{ID: "primary", TenantID: "acme", Name: "Primary", Timezone: "UTC", Layers: []domain.Layer{{
		Name: "l", Participants: []string{"ann", "bob"}, Start: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), Rotation: domain.Rotation{Every: 1, Unit: "days"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
}

func targetPolicy(t *testing.T, st *memory.Store, initial []domain.Target, esc []domain.EscalationStep) {
	t.Helper()
	p := domain.Policy{ID: "tp", TenantID: "acme", Name: "T", EventTypes: []string{"irrigation.required"}, Enabled: true, AckRequired: true,
		AckTimeoutSeconds: 60, InitialChannels: []string{"fcm"}, InitialTargets: initial, Escalations: esc, MaxAttempts: 3, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := st.PutPolicy(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func recipients(t *testing.T, st *memory.Store, eventID string) []string {
	t.Helper()
	ns, _ := st.ListNotifications(context.Background(), "acme", eventID)
	var out []string
	for _, n := range ns {
		out = append(out, n.Template+":"+n.Recipient)
	}
	sort.Strings(out)
	return out
}

// runAll processes every due job of the given kinds as of `at`.
func runAll(t *testing.T, s *Service, st *memory.Store, at time.Time, kinds ...string) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		jobs, _ := st.ClaimDueJobs(ctx, at, kinds, 50, time.Minute)
		if len(jobs) == 0 {
			return
		}
		for _, j := range jobs {
			if err := s.ProcessJob(ctx, j); err != nil {
				t.Fatalf("job %s: %v", j.Kind, err)
			}
			_ = st.CompleteJob(ctx, j.TenantID, j.ID)
		}
	}
}

func TestEscalationPagesWhoeverIsOnCallAtThatMoment(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "boss", "Boss", map[string]string{"fcm": "tok-boss"}, true)
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "tok-ann"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"fcm": "tok-bob"}, true)
	dailyTwo(t, s)
	targetPolicy(t, st, []domain.Target{{Kind: "contact", ID: "boss"}},
		[]domain.EscalationStep{{AfterSeconds: 60, Channel: "fcm", Targets: []domain.Target{{Kind: "schedule", ID: "primary"}}}})

	// The first page goes to the boss; nobody acknowledges; the escalation runs on 2 Nov (ann's day
	// is the 1st, bob's the 2nd).
	s.Now = func() time.Time { return time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC) }
	e, _, err := s.AcceptEvent(ctx, ev("esc-1", nil))
	if err != nil {
		t.Fatal(err)
	}
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")
	runAll(t, s, st, s.Now().Add(2*time.Hour), "ack_timeout")
	got := recipients(t, st, e.ID)
	want := []string{"escalation:tok-bob", "initial:tok-boss"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("recipients = %v, want %v", got, want)
	}

	// The same policy, escalating the next day, pages the other person: the schedule is read when
	// the page goes out, not when the policy was written.
	s.Now = func() time.Time { return time.Date(2026, 11, 3, 9, 0, 0, 0, time.UTC) }
	e2, _, _ := s.AcceptEvent(ctx, ev("esc-2", nil))
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")
	runAll(t, s, st, s.Now().Add(2*time.Hour), "ack_timeout")
	if got := recipients(t, st, e2.ID); strings.Join(got, ",") != "escalation:tok-ann,initial:tok-boss" {
		t.Fatalf("next day = %v", got)
	}
}

func TestOverrideRedirectsThePage(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "tok-ann"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"fcm": "tok-bob"}, true)
	mustContact(t, s, "cy", "Cy", map[string]string{"fcm": "tok-cy"}, true)
	dailyTwo(t, s)
	s.Now = func() time.Time { return time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC) } // bob's day
	if _, err := s.AddOverride(ctx, domain.Override{TenantID: "acme", ScheduleID: "primary", Contact: "cy",
		From: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC), To: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	targetPolicy(t, st, []domain.Target{{Kind: "schedule", ID: "primary"}}, nil)
	e, _, _ := s.AcceptEvent(ctx, ev("ov-1", nil))
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")
	if got := recipients(t, st, e.ID); strings.Join(got, ",") != "initial:tok-cy" {
		t.Fatalf("an override must take the page: %v", got)
	}
}

func TestTeamPagesEveryEnabledMemberOnceAndHonoursPreferences(t *testing.T) {
	st := memory.New()
	s := New(st, notify.NewRouter(notify.NewMock("fcm"), notify.NewMock("sms")), bus.MockPublisher{}, action.NewMock(), "events")
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "tok-ann"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"sms": "+4915100"}, true) // no fcm: falls back to what he has
	mustContact(t, s, "off", "Off", map[string]string{"fcm": "tok-off"}, false) // switched off
	if _, err := s.PutTeam(ctx, domain.Team{ID: "ops", TenantID: "acme", Name: "Ops", Members: []string{"ann", "bob", "off"}}); err != nil {
		t.Fatal(err)
	}
	targetPolicy(t, st, []domain.Target{{Kind: "team", ID: "ops"}, {Kind: "contact", ID: "ann"}}, nil) // ann twice
	e, _, _ := s.AcceptEvent(ctx, ev("team-1", nil))
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")
	got := recipients(t, st, e.ID)
	if strings.Join(got, ",") != "initial:+4915100,initial:tok-ann" {
		t.Fatalf("team paging = %v (ann once, bob by sms, disabled member skipped)", got)
	}
	tl, _ := st.Timeline(ctx, "acme", e.ID)
	found := false
	for _, a := range tl {
		found = found || (a.Kind == "oncall" && a.State == "resolved" && strings.Contains(a.Message, "Off is switched off"))
	}
	if !found {
		t.Fatal("the timeline should say a disabled member was skipped")
	}
}

func TestNobodyOnCallFallsBackToTheEventRecipient(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "tok-ann"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"fcm": "tok-bob"}, true)
	dailyTwo(t, s)
	s.Now = func() time.Time { return time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC) } // before the schedule starts
	targetPolicy(t, st, []domain.Target{{Kind: "schedule", ID: "primary"}}, nil)
	e, _, _ := s.AcceptEvent(ctx, ev("gap-1", map[string]any{"recipient": "event-token"}))
	runAll(t, s, st, s.Now().Add(time.Hour), "publish_event", "notify_initial")
	if got := recipients(t, st, e.ID); strings.Join(got, ",") != "initial:event-token" {
		t.Fatalf("a gap must not lose the page: %v", got)
	}
	tl, _ := st.Timeline(ctx, "acme", e.ID)
	var sawNobody, sawFallback bool
	for _, a := range tl {
		sawNobody = sawNobody || (a.Kind == "oncall" && strings.Contains(a.Message, "nobody on call"))
		sawFallback = sawFallback || (a.Kind == "oncall" && a.State == "fallback")
	}
	if !sawNobody || !sawFallback {
		t.Fatalf("the timeline must explain the fallback: nobody=%v fallback=%v", sawNobody, sawFallback)
	}
}

func TestDeletingWhatIsInUseIsRefused(t *testing.T) {
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "t"}, true)
	mustContact(t, s, "bob", "Bob", map[string]string{"fcm": "t"}, true)
	dailyTwo(t, s)
	if _, err := s.PutTeam(ctx, domain.Team{ID: "ops", TenantID: "acme", Name: "Ops", Members: []string{"ann"}}); err != nil {
		t.Fatal(err)
	}
	targetPolicy(t, st, nil, []domain.EscalationStep{{AfterSeconds: 60, Channel: "fcm", Targets: []domain.Target{{Kind: "schedule", ID: "primary"}, {Kind: "team", ID: "ops"}}}})

	var inUse *InUseError
	if err := s.DeleteContact(ctx, "acme", "ann"); !errors.As(err, &inUse) || len(inUse.Refs) < 2 {
		t.Fatalf("a contact in a team and a schedule must not be deletable: %v", err)
	}
	if err := s.DeleteSchedule(ctx, "acme", "primary"); !errors.As(err, &inUse) || inUse.Refs[0] != "policy tp" {
		t.Fatalf("a schedule a policy escalates to must not be deletable: %v", err)
	}
	if err := s.DeleteTeam(ctx, "acme", "ops"); !errors.As(err, &inUse) {
		t.Fatalf("a team a policy escalates to must not be deletable: %v", err)
	}
	// Once nothing refers to it, it goes (and a schedule takes its overrides with it).
	targetPolicy(t, st, nil, nil)
	if _, err := s.AddOverride(ctx, domain.Override{TenantID: "acme", ScheduleID: "primary", Contact: "bob",
		From: time.Now(), To: time.Now().Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteTeam(ctx, "acme", "ops"); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteSchedule(ctx, "acme", "primary"); err != nil {
		t.Fatal(err)
	}
	if left, _ := s.ListOverrides(ctx, "acme", "primary"); len(left) != 0 {
		t.Fatal("deleting a schedule must delete its overrides")
	}
	if err := s.DeleteContact(ctx, "acme", "ann"); err != nil {
		t.Fatal(err)
	}
}

func TestValidation(t *testing.T) {
	s, _ := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "t"}, true)
	bad := []struct {
		name string
		fn   func() error
	}{
		{"contact without an address", func() error {
			_, err := s.PutContact(ctx, domain.Contact{ID: "x", TenantID: "acme", Name: "X", Channels: map[string]string{"sms": "  "}})
			return err
		}},
		{"contact with a bad id", func() error {
			_, err := s.PutContact(ctx, domain.Contact{ID: "Bad Id", TenantID: "acme", Name: "X", Channels: map[string]string{"sms": "1"}})
			return err
		}},
		{"preferred channel without an address", func() error {
			_, err := s.PutContact(ctx, domain.Contact{ID: "x", TenantID: "acme", Name: "X", Channels: map[string]string{"sms": "1"}, Preferred: []string{"email"}})
			return err
		}},
		{"team with a ghost", func() error {
			_, err := s.PutTeam(ctx, domain.Team{ID: "t", TenantID: "acme", Name: "T", Members: []string{"ghost"}})
			return err
		}},
		{"team with a duplicate", func() error {
			_, err := s.PutTeam(ctx, domain.Team{ID: "t", TenantID: "acme", Name: "T", Members: []string{"ann", "ann"}})
			return err
		}},
		{"empty team", func() error {
			_, err := s.PutTeam(ctx, domain.Team{ID: "t", TenantID: "acme", Name: "T"})
			return err
		}},
		{"override backwards", func() error {
			dailyTwoNoBob(t, s)
			_, err := s.AddOverride(ctx, domain.Override{TenantID: "acme", ScheduleID: "p2", Contact: "ann", From: time.Now().Add(time.Hour), To: time.Now()})
			return err
		}},
		{"override for a ghost", func() error {
			_, err := s.AddOverride(ctx, domain.Override{TenantID: "acme", ScheduleID: "p2", Contact: "ghost", From: time.Now(), To: time.Now().Add(time.Hour)})
			return err
		}},
		{"target of an unknown kind", func() error {
			return s.ValidateTargets(ctx, "acme", []domain.Target{{Kind: "robot", ID: "x"}})
		}},
		{"target that does not exist", func() error {
			return s.ValidateTargets(ctx, "acme", []domain.Target{{Kind: "team", ID: "nope"}})
		}},
	}
	for _, c := range bad {
		if err := c.fn(); err == nil || !errors.Is(err, ErrOnCallInvalid) {
			t.Errorf("%s: want a validation error, got %v", c.name, err)
		}
	}
}

func dailyTwoNoBob(t *testing.T, s *Service) {
	t.Helper()
	_, err := s.PutSchedule(context.Background(), domain.Schedule{ID: "p2", TenantID: "acme", Name: "P2", Timezone: "UTC", Layers: []domain.Layer{{
		Name: "l", Participants: []string{"ann"}, Start: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), Rotation: domain.Rotation{Every: 1, Unit: "days"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTenantsAreIsolated(t *testing.T) {
	s, _ := newPayloadSvc(t)
	ctx := context.Background()
	mustContact(t, s, "ann", "Ann", map[string]string{"fcm": "t"}, true)
	if _, err := s.GetContact(ctx, "other", "ann"); err == nil {
		t.Fatal("a contact leaked across tenants")
	}
	if l, _ := s.ListContacts(ctx, "other"); len(l) != 0 {
		t.Fatal("list leaked across tenants")
	}
	if err := s.ValidateTargets(ctx, "other", []domain.Target{{Kind: "contact", ID: "ann"}}); err == nil {
		t.Fatal("another tenant's contact accepted as a target")
	}
}
