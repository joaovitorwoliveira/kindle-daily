package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func readPages(t *testing.T, path string) string {
	t.Helper()
	archive, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	var pages strings.Builder
	for _, entry := range archive.File {
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.Copy(&pages, reader); err != nil {
			t.Fatal(err)
		}
	}
	return pages.String()
}

func onlyEdition(t *testing.T, db string) string {
	t.Helper()
	files, err := os.ReadDir(testSettings(db).editions)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || !strings.HasSuffix(files[0].Name(), ".epub") {
		t.Fatalf("got files %v, want one edition", files)
	}
	return filepath.Join(testSettings(db).editions, files[0].Name())
}

func collectForEdition(t *testing.T, titles ...string) string {
	t.Helper()
	pages := serveArticles(t)
	var items []string
	for i, title := range titles {
		items = append(items, rssItem(title, pages.URL+"/"+title, time.Duration(i+1)*time.Hour))
	}
	source := serveFeed(t, items...)
	db := filepath.Join(t.TempDir(), "news.db")
	mustRun(t, "collect", db, []feed.Source{{Name: "Blog", URL: source.URL}})
	return db
}

func saveCuration(t *testing.T, path string, scores map[string]int) {
	t.Helper()
	db, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	runAt, _, err := db.LatestRun(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	edition := runAt.Format(time.DateOnly)
	candidates, err := db.Candidates(t.Context(), runAt.Add(-24*time.Hour), edition)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range candidates {
		score := scores[c.Title]
		if err := db.SaveReviews(t.Context(), edition, []store.Review{{ItemID: c.ItemID, Score: score, Section: "Section " + c.Title}}); err != nil {
			t.Fatal(err)
		}
		if score < 7 {
			continue
		}
		summary := store.Summary{ItemID: c.ItemID, Headline: "Headline " + c.Title, Deck: "Deck.", Body: "First of " + c.Title + ".\n\nSecond."}
		if err := db.SaveSummary(t.Context(), edition, summary); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEditionHasChosenStoriesFromBestToWorst(t *testing.T) {
	db := collectForEdition(t, "Good", "Rejected", "Tied", "Best")
	saveCuration(t, db, map[string]int{"Good": 7, "Rejected": 3, "Tied": 7, "Best": 9})

	assertContains(t, mustRun(t, "epub", db, nil), "the-morning-news-", "3 stories, 1 min read")
	edition := onlyEdition(t, db)
	content := readPages(t, edition)
	assertContains(t, content, "Section Best", "Blog · 1 min read", `<p class="first">First of Best.</p>`, "<p>Second.</p>")
	if strings.Contains(content, "Rejected") {
		t.Error("rejected story in edition")
	}
	_, front, _ := strings.Cut(content, "Front Page</title>")
	best, good, tied := strings.Index(front, "Headline Best"), strings.Index(front, "Headline Good"), strings.Index(front, "Headline Tied")
	if best > good || good > tied {
		t.Errorf("got positions %d, %d, %d for the best, newer, and older stories", best, good, tied)
	}

	first, err := os.ReadFile(edition)
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "epub", db, nil)
	second, err := os.ReadFile(onlyEdition(t, db))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("the same database produced different editions")
	}
}

func TestNoFileWithoutChosenStories(t *testing.T) {
	db := collectForEdition(t, "Weak")
	for _, step := range []string{"before curate", "after curate"} {
		assertContains(t, mustRun(t, "epub", db, nil), "No stories were chosen", "kindle-daily curate")
		if _, err := os.Stat(testSettings(db).editions); !os.IsNotExist(err) {
			t.Errorf("%s: editions folder was created: %v", step, err)
		}
		if step == "before curate" {
			saveCuration(t, db, map[string]int{"Weak": 2})
		}
	}
}

func TestEpubDoesNotAcceptDays(t *testing.T) {
	err := run(t.Context(), []string{"epub", "-days", "3"}, testSettings("unused.db"), nil, nil, &strings.Builder{})
	if err == nil || err.Error() != usage {
		t.Errorf("got %v, want the usage", err)
	}
}
