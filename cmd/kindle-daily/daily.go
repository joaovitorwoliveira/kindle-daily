package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

const (
	collectWindow = 7 * 24 * time.Hour
	curateWindow  = 24 * time.Hour
)

func publishToday(ctx context.Context, settings settings, sources []feed.Source, newModel func() ai.Model, out io.Writer) error {
	if err := settings.mail.check(); err != nil {
		return err
	}
	if _, err := readProfile(settings.profile); err != nil {
		return err
	}
	step := func(name string, action func() error) error {
		fmt.Fprintf(out, "\n== %s ==\n", name)
		err := settings.retry.Do(ctx, func(err error) {
			fmt.Fprintf(out, "%s failed, next try in %s: %v\n", name, settings.retry.Pause, err)
		}, action)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}

	if err := step("collect", func() error { return collectNews(ctx, settings.db, sources, collectWindow, out) }); err != nil {
		return err
	}
	curateErr := step("curate", func() error { return curateNews(ctx, settings, newModel(), curateWindow, out) })
	if ctx.Err() != nil {
		return curateErr
	}
	sendErr := step("send", func() error { return sendEdition(ctx, settings, false, out) })
	return errors.Join(curateErr, sendErr)
}
