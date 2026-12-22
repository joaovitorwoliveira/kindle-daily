// Package store keeps collected news in a SQLite file.
package store

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"time"

	_ "modernc.org/sqlite"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

//go:embed schema.sql
var schema string

// timeFormat has a fixed width, so SQLite can compare dates as text.
const timeFormat = "2006-01-02T15:04:05.000Z"

var ErrNoRuns = errors.New("nothing collected yet")

type Store struct{ db *sql.DB }

// Batch is everything one run learned from one source.
type Batch struct {
	RunAt       time.Time
	Source      string
	Err         error
	Entries     []Entry
	OutOfWindow int
	Invalid     int
}

type Entry struct {
	Key string // normalized URL
	feed.Item
}

type Fetch struct {
	Source      string
	Error       string
	New         int
	Repeated    int
	OutOfWindow int
	Invalid     int
}

// Story is one normalized URL and every source that carried it.
type Story struct {
	Occurrences []Occurrence
}

type Occurrence struct {
	Source      string
	Title       string
	URL         string
	TextKind    feed.TextKind
	PublishedAt time.Time
}

// Open opens the database for writing and creates it when needed.
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := open(path, "rwc")
	if err != nil {
		return nil, err
	}
	if _, err := db.ExecContext(ctx, schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("prepare database %s: %w", path, err)
	}
	return &Store{db}, nil
}

// OpenReadOnly opens an existing database without changing it.
func OpenReadOnly(path string) (*Store, error) {
	db, err := open(path, "ro")
	if err != nil {
		return nil, err
	}
	return &Store{db}, nil
}

func open(path, mode string) (*sql.DB, error) {
	dsn := "file:" + (&url.URL{Path: path}).EscapedPath() +
		"?mode=" + mode + "&_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func (s *Store) Close() error { return s.db.Close() }

// Save writes a batch in one transaction: a source is stored whole or not at all.
// Saving a known story again keeps its first version.
func (s *Store) Save(ctx context.Context, b Batch) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	runAt := formatTime(b.RunAt)
	newItems := 0
	for _, e := range b.Entries {
		inserted, err := tx.ExecContext(ctx,
			`INSERT INTO items (url_key, first_seen_at) VALUES (?, ?) ON CONFLICT (url_key) DO NOTHING`,
			e.Key, runAt)
		if err != nil {
			return err
		}
		n, err := inserted.RowsAffected()
		if err != nil {
			return err
		}
		newItems += int(n)
		published := sql.NullString{String: formatTime(e.PublishedAt), Valid: !e.PublishedAt.IsZero()}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO occurrences (item_id, source, title, url, text, text_kind, published_at, collected_at)
			SELECT id, ?, ?, ?, ?, ?, ?, ? FROM items WHERE url_key = ?
			ON CONFLICT (item_id, source) DO NOTHING`,
			b.Source, e.Title, e.URL, e.Text, e.TextKind(), published, runAt, e.Key); err != nil {
			return err
		}
	}

	var fetchError sql.NullString
	if b.Err != nil {
		fetchError = sql.NullString{String: b.Err.Error(), Valid: true}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO fetches (run_at, source, error, new_items, repeated, out_of_window, invalid)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		runAt, b.Source, fetchError, newItems, len(b.Entries)-newItems, b.OutOfWindow, b.Invalid); err != nil {
		return err
	}
	return tx.Commit()
}

// LatestRun returns when the last run started and what happened to each source.
func (s *Store) LatestRun(ctx context.Context) (time.Time, []Fetch, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT run_at, source, COALESCE(error, ''), new_items, repeated, out_of_window, invalid
		FROM fetches WHERE run_at = (SELECT MAX(run_at) FROM fetches)`)
	if err != nil {
		return time.Time{}, nil, err
	}
	defer rows.Close()
	var runAt string
	var fetches []Fetch
	for rows.Next() {
		var f Fetch
		if err := rows.Scan(&runAt, &f.Source, &f.Error, &f.New, &f.Repeated, &f.OutOfWindow, &f.Invalid); err != nil {
			return time.Time{}, nil, err
		}
		fetches = append(fetches, f)
	}
	if err := rows.Err(); err != nil {
		return time.Time{}, nil, err
	}
	if len(fetches) == 0 {
		return time.Time{}, nil, ErrNoRuns
	}
	at, err := time.Parse(timeFormat, runAt)
	return at, fetches, err
}

// StoriesSince returns recent stories, newest first. A story without a date
// counts from the moment it was collected.
func (s *Store) StoriesSince(ctx context.Context, cutoff time.Time) ([]Story, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH recent AS (
			SELECT item_id, MAX(COALESCE(published_at, collected_at)) AS latest
			FROM occurrences GROUP BY item_id
		)
		SELECT o.item_id, o.source, o.title, o.url, o.text_kind, COALESCE(o.published_at, '')
		FROM occurrences o JOIN recent r USING (item_id)
		WHERE r.latest >= ?
		ORDER BY r.latest DESC, o.item_id, o.source`, formatTime(cutoff))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stories []Story
	var current int64
	for rows.Next() {
		var id int64
		var o Occurrence
		var published string
		if err := rows.Scan(&id, &o.Source, &o.Title, &o.URL, &o.TextKind, &published); err != nil {
			return nil, err
		}
		if published != "" {
			if o.PublishedAt, err = time.Parse(timeFormat, published); err != nil {
				return nil, err
			}
		}
		if len(stories) == 0 || id != current {
			stories = append(stories, Story{})
			current = id
		}
		last := &stories[len(stories)-1]
		last.Occurrences = append(last.Occurrences, o)
	}
	return stories, rows.Err()
}

func formatTime(t time.Time) string { return t.UTC().Format(timeFormat) }
