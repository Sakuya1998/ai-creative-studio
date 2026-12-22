package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/Sakuya1998/ai-creative-studio/apps/control/internal/config"
	"github.com/Sakuya1998/ai-creative-studio/apps/control/internal/controlplane"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("control plane stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen on CONTROL_HTTP_ADDR: %w", err)
	}

	slog.Info("control plane listening", "addr", listener.Addr().String())
	return controlplane.New().Run(ctx, listener)
}
