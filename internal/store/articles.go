package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

type ArticleStatus string

const (
	ArticleSaved    ArticleStatus = "saved"
	ArticleTooShort ArticleStatus = "too_short"
	ArticleFailed   ArticleStatus = "failed"
)

const maxArticleAttempts = 3

type PendingArticle struct {
	ItemID int64
	URL    string
}

type ArticleAttempt struct {
	ItemID    int64
	Status    ArticleStatus
	HTML      string
	Words     int
	Error     string
	FetchedAt time.Time
}

func (s *Store) PendingArticles(ctx context.Context, cutoff time.Time) ([]PendingArticle, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.item_id, (SELECT url FROM occurrences WHERE item_id = o.item_id ORDER BY id LIMIT 1)
		FROM occurrences o LEFT JOIN articles a USING (item_id)
		WHERE a.item_id IS NULL OR (a.status = ? AND a.attempts < ?)
		GROUP BY o.item_id
		HAVING MAX(COALESCE(o.published_at, o.collected_at)) >= ? AND SUM(o.text_kind = ?) = 0
		ORDER BY o.item_id`,
		ArticleFailed, maxArticleAttempts, formatTime(cutoff), feed.TextFull)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var pending []PendingArticle
	for rows.Next() {
		var p PendingArticle
		if err := rows.Scan(&p.ItemID, &p.URL); err != nil {
			return nil, err
		}
		pending = append(pending, p)
	}
	return pending, rows.Err()
}

func (s *Store) SaveArticle(ctx context.Context, a ArticleAttempt) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO articles (item_id, status, html, words, error, attempts, fetched_at)
		VALUES (?, ?, ?, ?, ?, 1, ?)
		ON CONFLICT (item_id) DO UPDATE SET
			status = excluded.status, html = excluded.html, words = excluded.words,
			error = excluded.error, attempts = attempts + 1, fetched_at = excluded.fetched_at`,
		a.ItemID, a.Status, nullable(a.HTML), a.Words, nullable(a.Error), formatTime(a.FetchedAt))
	return err
}

func nullable(s string) sql.NullString { return sql.NullString{String: s, Valid: s != ""} }
