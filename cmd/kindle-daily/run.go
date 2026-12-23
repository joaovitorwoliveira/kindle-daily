package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

const usage = "usage: kindle-daily <collect|curate|preview> [-days N] | kindle-daily epub"

type settings struct {
	db       string
	editions string
	profile  string
}

func run(ctx context.Context, args []string, settings settings, sources []feed.Source, model ai.Model, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] == "epub" {
		if len(args) > 1 {
			return errors.New(usage)
		}
		return createEdition(ctx, settings, out)
	}
	defaultDays := 7
	if args[0] == "curate" {
		defaultDays = 1
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	days := flags.Int("days", defaultDays, "")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 || *days < 1 {
		return errors.New(usage)
	}
	window := time.Duration(*days) * 24 * time.Hour

	switch args[0] {
	case "collect":
		return collectNews(ctx, settings.db, sources, window, out)
	case "curate":
		return curateNews(ctx, settings, model, window, out)
	case "preview":
		return previewNews(ctx, settings.db, sources, window, out)
	default:
		return errors.New(usage)
	}
}
