package collect

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

type FetchFunc func(context.Context, feed.Source) ([]feed.Item, error)

func Run(ctx context.Context, db *store.Store, sources []feed.Source, fetch FetchFunc, window time.Duration) error {
	startedAt := time.Now()
	failed := 0
	for r := range fetchAll(ctx, sources, fetch) {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		batch := newBatch(r, startedAt, window)
		if r.err != nil {
			failed++
		}
		if err := db.Save(ctx, batch); err != nil {
			return fmt.Errorf("save %s: %w", r.input.Name, err)
		}
	}
	if failed == len(sources) {
		return errors.New("every source failed")
	}
	return nil
}

func newBatch(r result[feed.Source, []feed.Item], startedAt time.Time, window time.Duration) store.Batch {
	batch := store.Batch{RunAt: startedAt, Source: r.input.Name, Err: r.err}
	cutoff := startedAt.Add(-window)
	for _, item := range r.output {
		key, err := normalizeURL(item.URL)
		if err != nil {
			batch.Invalid++
			continue
		}
		if !item.PublishedAt.IsZero() && item.PublishedAt.Before(cutoff) {
			batch.OutOfWindow++
			continue
		}
		batch.Entries = append(batch.Entries, store.Entry{Key: key, Item: item})
	}
	return batch
}
