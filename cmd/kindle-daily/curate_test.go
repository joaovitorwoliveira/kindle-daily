package main

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func noModel() ai.Model { return nil }

func curateSettings(t *testing.T) settings {
	t.Helper()
	settings := testSettings(filepath.Join(t.TempDir(), "news.db"))
	settings.profile = filepath.Join(filepath.Dir(settings.db), "profile.md")
	if err := os.WriteFile(settings.profile, []byte("I like AI."), 0o644); err != nil {
		t.Fatal(err)
	}
	return settings
}

func TestCurateExplainsAMissingProfile(t *testing.T) {
	err := run(t.Context(), []string{"curate"}, testSettings("unused.db"), noModel, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "config/profile.example.md") {
		t.Errorf("got %v", err)
	}
}

func TestCurateNeedsACollection(t *testing.T) {
	settings := curateSettings(t)
	err := run(t.Context(), []string{"curate"}, settings, noModel, &strings.Builder{})
	if !errors.Is(err, store.ErrNoRuns) {
		t.Errorf("got %v, want ErrNoRuns", err)
	}
	if _, err := os.Stat(settings.db); !errors.Is(err, os.ErrNotExist) {
		t.Error("curate created an empty database")
	}
}

func serveIllustratedArticle(t *testing.T) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/flow.png" {
			text := "<p>" + strings.Repeat("The request goes to the server. ", 40) + "</p>"
			fmt.Fprintf(w, `<html><body><article>%s<img src="/flow.png" alt="The path of a request">%s</article></body></html>`, text, text)
			return
		}
		picture := image.NewGray(image.Rect(0, 0, 800, 400))
		draw.Draw(picture, picture.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(picture, image.Rect(100, 100, 300, 300), image.Black, image.Point{}, draw.Src)
		if err := png.Encode(w, picture); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestDiagramsReachTheEditionOnlyWhenChosen(t *testing.T) {
	for most, want := range map[int]bool{0: false, 1: true} {
		settings := curateSettings(t)
		settings.newspaper.MaxDiagrams = most
		site := serveIllustratedArticle(t)
		source := serveFeed(t, rssItem("Story", site.URL+"/story", time.Hour))
		mustRun(t, "collect", settings.db, []feed.Source{{Name: "Blog", URL: source.URL}})
		var out strings.Builder
		if err := run(t.Context(), []string{"curate"}, settings, func() ai.Model { return scriptedEditor{} }, &out); err != nil {
			t.Fatal(err)
		}
		mustRun(t, "epub", settings.db, nil)
		edition := readPages(t, onlyEdition(t, settings.db))
		if got := strings.Contains(out.String(), "diagrams: 1"); got != want {
			t.Errorf("max_diagrams %d: curate printed %q", most, out.String())
		}
		if got := strings.Contains(edition, `alt="The path of a request"`); got != want {
			t.Errorf("max_diagrams %d: diagram in the edition is %t, want %t", most, got, want)
		}
	}
}

func TestCurateExplainsThatNoProgramIsInstalled(t *testing.T) {
	settings := curateSettings(t)
	site := serveArticles(t)
	source := serveFeed(t, rssItem("Story", site.URL+"/story", time.Hour))
	mustRun(t, "collect", settings.db, []feed.Source{{Name: "Blog", URL: source.URL}})
	t.Setenv("PATH", t.TempDir())
	newModel := func() ai.Model {
		return ai.NewFallback(ai.Antigravity{Model: "neon"}, ai.Claude{Model: "sonnet"})
	}
	err := run(t.Context(), []string{"curate"}, settings, newModel, &strings.Builder{})
	if err == nil {
		t.Fatal("curate succeeded without AI")
	}
	assertContains(t, err.Error(), "the agy command", "the claude command", "README")
}
