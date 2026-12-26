// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func quiet(t *testing.T, s *Service, id string) {
	t.Helper()
	// Quiet all day but one minute, whatever time the test runs at.
	at := s.Now().UTC().Add(12 * time.Hour)
	c := domain.Contact{ID: id, TenantID: "acme", Name: id, Channels: map[string]string{"fcm": "tok-" + id}, Enabled: true,
		QuietHours: &domain.QuietHours{Timezone: "UTC", Window: domain.Window{From: at.Add(time.Minute).Format("15:04"), To: at.Format("15:04")}}}
	if _, err := s.PutContact(context.Background(), c); err != nil {
		t.Fatal(err)
	}
}

func page(t *testing.T, severity, key string, targets ...string) []string {
	t.Helper()
	s, st := newPayloadSvc(t)
	ctx := context.Background()
	quiet(t, s, "sleeper")
	mustContact(t, s, "awake", "awake", map[string]string{"fcm": "tok-awake"}, true)
	var tg []domain.Target
	for _, id := range targets {
		tg = append(tg, domain.Target{Kind: "contact", ID: id})
	}
	targetPolicy(t, st, tg, nil)
	e, _, err := s.AcceptEvent(ctx, domain.Event{TenantID: "acme", Type: "irrigation.required", Severity: severity, IdempotencyKey: key})
	if err != nil {
		t.Fatal(err)
	}
	runAll(t, s, st, s.Now().Add(time.Second), "publish_event", "notify_initial")
	return recipients(t, st, e.ID)
}

func TestQuietHoursHoldBackOnlyWhenSomeoneElseIsReached(t *testing.T) {
	for _, c := range []struct {
		name, severity string
		targets        []string
		want           int
	}{
		{"quiet contact skipped", "warning", []string{"sleeper", "awake"}, 1},
		{"critical ignores quiet hours", "critical", []string{"sleeper", "awake"}, 2},
		{"only person is still paged", "warning", []string{"sleeper"}, 1},
	} {
		got := page(t, c.severity, c.name, c.targets...)
		if len(got) != c.want {
			t.Errorf("%s: paged %v, want %d", c.name, got, c.want)
		}
	}
}

func TestSamplingIsStableAndRoughlyProportional(t *testing.T) {
	n := 0
	for i := 0; i < 1000; i++ {
		id := domain.NewID("evt")
		if sampled(id, 20) != sampled(id, 20) || sampled(id, 0) || !sampled(id, 100) {
			t.Fatal("sampling must be stable and respect 0 and 100")
		}
		if sampled(id, 20) {
			n++
		}
	}
	if n < 120 || n > 280 {
		t.Errorf("20%% sampled %d of 1000", n)
	}
}
