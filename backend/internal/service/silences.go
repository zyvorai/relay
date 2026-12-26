// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/suppress"
)

// ListSilences returns every silence of the tenant, newest first, including expired ones (kept as a
// record of what was muted and why).
func (s *Service) ListSilences(ctx context.Context, tenant string) ([]domain.Silence, error) {
	out, err := listDocs[domain.Silence](ctx, s, store.OnCallSilence, tenant)
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	return out, nil
}

// CreateSilence validates and stores a silence. From defaults to now.
func (s *Service) CreateSilence(ctx context.Context, sil domain.Silence) (domain.Silence, error) {
	now := s.Now()
	sil.Name, sil.Reason = strings.TrimSpace(sil.Name), strings.TrimSpace(sil.Reason)
	if err := suppress.ValidateSilence(sil, now); err != nil {
		return sil, invalid("%s", err.Error())
	}
	if sil.From.IsZero() {
		sil.From = now
	}
	sil.ID = domain.NewID("sil")
	sil.CreatedAt = now
	return sil, putDoc(ctx, s, store.OnCallSilence, sil.TenantID, sil.ID, sil)
}

// ExpireSilence ends a silence now. It is kept in the list as a record. Expiring one that has
// already ended changes nothing.
func (s *Service) ExpireSilence(ctx context.Context, tenant, id string) (domain.Silence, error) {
	sil, err := getDoc[domain.Silence](ctx, s, store.OnCallSilence, tenant, id)
	if err != nil {
		return sil, err
	}
	now := s.Now()
	if sil.To.After(now) {
		sil.To = now
		if sil.From.After(now) {
			sil.From = now // a silence that had not started: collapse it to nothing
		}
		return sil, putDoc(ctx, s, store.OnCallSilence, tenant, id, sil)
	}
	return sil, nil
}

// SilencePreview says what a set of matchers would cover among recent events, so a silence is not
// created blind.
type SilencePreview struct {
	Recent int            `json:"recent"` // events accepted in the last 24 hours that match
	Open   int            `json:"open"`   // of those, still open
	Sample []domain.Event `json:"sample"` // up to 5, newest first
}

func (s *Service) PreviewSilence(ctx context.Context, tenant string, ms []domain.Matcher) (SilencePreview, error) {
	var out SilencePreview
	if err := suppress.ValidateMatchers(ms); err != nil {
		return out, invalid("%s", err.Error())
	}
	evs, err := s.Store.ListEventsFiltered(ctx, tenant, store.EventFilter{From: s.Now().Add(-24 * time.Hour)}, suppressScanLimit)
	if err != nil {
		return out, err
	}
	for _, e := range evs {
		if !suppress.Matches(ms, e) {
			continue
		}
		out.Recent++
		if open(e) {
			out.Open++
		}
		if len(out.Sample) < 5 {
			e.Data = nil // a preview names events; it does not copy their payloads around
			out.Sample = append(out.Sample, e)
		}
	}
	return out, nil
}

func (s *Service) ListInhibitions(ctx context.Context, tenant string) ([]domain.InhibitRule, error) {
	return listDocs[domain.InhibitRule](ctx, s, store.OnCallInhibit, tenant)
}

func (s *Service) PutInhibition(ctx context.Context, r domain.InhibitRule) (domain.InhibitRule, error) {
	r.Name = strings.TrimSpace(r.Name)
	if !idPattern.MatchString(r.ID) {
		return r, invalid("id must be lowercase letters, digits, - or _ (up to 64 characters)")
	}
	if r.Name == "" || len(r.Name) > 100 {
		return r, invalid("name is required (up to 100 characters)")
	}
	if err := suppress.ValidateMatchers(r.Source); err != nil {
		return r, invalid("source: %s", err.Error())
	}
	if err := suppress.ValidateMatchers(r.Target); err != nil {
		return r, invalid("target: %s", err.Error())
	}
	if len(r.Equal) > 10 {
		return r, invalid("equal can list at most 10 keys")
	}
	for _, k := range r.Equal {
		if !suppress.ValidKey(k) {
			return r, invalid("equal key %q must be type, severity, source, tag.<name> or data.<name>", k)
		}
	}
	now := s.Now()
	if old, err := getDoc[domain.InhibitRule](ctx, s, store.OnCallInhibit, r.TenantID, r.ID); err == nil {
		r.CreatedAt = old.CreatedAt
	} else {
		r.CreatedAt = now
	}
	r.UpdatedAt = now
	return r, putDoc(ctx, s, store.OnCallInhibit, r.TenantID, r.ID, r)
}

func (s *Service) DeleteInhibition(ctx context.Context, tenant, id string) error {
	return s.Store.DeleteOnCallDoc(ctx, store.OnCallInhibit, tenant, id)
}
