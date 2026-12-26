// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package action

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func captureGateway(t *testing.T) (*httptest.Server, *[]map[string]any, *[]string) {
	t.Helper()
	var bodies []map[string]any
	var keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		bodies = append(bodies, b)
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"provider_id":"p1","state":"executed"}`))
	}))
	t.Cleanup(srv.Close)
	return srv, &bodies, &keys
}

func TestRollbackRequestIdentifiesItselfAndKeepsItsOwnIdempotencyKey(t *testing.T) {
	srv, bodies, keys := captureGateway(t)
	h := NewHTTPExecutor("t1", map[string]string{"farm-controller": srv.URL}, false)

	fwd := domain.ActionIntent{ID: "act_f", TenantID: "t1", EventID: "e1", Target: "farm-controller", Command: "irrigation.start", IdempotencyKey: "action/e1/start", Payload: map[string]any{"zone": "A4"}}
	comp := domain.ActionIntent{ID: "act_c", TenantID: "t1", EventID: "e1", Target: "farm-controller", Command: "irrigation.stop", IdempotencyKey: "comp/act_f", Payload: map[string]any{"zone": "A4"},
		Kind: domain.ActionKindCompensation, CompensatesActionID: "act_f"}
	for _, a := range []domain.ActionIntent{fwd, comp} {
		if _, err := h.Execute(context.Background(), a); err != nil {
			t.Fatal(err)
		}
	}

	if (*keys)[0] != "action/e1/start" || (*keys)[1] != "comp/act_f" {
		t.Fatalf("idempotency keys must differ between forward and rollback: %v", *keys)
	}
	if _, has := (*bodies)[0]["kind"]; has {
		t.Fatalf("forward requests must keep the original body shape: %v", (*bodies)[0])
	}
	if (*bodies)[1]["kind"] != "compensation" || (*bodies)[1]["compensates_action_id"] != "act_f" || (*bodies)[1]["command"] != "irrigation.stop" {
		t.Fatalf("rollback body: %v", (*bodies)[1])
	}
}
