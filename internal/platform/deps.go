package platform

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Ashrjz/mlpipe/internal/config"
)

// Deps bundles the clients every service needs.
type Deps struct {
	Postgres *pgxpool.Pool
	MinIO    *MinIO
	RabbitMQ *RabbitMQ
}

func NewDeps(ctx context.Context, cfg config.Config) (*Deps, error) {
	pg, err := NewPostgres(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("postgres: %w", err)
	}
	mc, err := NewMinIO(cfg)
	if err != nil {
		pg.Close()
		return nil, fmt.Errorf("minio: %w", err)
	}
	return &Deps{Postgres: pg, MinIO: mc, RabbitMQ: NewRabbitMQ(cfg)}, nil
}

func (d *Deps) Close() {
	d.Postgres.Close()
}

// Checks returns the readiness checks, keyed by the name shown in /readyz.
func (d *Deps) Checks() map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"postgres": d.Postgres.Ping,
		"minio":    d.MinIO.Ping,
		"rabbitmq": d.RabbitMQ.Ping,
	}
}
