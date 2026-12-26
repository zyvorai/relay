// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

// An automatic approval has no person in it, so a policy can ask for a share of them to be
// looked at afterwards: label review_sample_percent, 1 to 100.
const (
	ReviewLabel   = "review_sample_percent"
	reviewKind    = "review"
	ReviewPending = "pending"
	ReviewOK      = "ok"
	ReviewProblem = "problem"
)

var ErrReviewVerdict = errors.New("verdict must be ok or problem")

// Review is one automatically approved action picked for a person to check.
type Review struct {
	EventID    string     `json:"event_id"`
	PolicyID   string     `json:"policy_id"`
	ActionID   string     `json:"action_id"`
	Status     string     `json:"status"`
	Reviewer   string     `json:"reviewer,omitempty"`
	Note       string     `json:"note,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

func reviewPercent(p domain.Policy) (int, error) {
	raw := strings.TrimSpace(p.Labels[ReviewLabel])
	if raw == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 || n > 100 {
		return 0, fmt.Errorf("label %s must be a whole number from 0 to 100 (got %q)", ReviewLabel, raw)
	}
	return n, nil
}

// sampled depends only on the event, so a retried job makes the same choice.
func sampled(eventID string, percent int) bool {
	h := fnv.New32a()
	h.Write([]byte(eventID))
	return int(h.Sum32()%100) < percent
}

func (s *Service) sampleForReview(ctx context.Context, e domain.Event, p domain.Policy, actionID string) {
	percent, err := reviewPercent(p)
	if err != nil || !sampled(e.ID, percent) {
		return
	}
	r := Review{EventID: e.ID, PolicyID: p.ID, ActionID: actionID, Status: ReviewPending, CreatedAt: s.Now()}
	if err := putDoc(ctx, s, reviewKind, e.TenantID, e.ID, r); err != nil {
		s.audit(ctx, e.TenantID, e.ID, "review", "failed", "system", "Could not queue this automatic approval for review: "+err.Error(), nil)
		return
	}
	s.audit(ctx, e.TenantID, e.ID, "review", "requested", "policy:auto", "Picked for review: a person should check this automatic approval", nil)
}

// ListReviews returns reviews, oldest first, optionally only those with the given status.
func (s *Service) ListReviews(ctx context.Context, tenant, status string) ([]Review, error) {
	all, err := listDocs[Review](ctx, s, reviewKind, tenant)
	if err != nil {
		return nil, err
	}
	out := []Review{}
	for _, r := range all {
		if status == "" || r.Status == status {
			out = append(out, r)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

// RecordReview stores a person's verdict on a sampled approval. It changes no event state:
// the action has already run.
func (s *Service) RecordReview(ctx context.Context, tenant, eventID, reviewer, verdict, note string) (Review, error) {
	if verdict != ReviewOK && verdict != ReviewProblem {
		return Review{}, ErrReviewVerdict
	}
	r, err := getDoc[Review](ctx, s, reviewKind, tenant, eventID)
	if err != nil {
		return r, err
	}
	now := s.Now()
	r.Status, r.Reviewer, r.Note, r.ReviewedAt = verdict, reviewer, note, &now
	if err := putDoc(ctx, s, reviewKind, tenant, eventID, r); err != nil {
		return r, err
	}
	s.audit(ctx, tenant, eventID, "review", verdict, reviewer, "Automatic approval reviewed: "+verdict, map[string]any{"note": note})
	return r, nil
}
