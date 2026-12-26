// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package httpapi

import (
	"errors"
	"net/http"

	"github.com/zyvorai/zyvor-revati/backend/internal/auth"
	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
	"github.com/zyvorai/zyvor-revati/backend/internal/ingest"
	"github.com/zyvorai/zyvor-revati/backend/internal/service"
	"github.com/zyvorai/zyvor-revati/backend/internal/trace"
)

// ingestAlerts is the native receiver for Prometheus Alertmanager and Grafana webhooks.
//
// Every alert becomes one event with a deterministic idempotency key, so a sender that retries
// the whole batch after a failure cannot create duplicates. The status code tells the sender
// what to do: 200 means every alert was accepted or already known (a payload the policy
// refuses is reported per alert and is not retried, because retrying cannot fix it); 503 means
// at least one alert could not be stored, and the sender should retry the batch.
func (s *Server) ingestAlerts(source string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p ingest.Payload
		if err := decode(r, &p); err != nil {
			jsonOut(w, 400, map[string]any{"error": "invalid JSON: " + err.Error()})
			return
		}
		if len(p.Alerts) > ingest.MaxAlerts {
			jsonOut(w, 413, map[string]any{"error": "too many alerts in one request", "max": ingest.MaxAlerts})
			return
		}
		tid := tenant(r)
		accepted, duplicates := 0, 0
		var rejected []map[string]any
		failed := false
		for _, e := range ingest.Events(source, p) {
			e.TenantID = tid
			markOrigin(r, &e)
			stampTrace(w, r, &e)
			_, created, err := s.Service.AcceptEvent(r.Context(), e)
			switch {
			case err == nil && created:
				accepted++
			case err == nil:
				duplicates++
			case isPayloadRefusal(err):
				rejected = append(rejected, map[string]any{"idempotency_key": e.IdempotencyKey, "error": err.Error()})
			default:
				failed = true
			}
		}
		status := 200
		if failed {
			status = 503
		}
		jsonOut(w, status, map[string]any{"source": source, "accepted": accepted, "duplicates": duplicates, "rejected": rejected, "retry": failed})
	}
}

func isPayloadRefusal(err error) bool {
	var bad *service.InvalidPayloadError
	return errors.As(err, &bad)
}

// stampTrace gives the event a trace context: the caller's traceparent when it sent a valid one,
// otherwise a fresh trace. It is stored on the event (tag "traceparent"), echoed in the response,
// and used for every outbound call made on the event's behalf.
func stampTrace(w http.ResponseWriter, r *http.Request, e *domain.Event) {
	p, ok := trace.Parse(r.Header.Get(trace.Header))
	if !ok {
		p = trace.New()
	}
	if e.Tags == nil {
		e.Tags = map[string]string{}
	}
	// A tag the client put in the body is honoured only if it is a valid traceparent.
	if own, set := e.Tags[trace.TagKey]; !set {
		e.Tags[trace.TagKey] = p.String()
	} else if _, valid := trace.Parse(own); !valid {
		e.Tags[trace.TagKey] = p.String()
	}
	w.Header().Set(trace.Header, e.Tags[trace.TagKey])
}

// sanitizeIncoming clears what only the server may decide on an event that arrives from a client:
// its id, its state, the policy it matched and any Forge decision link. Without this a caller
// could post an event already "verified", which would be proof Revati never gathered.
func sanitizeIncoming(e *domain.Event) {
	e.ID, e.State, e.PolicyID, e.ForgeDecisionRecordID = "", "", "", ""
	delete(e.Tags, domain.TagForgeDecisionRecordID)
	delete(e.Tags, domain.TagForgeDecisionPhase)
	delete(e.Tags, domain.TagOrigin)
	delete(e.Tags, domain.TagProposedBy)
	delete(e.Tags, domain.TagGroupKey)
	delete(e.Tags, domain.TagSuppressedBy)
}

// markOrigin records that an event was proposed by an agent. The tag is set here, from the
// authenticated role, never from the request body (sanitizeIncoming removed any the client sent),
// and it stays on the event, including copies made by a restart. Revati never auto-approves an
// event with this tag.
func markOrigin(r *http.Request, e *domain.Event) {
	c := claims(r)
	if c.Role != auth.RoleAgent {
		return
	}
	if e.Tags == nil {
		e.Tags = map[string]string{}
	}
	e.Tags[domain.TagOrigin] = domain.OriginAgent
	e.Tags[domain.TagProposedBy] = c.Sub
}
