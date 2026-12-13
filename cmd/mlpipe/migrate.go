package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Ashrjz/mlpipe/internal/config"
	"github.com/Ashrjz/mlpipe/internal/migrations"
)

func runMigrate(args []string) func(context.Context, config.Config) error {
	return func(ctx context.Context, cfg config.Config) error {
		if len(args) != 1 {
			return errors.New("usage: mlpipe migrate <up|down|version>")
		}

		switch args[0] {
		case "up":
			if err := migrations.Up(cfg.DatabaseURL); err != nil {
				return err
			}
			slog.InfoContext(ctx, "migrations applied")
		case "down":
			if err := migrations.Down(cfg.DatabaseURL); err != nil {
				return err
			}
			slog.InfoContext(ctx, "rolled back one migration")
		case "version":
			v, dirty, err := migrations.Version(cfg.DatabaseURL)
			if err != nil {
				return err
			}
			slog.InfoContext(ctx, "migration version", "version", v, "dirty", dirty)
		default:
			return fmt.Errorf("unknown migrate command %q (want up, down or version)", args[0])
		}
		return nil
	}
}
