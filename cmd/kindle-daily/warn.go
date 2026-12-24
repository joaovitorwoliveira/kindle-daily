package main

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/mail"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func warnReader(ctx context.Context, settings settings, startedAt time.Time, problem error, out io.Writer) error {
	notice := mail.Notice{
		Name:     settings.newspaper.Name,
		Language: settings.newspaper.Language,
		Date:     startedAt,
		OnKindle: reachedKindle(ctx, settings.db, startedAt),
		Problem:  problem.Error(),
	}
	page, err := notice.HTML()
	if err != nil {
		return err
	}
	message := mail.Message{To: settings.mail.reader, Subject: notice.Subject(), HTML: page}
	err = settings.retry.Do(ctx, func(err error) {
		fmt.Fprintf(out, "warning failed, next try in %s: %v\n", settings.retry.Pause, err)
	}, func() error { return settings.mail.account().Send(ctx, message) })
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "The reader was warned by email")
	return nil
}

func reachedKindle(ctx context.Context, path string, day time.Time) bool {
	db, err := openCollected(ctx, path)
	if err != nil {
		return false
	}
	defer db.Close()
	delivered, err := db.Delivered(ctx, day.Format(time.DateOnly), store.TargetKindle)
	return err == nil && delivered
}
