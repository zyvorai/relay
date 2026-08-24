//go:build !postgres

package storefactory

import (
	"context"
	"fmt"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/config"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store"
	"github.com/hypersdk/zyvor-relay-enterprise/backend/internal/store/memory"
)

func Open(_ context.Context, cfg config.Config) (store.Store, func(), error) {
	if cfg.Storage != "memory" && cfg.Storage != "" {
		return nil, func() {}, fmt.Errorf("binary built without postgres support; use -tags postgres or RELAY_STORAGE=memory")
	}
	return memory.New(), func() {}, nil
}
