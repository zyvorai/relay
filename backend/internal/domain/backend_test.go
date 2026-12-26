// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package domain_test

import (
	"testing"

	"github.com/zyvorai/zyvor-revati/backend/internal/domain"
)

func TestNormalizeDecisionBackend(t *testing.T) {
	if domain.NormalizeDecisionBackend("") != domain.DecisionBackendNative {
		t.Fatal("empty → native")
	}
	if domain.NormalizeDecisionBackend("FORGE") != domain.DecisionBackendForge {
		t.Fatal("FORGE → forge")
	}
	if domain.NormalizeDecisionBackend("weird") != domain.DecisionBackendNative {
		t.Fatal("unknown → native")
	}
}
