package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/config"
	"github.com/joaovitorwoliveira/kindle-daily/internal/schedule"
)

const usage = "usage: kindle-daily <collect|curate|preview> [-days N] | kindle-daily ai | kindle-daily epub | kindle-daily send [-again] | kindle-daily daily [-at HH:MM]"

type settings struct {
	newspaper config.Newspaper
	db        string
	editions  string
	profile   string
	mail      mailSettings
	retry     schedule.Retry
}

func run(ctx context.Context, args []string, settings settings, newModel func() ai.Model, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch {
	case args[0] == "ai" && len(args) == 1:
		return listAI(settings.newspaper.AI, out)
	case args[0] == "epub" && len(args) == 1:
		return createEdition(ctx, settings, out)
	case args[0] == "send" && len(args) == 1:
		return sendEdition(ctx, settings, false, out)
	case args[0] == "send" && len(args) == 2 && args[1] == "-again":
		return sendEdition(ctx, settings, true, out)
	case args[0] == "daily" && len(args) == 1:
		return publishToday(ctx, settings, newModel, out)
	case args[0] == "daily" && len(args) == 3 && args[1] == "-at":
		return publishEveryDay(ctx, args[2], settings, newModel, out)
	}
	defaultWindow := collectWindow
	if args[0] == "curate" {
		defaultWindow = curateWindow
	}
	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	days := flags.Int("days", int(defaultWindow/(24*time.Hour)), "")
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 || *days < 1 {
		return errors.New(usage)
	}
	window := time.Duration(*days) * 24 * time.Hour

	switch args[0] {
	case "collect":
		return collectNews(ctx, settings.db, settings.newspaper.Sources, window, out)
	case "curate":
		return curateNews(ctx, settings, newModel(), window, out)
	case "preview":
		return previewNews(ctx, settings.db, settings.newspaper.Sources, window, out)
	default:
		return errors.New(usage)
	}
}
