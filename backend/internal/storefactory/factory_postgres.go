//go:build postgres

package storefactory

import (
	"context"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/config"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store/memory"
	pg "github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store/postgres"
)

func Open(ctx context.Context, cfg config.Config) (store.Store, func(), error) {
	if cfg.Storage == "memory" {
		return memory.New(), func() {}, nil
	}
	return pg.Open(ctx, cfg.DatabaseURL)
}
