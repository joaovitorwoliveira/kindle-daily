package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	settings := settings{
		db:       envOr("KINDLE_DAILY_DB", "kindle-daily.db"),
		editions: envOr("KINDLE_DAILY_EDITIONS", "editions"),
		profile:  envOr("KINDLE_DAILY_PROFILE", "config/profile.md"),
	}
	model := ai.NewFallback(
		ai.Antigravity{Model: envOr("KINDLE_DAILY_GEMINI_MODEL", "gemini-4-neon-medium")},
		ai.Claude{Model: envOr("KINDLE_DAILY_CLAUDE_MODEL", "claude-sonnet-5-6")},
	)
	if err := run(ctx, os.Args[1:], settings, feed.Sources, model, os.Stdout); err != nil {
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
