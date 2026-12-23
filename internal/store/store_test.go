package store

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

func TestSaveStoresWholeBatchOrNothing(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now()
	entry := func(key, title string) Entry {
		return Entry{Key: key, Item: feed.Item{Title: title, URL: key, PublishedAt: now}}
	}
	if err := db.Save(t.Context(), Batch{RunAt: now, Source: "A", Entries: []Entry{entry("https://a", "First version")}}); err != nil {
		t.Fatal(err)
	}

	if err := db.Save(t.Context(), Batch{RunAt: now, Source: "A", Entries: []Entry{entry("https://b", "Partial")}}); err == nil {
		t.Fatal("duplicate batch was accepted")
	}
	if err := db.Save(t.Context(), Batch{RunAt: now.Add(time.Second), Source: "A", Entries: []Entry{entry("https://a", "Edited")}}); err != nil {
		t.Fatal(err)
	}

	stories, err := db.StoriesSince(t.Context(), now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(stories) != 1 || len(stories[0].Occurrences) != 1 || stories[0].Occurrences[0].Title != "First version" {
		t.Errorf("got %+v, want only the first version of https://a", stories)
	}
}

func TestOpenUpgradesDatabaseFromFirstVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news.db")
	firstVersion, _, found := strings.Cut(schema, "CREATE TABLE IF NOT EXISTS articles")
	if !found {
		t.Fatal("schema has no articles table")
	}
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	const at = "2026-12-21T10:00:00.000Z"
	_, err = old.Exec(firstVersion + `
		INSERT INTO items VALUES (1, 'https://news.example/a', '` + at + `');
		INSERT INTO occurrences VALUES (1, 1, 'A', 'Kept', 'https://news.example/a', 'Summary', 'headline', '` + at + `', '` + at + `')`)
	if err := errors.Join(err, old.Close()); err != nil {
		t.Fatal(err)
	}

	if _, err := OpenReadOnly(t.Context(), path); !errors.Is(err, ErrOldDatabase) {
		t.Errorf("read-only open: got %v, want ErrOldDatabase", err)
	}
	db, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cutoff := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	stories, err := db.StoriesSince(t.Context(), cutoff)
	if err != nil || len(stories) != 1 || stories[0].Occurrences[0].Title != "Kept" {
		t.Errorf("got %+v, %v; want the old story", stories, err)
	}
	pending, err := db.PendingArticles(t.Context(), cutoff)
	if err != nil || len(pending) != 1 {
		t.Errorf("got %+v, %v; want the old story to be pending", pending, err)
	}
}

func TestLatestRunUsesTheLocalDate(t *testing.T) {
	original := time.Local
	t.Cleanup(func() { time.Local = original })
	time.Local = time.FixedZone("Tokyo", 9*60*60)
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runAt := time.Date(2026, 3, 9, 21, 45, 0, 0, time.UTC)
	if err := db.Save(t.Context(), Batch{RunAt: runAt, Source: "A"}); err != nil {
		t.Fatal(err)
	}
	got, _, err := db.LatestRun(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(runAt) || got.Format(time.DateOnly) != "2026-03-10" {
		t.Errorf("got %v, want March 10 in Tokyo", got)
	}
}
