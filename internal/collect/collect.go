// Package collect coordinates one collection run.
package collect

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const (
	maxConcurrent = 3
	sourceTimeout = 15 * time.Second
)

type FetchFunc func(context.Context, feed.Source) ([]feed.Item, error)

type result struct {
	source feed.Source
	items  []feed.Item
	err    error
}

// Run fetches every source and saves each one as soon as it arrives.
// A failed source is recorded and does not stop the others.
func Run(ctx context.Context, db *store.Store, sources []feed.Source, fetch FetchFunc, window time.Duration) error {
	startedAt := time.Now()
	failed := 0
	for r := range fetchAll(ctx, sources, fetch) {
		// An interrupted run is not a source failure, so it is not recorded as one.
		if ctx.Err() != nil {
			return ctx.Err()
		}
		batch := newBatch(r, startedAt, window)
		if r.err != nil {
			failed++
		}
		if err := db.Save(ctx, batch); err != nil {
			return fmt.Errorf("save %s: %w", r.source.Name, err)
		}
	}
	if failed == len(sources) {
		return errors.New("every source failed")
	}
	return nil
}

// fetchAll runs up to maxConcurrent downloads at once. Goroutines only
// download. The caller reads the channel alone, so SQLite has a single writer.
func fetchAll(ctx context.Context, sources []feed.Source, fetch FetchFunc) <-chan result {
	results := make(chan result, len(sources))
	slots := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for _, source := range sources {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			fetchCtx, cancel := context.WithTimeout(ctx, sourceTimeout)
			defer cancel()
			items, err := fetch(fetchCtx, source)
			results <- result{source: source, items: items, err: err}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}

func newBatch(r result, startedAt time.Time, window time.Duration) store.Batch {
	batch := store.Batch{RunAt: startedAt, Source: r.source.Name, Err: r.err}
	cutoff := startedAt.Add(-window)
	for _, item := range r.items {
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
