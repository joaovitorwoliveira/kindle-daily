package collect

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/article"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func openWithItems(t *testing.T, path string, items ...feed.Item) *store.Store {
	t.Helper()
	db, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	fetch := func(context.Context, feed.Source) ([]feed.Item, error) { return items, nil }
	if err := Run(t.Context(), db, []feed.Source{{Name: "A"}}, fetch, 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestOnlyPendingArticlesAreFetched(t *testing.T) {
	const (
		long    = "https://news.example/long"
		short   = "https://news.example/short"
		broken  = "https://news.example/broken"
		inFeed  = "https://news.example/in-feed"
		expired = "https://news.example/expired"
	)
	now := time.Now()
	db := openWithItems(t, filepath.Join(t.TempDir(), "news.db"),
		feed.Item{URL: long, Text: "Summary", PublishedAt: now},
		feed.Item{URL: short, Text: "Summary", PublishedAt: now},
		feed.Item{URL: broken, Text: "Summary", PublishedAt: now},
		feed.Item{URL: inFeed, Text: strings.Repeat("word ", 100), PublishedAt: now},
		feed.Item{URL: expired, Text: "Summary", PublishedAt: now.Add(-8 * 24 * time.Hour)})
	defer db.Close()

	results := map[string]article.Article{
		long:  {HTML: "<p>Whole article</p>", Words: 100},
		short: {HTML: "<p>Short article</p>", Words: 99},
	}
	for run, want := range []struct {
		requested []string
		counts    string
	}{
		{[]string{broken, long, short}, "1 saved, 1 too short, 1 failed"},
		{[]string{broken}, "0 saved, 0 too short, 1 failed"},
		{[]string{broken}, "0 saved, 0 too short, 1 failed"},
		{nil, "0 saved, 0 too short, 0 failed"},
	} {
		requests := make(chan string, 5)
		counts, err := Articles(t.Context(), db, func(_ context.Context, address string) (article.Article, error) {
			requests <- address
			if a, ok := results[address]; ok {
				return a, nil
			}
			return article.Article{}, errors.New("unavailable")
		}, now.Add(-7*24*time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		close(requests)
		var requested []string
		for address := range requests {
			requested = append(requested, address)
		}
		slices.Sort(requested)
		if !slices.Equal(requested, want.requested) {
			t.Errorf("run %d requested %v, want %v", run+1, requested, want.requested)
		}
		got := fmt.Sprintf("%d saved, %d too short, %d failed", counts[store.ArticleSaved], counts[store.ArticleTooShort], counts[store.ArticleFailed])
		if got != want.counts {
			t.Errorf("run %d: got %s, want %s", run+1, got, want.counts)
		}
	}
}

func TestSilentPagesTimeOutWithAtMostThreeAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news.db")
	synctest.Test(t, func(t *testing.T) {
		var items []feed.Item
		for i := range 6 {
			items = append(items, feed.Item{URL: fmt.Sprintf("https://news.example/%d", i), PublishedAt: time.Now()})
		}
		db := openWithItems(t, path, items...)
		defer db.Close()
		var active, peak atomic.Int32
		silent := func(ctx context.Context, _ string) (article.Article, error) {
			peak.Store(max(peak.Load(), active.Add(1)))
			defer active.Add(-1)
			<-ctx.Done()
			return article.Article{}, ctx.Err()
		}

		start := time.Now()
		counts, err := Articles(t.Context(), db, silent, start.Add(-time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		if peak.Load() != 3 || time.Since(start) != 30*time.Second || counts[store.ArticleFailed] != 6 {
			t.Errorf("peak %d, took %s, %d failed; want 3, 30s, 6", peak.Load(), time.Since(start), counts[store.ArticleFailed])
		}
	})
}

func TestInterruptedRunDoesNotUseUpAttempts(t *testing.T) {
	db := openWithItems(t, filepath.Join(t.TempDir(), "news.db"), feed.Item{URL: "https://news.example/a", PublishedAt: time.Now()})
	defer db.Close()
	cutoff := time.Now().Add(-time.Hour)
	for range 4 {
		ctx, cancel := context.WithCancel(t.Context())
		_, err := Articles(ctx, db, func(ctx context.Context, _ string) (article.Article, error) {
			cancel()
			return article.Article{}, ctx.Err()
		}, cutoff)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v, want context.Canceled", err)
		}
	}
	counts, err := Articles(t.Context(), db, func(context.Context, string) (article.Article, error) {
		return article.Article{HTML: "<p>Whole article</p>", Words: 100}, nil
	}, cutoff)
	if err != nil || counts[store.ArticleSaved] != 1 {
		t.Errorf("got %v, %v; want the article saved", counts, err)
	}
}
