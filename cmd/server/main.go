package main

import (
	"context"
	"github.com/artykzxc/quiz-nexus/internal/app"
	"github.com/artykzxc/quiz-nexus/internal/config"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, config.Default(), logger); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
