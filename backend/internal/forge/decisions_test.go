// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package forge_test

import (
	"context"
	"errors"
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/forge"
)

func TestMockCreateIdempotent(t *testing.T) {
	m := forge.NewMock()
	a, err := m.Create(context.Background(), forge.CreateRequest{Summary: "s", ClientRequestID: "revati/t/e/approve"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.Create(context.Background(), forge.CreateRequest{Summary: "s2", ClientRequestID: "revati/t/e/approve"})
	if err != nil {
		t.Fatal(err)
	}
	if a.ID != b.ID {
		t.Fatalf("idempotent create diverged %s vs %s", a.ID, b.ID)
	}
	if len(m.Creates) != 2 {
		t.Fatalf("want 2 create calls, got %d", len(m.Creates))
	}
}

func TestRecordApprovedRejected(t *testing.T) {
	open := forge.Record{Phase: "Open", Decision: ""}
	if open.Approved() || open.Rejected() {
		t.Fatal("open record must not approve or reject")
	}
	ok := forge.Record{Phase: "Frozen", Decision: "Approved"}
	if !ok.Approved() || ok.Rejected() {
		t.Fatal("Approved freeze")
	}
	no := forge.Record{Phase: "Frozen", Decision: "Rejected"}
	if no.Approved() || !no.Rejected() {
		t.Fatal("Rejected freeze")
	}
	noted := forge.Record{Phase: "Frozen", Decision: "Noted"}
	if noted.Approved() || !noted.Rejected() {
		t.Fatal("Noted must not authorize act")
	}
}

func TestClientUnconfigured(t *testing.T) {
	c := forge.NewClient("", "")
	if c.Configured() {
		t.Fatal("empty base URL must not be configured")
	}
	_, err := c.Create(context.Background(), forge.CreateRequest{})
	if err == nil {
		t.Fatal("expected error")
	}
	_ = errors.New("ok")
}
