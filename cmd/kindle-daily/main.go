// Command kindle-daily collects AI and engineering news into a local database.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/collect"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const usage = "usage: kindle-daily <collect|preview> [-days N]"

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

func run(ctx context.Context, args []string, path string, sources []feed.Source, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	days := flags.Int("days", 7, "")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 || *days < 1 {
		return errors.New(usage)
	}
	window := time.Duration(*days) * 24 * time.Hour

	switch args[0] {
	case "collect":
		return collectNews(ctx, path, sources, window, out)
	case "preview":
		return previewNews(ctx, path, sources, window, out)
	default:
		return errors.New(usage)
	}
}

func collectNews(ctx context.Context, path string, sources []feed.Source, window time.Duration, out io.Writer) error {
	db, err := store.Open(ctx, path)
	if err != nil {
		return err
	}
	defer db.Close()
	runErr := collect.Run(ctx, db, sources, feed.Fetch, window)
	if ctx.Err() != nil {
		return runErr
	}
	_, fetches, err := db.LatestRun(ctx)
	if err != nil {
		return errors.Join(runErr, err)
	}
	printFetches(out, sources, fetches)
	return runErr
}

func previewNews(ctx context.Context, path string, sources []feed.Source, window time.Duration, out io.Writer) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: run \"kindle-daily collect\" first", store.ErrNoRuns)
	}
	db, err := store.OpenReadOnly(path)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, fetches, err := db.LatestRun(ctx)
	if err != nil {
		return err
	}
	stories, err := db.StoriesSince(ctx, runAt.Add(-window))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Last collection: %s\n\n", runAt.Format("2006-01-02 15:04 UTC"))
	printFetches(out, sources, fetches)
	printStories(out, stories)
	return nil
}
