package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/collect"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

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

func printFetches(out io.Writer, sources []feed.Source, fetches []store.Fetch) {
	bySource := map[string]store.Fetch{}
	for _, f := range fetches {
		bySource[f.Source] = f
	}
	for _, source := range sources {
		f, ok := bySource[source.Name]
		switch {
		case !ok:
			fmt.Fprintf(out, "%s: not collected in this run\n", source.Name)
		case f.Error != "":
			fmt.Fprintf(out, "%s: FAILED: %s\n", source.Name, clean(f.Error))
		default:
			fmt.Fprintf(out, "%s: %d new, %d repeated, %d out of window, %d invalid\n",
				source.Name, f.New, f.Repeated, f.OutOfWindow, f.Invalid)
		}
	}
}
