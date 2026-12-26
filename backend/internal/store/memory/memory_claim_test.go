// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"testing"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func TestClaimDueJobsByKind(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = st.ScheduleJob(ctx, domain.Job{ID: "n1", TenantID: "t", EventID: "e", Kind: "notify_initial", RunAt: now, Status: "pending", Max: 3, CreatedAt: now, UpdatedAt: now})
	_ = st.ScheduleJob(ctx, domain.Job{ID: "a1", TenantID: "t", EventID: "e", Kind: "execute_action", RunAt: now, Status: "pending", Max: 3, CreatedAt: now, UpdatedAt: now})
	claimed, err := st.ClaimDueJobs(ctx, now, []string{"notify_initial"}, 10, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 1 || claimed[0].Kind != "notify_initial" {
		t.Fatalf("got %#v", claimed)
	}
	pending, err := st.CountPendingJobs(ctx, "t")
	if err != nil {
		t.Fatal(err)
	}
	if pending["execute_action"] != 1 {
		t.Fatalf("pending %#v", pending)
	}
}

func TestClaimDueJobsOrdersByRunAt(t *testing.T) {
	st := New()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = st.ScheduleJob(ctx, domain.Job{ID: "bulk", TenantID: "t", EventID: "e1", Kind: "notify_initial", RunAt: now.Add(time.Second), Status: "pending", Max: 3, CreatedAt: now, UpdatedAt: now})
	_ = st.ScheduleJob(ctx, domain.Job{ID: "crit", TenantID: "t", EventID: "e2", Kind: "notify_initial", RunAt: now, Status: "pending", Max: 3, CreatedAt: now, UpdatedAt: now})
	claimed, err := st.ClaimDueJobs(ctx, now.Add(2*time.Second), []string{"notify_initial"}, 1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(claimed) != 1 || claimed[0].ID != "crit" {
		t.Fatalf("want crit first, got %#v", claimed)
	}
}
