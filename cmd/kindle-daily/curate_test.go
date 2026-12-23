package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func curatePaths(t *testing.T) paths {
	t.Helper()
	paths := testPaths(filepath.Join(t.TempDir(), "news.db"))
	paths.profile = filepath.Join(filepath.Dir(paths.db), "profile.md")
	if err := os.WriteFile(paths.profile, []byte("I like AI."), 0o644); err != nil {
		t.Fatal(err)
	}
	return paths
}

func TestCurateExplainsAMissingProfile(t *testing.T) {
	err := run(t.Context(), []string{"curate"}, testPaths("unused.db"), nil, nil, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "config/profile.example.md") {
		t.Errorf("got %v", err)
	}
}

func TestCurateNeedsACollection(t *testing.T) {
	paths := curatePaths(t)
	err := run(t.Context(), []string{"curate"}, paths, nil, nil, &strings.Builder{})
	if !errors.Is(err, store.ErrNoRuns) {
		t.Errorf("got %v, want ErrNoRuns", err)
	}
	if _, err := os.Stat(paths.db); !errors.Is(err, os.ErrNotExist) {
		t.Error("curate created an empty database")
	}
}

func TestCurateExplainsThatNoProgramIsInstalled(t *testing.T) {
	paths := curatePaths(t)
	site := serveArticles(t)
	source := serveFeed(t, rssItem("Story", site.URL+"/story", time.Hour))
	mustRun(t, "collect", paths.db, []feed.Source{{Name: "Blog", URL: source.URL}})
	t.Setenv("PATH", t.TempDir())
	model := ai.NewFallback(ai.Antigravity{Model: "neon"}, ai.Claude{Model: "sonnet"})
	err := run(t.Context(), []string{"curate"}, paths, nil, model, &strings.Builder{})
	if err == nil {
		t.Fatal("curate succeeded without AI")
	}
	assertContains(t, err.Error(), "the agy command", "the claude command", "README")
}
