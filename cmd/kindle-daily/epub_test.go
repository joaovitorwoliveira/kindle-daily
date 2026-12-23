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
	files, err := os.ReadDir(testPaths(db).editions)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || !strings.HasSuffix(files[0].Name(), ".epub") {
		t.Fatalf("got files %v, want one edition", files)
	}
	return filepath.Join(testPaths(db).editions, files[0].Name())
}

func TestEditionHasLastDayGroupedBySource(t *testing.T) {
	const day = 24 * time.Hour
	pages := serveArticles(t)
	a := serveFeed(t,
		rssItem("Recent A", pages.URL+"/a", time.Hour),
		rssItem("Old A", pages.URL+"/old", 2*day),
		`<item><title>No text</title><link>`+pages.URL+`/undated</link></item>`)
	b := serveFeed(t, rssItem("Recent B", pages.URL+"/b", time.Minute))
	sources := []feed.Source{{Name: "Source A", URL: a.URL}, {Name: "Source B", URL: b.URL}}
	db := filepath.Join(t.TempDir(), "news.db")

	mustRun(t, "collect", db, sources)
	a.Close()
	b.Close()
	pages.Close()
	assertContains(t, mustRun(t, "epub", db, sources), "3 stories, 1 min read")
	edition := onlyEdition(t, db)
	content := readPages(t, edition)
	assertContains(t, content, "<h1>Source A</h1>", "Recent A", "Recent B", "No text", "Short text.", pages.URL+"/undated")
	if strings.Contains(content, "Old A") {
		t.Error("old story in edition")
	}
	if strings.Index(content, "<h1>Source A</h1>") > strings.Index(content, "<h1>Source B</h1>") {
		t.Error("sections do not follow the source order")
	}

	first, err := os.ReadFile(edition)
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "epub", db, sources)
	second, err := os.ReadFile(onlyEdition(t, db))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("the same database produced different editions")
	}
}

func TestEmptyPeriodKeepsPreviousEdition(t *testing.T) {
	pages := serveArticles(t)
	source := serveFeed(t, rssItem("Old", pages.URL+"/old", 48*time.Hour))
	sources := []feed.Source{{Name: "A", URL: source.URL}}
	db := filepath.Join(t.TempDir(), "news.db")
	mustRun(t, "collect", db, sources)

	assertContains(t, mustRun(t, "epub", db, sources), "No stories")
	if _, err := os.Stat(testPaths(db).editions); !os.IsNotExist(err) {
		t.Errorf("editions folder was created: %v", err)
	}

	var out strings.Builder
	if err := run(t.Context(), []string{"epub", "-days", "3"}, testPaths(db), sources, nil, &out); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(onlyEdition(t, db))
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "epub", db, sources)
	after, err := os.ReadFile(onlyEdition(t, db))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("previous edition changed")
	}
}
