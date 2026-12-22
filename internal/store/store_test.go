package store

import (
	"path/filepath"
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

	// The same source cannot be recorded twice in one run, so this fails after its entry is inserted.
	if err := db.Save(t.Context(), Batch{RunAt: now, Source: "A", Entries: []Entry{entry("https://b", "Partial")}}); err == nil {
		t.Fatal("duplicate batch was accepted")
	}
	// A later run may bring edited text. The first version stays.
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
