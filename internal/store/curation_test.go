package store

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

func TestCandidatesLeaveOutPublishedAndWeakStories(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runAt := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	publishedAt := runAt.Add(-time.Hour)
	batch := Batch{RunAt: runAt, Source: "Blog"}
	for _, title := range []string{"new", "good", "weak", "published", "weak today"} {
		url := "https://blog/" + title
		batch.Entries = append(batch.Entries, Entry{Key: url, Item: feed.Item{Title: title, URL: url, Text: "<p>Text</p>", PublishedAt: publishedAt}})
	}
	if err := db.Save(t.Context(), batch); err != nil {
		t.Fatal(err)
	}
	const yesterday, today = "2026-12-23", "2026-12-24"
	list := func() []Candidate {
		t.Helper()
		candidates, err := db.Candidates(t.Context(), runAt.AddDate(0, 0, -7), today, 7)
		if err != nil {
			t.Fatal(err)
		}
		return candidates
	}
	ids := map[string]int64{}
	for _, candidate := range list() {
		ids[candidate.Title] = candidate.ItemID
		if !candidate.LatestAt.Equal(publishedAt) {
			t.Errorf("%s is from %s, want %s", candidate.Title, candidate.LatestAt, publishedAt)
		}
	}
	review := func(edition, title string, score int) {
		t.Helper()
		if err := db.SaveReviews(t.Context(), edition, []Review{{ItemID: ids[title], Score: score}}); err != nil {
			t.Fatal(err)
		}
	}
	review(yesterday, "good", 7)
	review(yesterday, "weak", 6)
	review(yesterday, "published", 9)
	review(today, "weak today", 2)
	if err := db.SaveSummary(t.Context(), yesterday, Summary{ItemID: ids["published"]}); err != nil {
		t.Fatal(err)
	}
	var titles []string
	for _, candidate := range list() {
		titles = append(titles, candidate.Title)
	}
	if want := []string{"new", "good", "weak today"}; !slices.Equal(titles, want) {
		t.Errorf("got %v, want %v", titles, want)
	}
}

func TestDiagramsFollowTheirStoryIntoTheEdition(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runAt := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	batch := Batch{RunAt: runAt, Source: "Blog"}
	for _, title := range []string{"with", "without"} {
		url := "https://blog/" + title
		batch.Entries = append(batch.Entries, Entry{Key: url, Item: feed.Item{Title: title, URL: url, PublishedAt: runAt}})
	}
	if err := db.Save(t.Context(), batch); err != nil {
		t.Fatal(err)
	}
	const edition = "2026-12-24"
	want := []Diagram{{AfterParagraph: 3, Description: "Last", PNG: []byte("c")}, {AfterParagraph: 1, PNG: []byte("a")}}
	candidates, err := db.Candidates(t.Context(), runAt, edition, 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, candidate := range candidates {
		summary := Summary{ItemID: candidate.ItemID, Headline: candidate.Title}
		if candidate.Title == "with" {
			summary.Diagrams = want
		}
		if err := db.SaveReviews(t.Context(), edition, []Review{{ItemID: candidate.ItemID, Score: 8}}); err != nil {
			t.Fatal(err)
		}
		if err := db.SaveSummary(t.Context(), edition, summary); err != nil {
			t.Fatal(err)
		}
	}
	stories, err := db.EditionStories(t.Context(), edition)
	if err != nil || len(stories) != 2 {
		t.Fatalf("got %d stories, %v", len(stories), err)
	}
	for _, story := range stories {
		if story.Headline == "with" && !reflect.DeepEqual(story.Diagrams, want) || story.Headline == "without" && story.Diagrams != nil {
			t.Errorf("%s: got diagrams %+v", story.Headline, story.Diagrams)
		}
	}
}
