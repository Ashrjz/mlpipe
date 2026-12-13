package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Ashrjz/mlpipe/internal/api"
	"github.com/Ashrjz/mlpipe/internal/config"
	"github.com/Ashrjz/mlpipe/internal/logging"
	"github.com/Ashrjz/mlpipe/internal/relay"
	"github.com/Ashrjz/mlpipe/internal/worker"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: mlpipe <api|relay|worker|migrate>")
		os.Exit(2)
	}

	var run func(context.Context, config.Config) error
	switch os.Args[1] {
	case "api":
		run = api.Run
	case "relay":
		run = relay.Run
	case "worker":
		run = worker.Run
	case "migrate":
		run = runMigrate(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	logging.Setup(os.Args[1], cfg.LogLevel)
	slog.InfoContext(ctx, "config loaded", "config", cfg)

	if err := run(ctx, cfg); err != nil {
		slog.Error("exited with error", "err", err)
		os.Exit(1)
	}
}
