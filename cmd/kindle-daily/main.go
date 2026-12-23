package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	paths := paths{
		db:       envOr("KINDLE_DAILY_DB", "kindle-daily.db"),
		editions: envOr("KINDLE_DAILY_EDITIONS", "editions"),
	}
	if err := run(ctx, os.Args[1:], paths, feed.Sources, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
