package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/config"
	"github.com/joaovitorwoliveira/kindle-daily/internal/schedule"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := start(ctx, os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func start(ctx context.Context, args []string) error {
	newspaper, err := config.Read(envOr("KINDLE_DAILY_CONFIG", "config/newspaper.toml"))
	if err != nil {
		return err
	}
	return run(ctx, args, settings{
		newspaper: newspaper,
		db:        envOr("KINDLE_DAILY_DB", "kindle-daily.db"),
		editions:  envOr("KINDLE_DAILY_EDITIONS", "editions"),
		profile:   envOr("KINDLE_DAILY_PROFILE", "config/profile.md"),
		mail: mailSettings{
			server:   envOr("KINDLE_DAILY_SMTP_SERVER", "smtp.gmail.com:587"),
			address:  os.Getenv("KINDLE_DAILY_SMTP_ADDRESS"),
			password: os.Getenv("KINDLE_DAILY_SMTP_PASSWORD"),
			kindle:   os.Getenv("KINDLE_DAILY_KINDLE_ADDRESS"),
			reader:   envOr("KINDLE_DAILY_READER_ADDRESS", os.Getenv("KINDLE_DAILY_SMTP_ADDRESS")),
		},
		retry: schedule.Retry{Attempts: 3, Pause: 5 * time.Minute},
	}, newModel, os.Stdout)
}

func newModel() ai.Model {
	return ai.NewFallback(
		ai.Antigravity{Model: envOr("KINDLE_DAILY_GEMINI_MODEL", "gemini-4-neon-medium")},
		ai.Claude{Model: envOr("KINDLE_DAILY_CLAUDE_MODEL", "claude-sonnet-5-6")},
	)
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
