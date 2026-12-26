// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package memory

import (
	"context"
	"testing"
	"time"
)

func TestTokenRevocation(t *testing.T) {
	st := New()
	ctx := context.Background()

	revoked, err := st.IsTokenRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	if revoked {
		t.Fatal("unknown jti must not be revoked")
	}

	if err := st.RevokeToken(ctx, "jti-1", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	revoked, err = st.IsTokenRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatal(err)
	}
	if !revoked {
		t.Fatal("want revoked")
	}

	// Already-expired revocation entries stop counting as revoked.
	if err := st.RevokeToken(ctx, "jti-2", time.Now().Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	revoked, err = st.IsTokenRevoked(ctx, "jti-2")
	if err != nil {
		t.Fatal(err)
	}
	if revoked {
		t.Fatal("expired revocation entry must not count as revoked")
	}
}
