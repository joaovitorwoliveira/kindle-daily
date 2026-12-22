package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func rssItem(title, link string, age time.Duration) string {
	date := time.Now().Add(-age).UTC().Format(time.RFC1123Z)
	return fmt.Sprintf(`<item><title>%s</title><link>%s</link><description>Short text.</description><pubDate>%s</pubDate></item>`, title, link, date)
}

func serveFeed(t *testing.T, items ...string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, `<rss version="2.0"><channel>%s</channel></rss>`, strings.Join(items, ""))
	}))
	t.Cleanup(server.Close)
	return server
}

func mustRun(t *testing.T, command, db string, sources []feed.Source) string {
	t.Helper()
	var out strings.Builder
	if err := run(t.Context(), []string{command}, db, sources, &out); err != nil {
		t.Fatalf("%s: %v", command, err)
	}
	return out.String()
}

func assertContains(t *testing.T, output string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(output, want) {
			t.Errorf("missing %q in:\n%s", want, output)
		}
	}
}

func TestSharedStoryIsStoredOnceAndPreviewedOffline(t *testing.T) {
	const day = 24 * time.Hour
	a := serveFeed(t, rssItem("Only A", "https://news.example/a", day), rssItem("Shared", "https://news.example/shared", 2*day))
	b := serveFeed(t, rssItem("Only B", "https://news.example/b", 3*day), rssItem("Shared", "https://news.example/shared/?utm_source=b#top", 2*day))
	sources := []feed.Source{{Name: "A", URL: a.URL}, {Name: "B", URL: b.URL}}
	db := filepath.Join(t.TempDir(), "news 100%?.db")

	mustRun(t, "collect", db, sources)
	first := mustRun(t, "preview", db, sources)
	assertContains(t, first, "3 stories", "2. Shared\n   A | ", "   B | ")

	time.Sleep(2 * time.Millisecond) // runs are identified by their start in milliseconds
	again := mustRun(t, "collect", db, sources)
	assertContains(t, again, "A: 0 new, 2 repeated", "B: 0 new, 2 repeated")

	a.Close()
	b.Close()
	offline := mustRun(t, "preview", db, sources)
	_, firstStories, _ := strings.Cut(first, "3 stories")
	_, offlineStories, found := strings.Cut(offline, "3 stories")
	if !found || firstStories != offlineStories {
		t.Errorf("offline preview changed:\n%s\nwant:\n%s", offline, first)
	}
}

func TestFailedSourceIsReportedAndOthersAreShown(t *testing.T) {
	good := serveFeed(t, rssItem("Good news", "https://news.example/good", time.Hour))
	bad := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(bad.Close)
	sources := []feed.Source{{Name: "Good", URL: good.URL}, {Name: "Bad", URL: bad.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	mustRun(t, "collect", db, sources)
	assertContains(t, mustRun(t, "preview", db, sources), "Bad: FAILED: unexpected HTTP status 404", "Good: 1 new", "1. Good news")

	var out strings.Builder
	if err := run(t.Context(), []string{"collect"}, db, sources[1:], &out); err == nil {
		t.Error("collect succeeded although every source failed")
	}
}

func TestWindowCountsOldStoriesAndMarksUndatedOnes(t *testing.T) {
	const day = 24 * time.Hour
	server := serveFeed(t,
		rssItem("Old", "https://news.example/old", 8*day),
		rssItem("Recent", "https://news.example/recent", 2*day),
		`<item><title>Undated</title><link>https://news.example/undated</link></item>`,
		`<item><title>No link</title></item>`)
	sources := []feed.Source{{Name: "A", URL: server.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	mustRun(t, "collect", db, sources)
	preview := mustRun(t, "preview", db, sources)
	assertContains(t, preview, "A: 2 new, 0 repeated, 1 out of window, 1 invalid", "2 stories", "Recent", "Undated\n   A | no date | empty")
	if strings.Contains(preview, "Old") {
		t.Errorf("old story in preview:\n%s", preview)
	}
}

func TestPreviewBeforeFirstCollection(t *testing.T) {
	err := run(context.Background(), []string{"preview"}, filepath.Join(t.TempDir(), "none.db"), nil, &strings.Builder{})
	if !errors.Is(err, store.ErrNoRuns) {
		t.Errorf("got %v, want ErrNoRuns", err)
	}
}

func TestPreviewRemovesTerminalControlCharacters(t *testing.T) {
	if got := clean("Fast \x1b[31m&amp;\nsafe\u202e"); got != "Fast [31m& safe" {
		t.Errorf("got %q", got)
	}
}
