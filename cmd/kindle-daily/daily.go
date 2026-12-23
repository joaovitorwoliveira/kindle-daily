package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/schedule"
)

const (
	collectWindow = 7 * 24 * time.Hour
	curateWindow  = 24 * time.Hour
)

func publishToday(ctx context.Context, settings settings, newModel func() ai.Model, out io.Writer) error {
	if err := checkDaily(settings); err != nil {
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

	if err := step("collect", func() error { return collectNews(ctx, settings.db, settings.newspaper.Sources, collectWindow, out) }); err != nil {
		return err
	}
	curateErr := step("curate", func() error { return curateNews(ctx, settings, newModel(), curateWindow, out) })
	if ctx.Err() != nil {
		return curateErr
	}
	sendErr := step("send", func() error { return sendEdition(ctx, settings, false, out) })
	return errors.Join(curateErr, sendErr)
}

func publishEveryDay(ctx context.Context, clockText string, settings settings, newModel func() ai.Model, out io.Writer) error {
	at, err := schedule.ParseClock(clockText)
	if err != nil {
		return err
	}
	if err := checkDaily(settings); err != nil {
		return err
	}
	schedule.Daily(ctx, at,
		func(next time.Time) {
			fmt.Fprintf(out, "Next edition: %s\n", next.Format("Monday, January 2 at 15:04 (MST -07:00)"))
		},
		func(ctx context.Context) {
			publishOrWarn(ctx, settings, newModel, out)
		})
	return nil
}

func publishOrWarn(ctx context.Context, settings settings, newModel func() ai.Model, out io.Writer) {
	startedAt := time.Now()
	problem := publishToday(ctx, settings, newModel, out)
	if problem == nil {
		return
	}
	fmt.Fprintln(out, "error:", problem)
	if ctx.Err() != nil {
		return
	}
	if err := warnReader(ctx, settings, startedAt, problem, out); err != nil {
		fmt.Fprintln(out, "error: warn the reader:", err)
	}
}

func checkDaily(settings settings) error {
	if err := settings.mail.check(); err != nil {
		return err
	}
	_, err := readProfile(settings.profile)
	return err
}
