// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

//go:build !postgres

package storefactory

import (
	"context"
	"fmt"
	"github.com/zyvorai/zyvor-revati/backend/internal/config"
	"github.com/zyvorai/zyvor-revati/backend/internal/store"
	"github.com/zyvorai/zyvor-revati/backend/internal/store/memory"
)

func Open(_ context.Context, cfg config.Config) (store.Store, func(), error) {
	if cfg.Storage != "memory" && cfg.Storage != "" {
		return nil, func() {}, fmt.Errorf("binary built without postgres support; use -tags postgres or REVATI_STORAGE=memory")
	}
	return memory.New(), func() {}, nil
}
