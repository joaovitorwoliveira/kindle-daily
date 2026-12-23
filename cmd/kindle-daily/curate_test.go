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
	err := run(t.Context(), []string{"curate"}, testSettings("unused.db"), nil, noModel, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "config/profile.example.md") {
		t.Errorf("got %v", err)
	}
}

func TestCurateNeedsACollection(t *testing.T) {
	settings := curateSettings(t)
	err := run(t.Context(), []string{"curate"}, settings, nil, noModel, &strings.Builder{})
	if !errors.Is(err, store.ErrNoRuns) {
		t.Errorf("got %v, want ErrNoRuns", err)
	}
	if _, err := os.Stat(settings.db); !errors.Is(err, os.ErrNotExist) {
		t.Error("curate created an empty database")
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
	err := run(t.Context(), []string{"curate"}, settings, nil, newModel, &strings.Builder{})
	if err == nil {
		t.Fatal("curate succeeded without AI")
	}
	assertContains(t, err.Error(), "the agy command", "the claude command", "README")
}
