package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

const usage = "usage: kindle-daily <collect|preview> [-days N]"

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
