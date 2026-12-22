package collect

import (
	"context"
	"fmt"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/article"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

type FetchArticleFunc func(ctx context.Context, address string) (article.Article, error)

type ArticleCounts map[store.ArticleStatus]int

func Articles(ctx context.Context, db *store.Store, fetch FetchArticleFunc, cutoff time.Time) (ArticleCounts, error) {
	pending, err := db.PendingArticles(ctx, cutoff)
	if err != nil {
		return nil, err
	}
	fetchPending := func(ctx context.Context, p store.PendingArticle) (article.Article, error) {
		return fetch(ctx, p.URL)
	}
	counts := ArticleCounts{}
	for r := range fetchAll(ctx, pending, fetchPending) {
		if ctx.Err() != nil {
			return counts, ctx.Err()
		}
		attempt := newArticleAttempt(r)
		if err := db.SaveArticle(ctx, attempt); err != nil {
			return counts, fmt.Errorf("save article %s: %w", r.input.URL, err)
		}
		counts[attempt.Status]++
	}
	return counts, nil
}

func newArticleAttempt(r result[store.PendingArticle, article.Article]) store.ArticleAttempt {
	attempt := store.ArticleAttempt{ItemID: r.input.ItemID, Words: r.output.Words, FetchedAt: time.Now()}
	switch {
	case r.err != nil:
		attempt.Status = store.ArticleFailed
		attempt.Error = r.err.Error()
	case r.output.Words < feed.FullTextWords:
		attempt.Status = store.ArticleTooShort
	default:
		attempt.Status = store.ArticleSaved
		attempt.HTML = r.output.HTML
	}
	return attempt
}
