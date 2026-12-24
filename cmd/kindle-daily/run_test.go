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

	"github.com/joaovitorwoliveira/kindle-daily/internal/config"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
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

func serveArticles(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, "<html><body><article><p>%s</p></article></body></html>", strings.Repeat("measured ", 120))
	}))
	t.Cleanup(server.Close)
	return server
}

func testSettings(db string) settings {
	english, err := language.Find(language.Default)
	if err != nil {
		panic(err)
	}
	return settings{
		newspaper: config.Newspaper{Name: "Test News", Language: english, MaxStories: 4, LeadWords: 650, StoryWords: 450},
		db:        db,
		editions:  filepath.Join(filepath.Dir(db), "editions"),
	}
}

func withSources(settings settings, sources ...feed.Source) settings {
	settings.newspaper.Sources = sources
	return settings
}

func mustRun(t *testing.T, command, db string, sources []feed.Source) string {
	t.Helper()
	var out strings.Builder
	if err := run(t.Context(), []string{command}, withSources(testSettings(db), sources...), nil, &out); err != nil {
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
	pages := serveArticles(t)
	a := serveFeed(t, rssItem("Only A", pages.URL+"/a", day), rssItem("Shared", pages.URL+"/shared", 2*day))
	b := serveFeed(t, rssItem("Only B", pages.URL+"/b", 3*day), rssItem("Shared", pages.URL+"/shared/?utm_source=b#top", 2*day))
	sources := []feed.Source{{Name: "A", URL: a.URL}, {Name: "B", URL: b.URL}}
	db := filepath.Join(t.TempDir(), "news 100%?.db")

	mustRun(t, "collect", db, sources)
	first := mustRun(t, "preview", db, sources)
	assertContains(t, first, "3 stories", "2. Shared\n   A | ", "   B | ", "| headline | article: 120 words")

	const untilNextRunID = 2 * time.Millisecond
	time.Sleep(untilNextRunID)
	again := mustRun(t, "collect", db, sources)
	assertContains(t, again, "A: 0 new, 2 repeated", "B: 0 new, 2 repeated", "Articles: 0 saved, 0 too short, 0 failed")

	a.Close()
	b.Close()
	pages.Close()
	offline := mustRun(t, "preview", db, sources)
	_, firstStories, _ := strings.Cut(first, "3 stories")
	_, offlineStories, found := strings.Cut(offline, "3 stories")
	if !found || firstStories != offlineStories {
		t.Errorf("offline preview changed:\n%s\nwant:\n%s", offline, first)
	}
}

func TestFailedSourceIsReportedAndOthersAreShown(t *testing.T) {
	pages := serveArticles(t)
	good := serveFeed(t, rssItem("Good news", pages.URL+"/good", time.Hour))
	bad := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(bad.Close)
	sources := []feed.Source{{Name: "Good", URL: good.URL}, {Name: "Bad", URL: bad.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	mustRun(t, "collect", db, sources)
	assertContains(t, mustRun(t, "preview", db, sources), "Bad: FAILED: unexpected HTTP status 404", "Good: 1 new", "1. Good news")

	var out strings.Builder
	if err := run(t.Context(), []string{"collect"}, withSources(testSettings(db), sources[1:]...), nil, &out); err == nil {
		t.Error("collect succeeded although every source failed")
	}
}

func TestWindowCountsOldStoriesAndMarksUndatedOnes(t *testing.T) {
	const day = 24 * time.Hour
	pages := serveArticles(t)
	server := serveFeed(t,
		rssItem("Old", pages.URL+"/old", 8*day),
		rssItem("Recent", pages.URL+"/recent", 2*day),
		`<item><title>Undated</title><link>`+pages.URL+`/undated</link></item>`,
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

func TestFailedArticleKeepsStoryAndDoesNotFailCollect(t *testing.T) {
	pages := serveArticles(t)
	source := serveFeed(t, rssItem("Works", pages.URL+"/works", time.Hour), rssItem("Broken", pages.URL+"/broken", 2*time.Hour))
	sources := []feed.Source{{Name: "A", URL: source.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	assertContains(t, mustRun(t, "collect", db, sources), "Articles: 1 saved, 0 too short, 1 failed")
	assertContains(t, mustRun(t, "preview", db, sources), "1. Works", "article: 120 words", "2. Broken", "article: FAILED: unexpected HTTP status 404")
}

func TestPreviewShowsTheTimeZoneOfTheCollection(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("BRT", -3*60*60)
	t.Cleanup(func() { time.Local = local })
	pages := serveArticles(t)
	source := serveFeed(t, rssItem("Story", pages.URL+"/story", time.Hour))
	sources := []feed.Source{{Name: "A", URL: source.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	mustRun(t, "collect", db, sources)
	assertContains(t, mustRun(t, "preview", db, sources), "Last collection: "+time.Now().Format("2006-01-02"), " BRT\n")
}

func TestPreviewBeforeFirstCollection(t *testing.T) {
	err := run(context.Background(), []string{"preview"}, testSettings(filepath.Join(t.TempDir(), "none.db")), nil, &strings.Builder{})
	if !errors.Is(err, store.ErrNoRuns) {
		t.Errorf("got %v, want ErrNoRuns", err)
	}
}

func TestPreviewRemovesTerminalControlCharacters(t *testing.T) {
	if got := clean("Fast \x1b[31m&amp;\nsafe\u202e"); got != "Fast [31m& safe" {
		t.Errorf("got %q", got)
	}
}
