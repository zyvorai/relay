// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"net/http"
	"time"

	"github.com/zyvorai/zyvor-revati/backend/internal/insights"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
)

const insightsMaxEvents = 3000

// insights reports response times and outcome rates for a window of days (default 7, max 90).
// MTTA is accepted → first acknowledgement; MTTR is accepted → verified, for events that ended
// verified. At most the newest 3000 events in the window are analysed; truncated says so.
func (s *Server) insights(w http.ResponseWriter, r *http.Request) {
	days := intQ(r, "days", 7)
	if days > 90 {
		days = 90
	}
	to := s.Service.Now()
	from := to.Add(-time.Duration(days) * 24 * time.Hour)
	t := tenant(r)
	evs, err := s.Service.Store.ListEventsFiltered(r.Context(), t, store.EventFilter{From: from, To: to}, insightsMaxEvents+1)
	if err != nil {
		jsonOut(w, 500, map[string]any{"error": err.Error()})
		return
	}
	truncated := len(evs) > insightsMaxEvents
	if truncated {
		evs = evs[:insightsMaxEvents]
	}
	needAck := map[string]bool{}
	if ps, err := s.Service.Store.ListPolicies(r.Context(), t); err == nil {
		for _, p := range ps {
			needAck[p.ID] = p.AckRequired
		}
	}
	in := make([]insights.Input, 0, len(evs))
	for _, e := range evs {
		x := insights.Input{Event: e, WantedAck: e.PolicyID != "" && needAck[e.PolicyID]}
		if x.WantedAck {
			if ok, a, err := s.Service.Store.HasAck(r.Context(), t, e.ID); err == nil && ok {
				x.AckedAt = a.CreatedAt
			}
		}
		in = append(in, x)
	}
	jsonOut(w, 200, insights.Compute(in, from, to, truncated))
}
