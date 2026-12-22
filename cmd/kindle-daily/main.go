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
	path := os.Getenv("KINDLE_DAILY_DB")
	if path == "" {
		path = "kindle-daily.db"
	}
	if err := run(ctx, os.Args[1:], path, feed.Sources, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
