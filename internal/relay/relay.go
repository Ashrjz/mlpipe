package relay

import (
	"context"
	"log/slog"
	"time"

	"github.com/Ashrjz/mlpipe/internal/config"
	"github.com/Ashrjz/mlpipe/internal/health"
	"github.com/Ashrjz/mlpipe/internal/platform"
)

func Run(ctx context.Context, cfg config.Config) error {
	deps, err := platform.NewDeps(ctx, cfg)
	if err != nil {
		return err
	}
	defer deps.Close()

	slog.InfoContext(ctx, "relay starting")
	checker := health.New(2*time.Second, deps.Checks())
	err = checker.Serve(ctx, cfg.AdminAddr)
	slog.InfoContext(ctx, "relay stopping")
	return err
}
