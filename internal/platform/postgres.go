package platform

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ashrjz/mlpipe/internal/config"
)

// NewPostgres creates a pool. It connects lazily, so this succeeds even
// when the database is down.
func NewPostgres(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return pgxpool.New(ctx, cfg.DatabaseURL)
}
