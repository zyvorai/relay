// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build postgres

package storefactory

import (
	"context"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
	pg "github.com/zyvorai/zyvor-revati/backend/internal/store/postgres"
)

func Open(ctx context.Context, cfg config.Config) (store.Store, func(), error) {
	if cfg.Storage == "memory" {
		return memory.New(), func() {}, nil
	}
	return pg.Open(ctx, cfg.DatabaseURL)
}
