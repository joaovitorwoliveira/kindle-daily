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

const usage = "usage: kindle-daily <collect|curate|preview> [-days N] | kindle-daily epub | kindle-daily send [-again]"

type settings struct {
	db       string
	editions string
	profile  string
	mail     mailSettings
}

func run(ctx context.Context, args []string, settings settings, sources []feed.Source, newModel func() ai.Model, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch {
	case args[0] == "epub" && len(args) == 1:
		return createEdition(ctx, settings, out)
	case args[0] == "send" && len(args) == 1:
		return sendEdition(ctx, settings, false, out)
	case args[0] == "send" && len(args) == 2 && args[1] == "-again":
		return sendEdition(ctx, settings, true, out)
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
		return curateNews(ctx, settings, newModel(), window, out)
	case "preview":
		return previewNews(ctx, settings.db, sources, window, out)
	default:
		return errors.New(usage)
	}
}
