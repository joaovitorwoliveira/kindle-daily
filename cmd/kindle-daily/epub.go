package main

import (
	"context"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func createEdition(ctx context.Context, paths paths, sources []feed.Source, window time.Duration, out io.Writer) error {
	db, err := openCollected(ctx, paths.db)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, _, err := db.LatestRun(ctx)
	if err != nil {
		return err
	}
	stories, err := db.StoriesSince(ctx, runAt.Add(-window))
	if err != nil {
		return err
	}
	if len(stories) == 0 {
		fmt.Fprintln(out, "No stories in this period, so no file was created.")
		return nil
	}
	book := epub.Book{
		Title:       "Kindle Daily, " + runAt.Format("2 January 2006"),
		CollectedAt: runAt,
		Sections:    groupBySource(sources, stories),
	}
	path := filepath.Join(paths.editions, "kindle-daily-"+runAt.Format("2006-01-02")+".epub")
	if err := saveBook(path, book); err != nil {
		return fmt.Errorf("save edition: %w", err)
	}
	fmt.Fprintf(out, "%s: %d stories, %d min read\n", path, book.StoryCount(), book.ReadingMinutes())
	return nil
}

func groupBySource(sources []feed.Source, stories []store.Story) []epub.Section {
	bySource := map[string][]epub.Story{}
	var names []string
	for _, source := range sources {
		names = append(names, source.Name)
		bySource[source.Name] = nil
	}
	for _, story := range stories {
		chosen := firstWithText(story.Occurrences)
		if _, known := bySource[chosen.Source]; !known {
			names = append(names, chosen.Source)
		}
		bySource[chosen.Source] = append(bySource[chosen.Source], epub.Story{
			Title:       storyTitle(chosen),
			URL:         chosen.URL,
			Paragraphs:  feed.Excerpt(chosen.Text, chosen.TextKind),
			PublishedAt: chosen.PublishedAt,
		})
	}
	var sections []epub.Section
	for _, name := range names {
		if len(bySource[name]) > 0 {
			sections = append(sections, epub.Section{Name: name, Stories: bySource[name]})
		}
	}
	return sections
}

func firstWithText(occurrences []store.Occurrence) store.Occurrence {
	for _, o := range occurrences {
		if o.TextKind != feed.TextEmpty {
			return o
		}
	}
	return occurrences[0]
}

func storyTitle(o store.Occurrence) string {
	title := strings.Join(strings.Fields(html.UnescapeString(o.Title)), " ")
	if title == "" {
		return o.URL
	}
	return title
}

func saveBook(path string, book epub.Book) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".edition-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	defer temporary.Close()
	if err := epub.Write(temporary, book); err != nil {
		return err
	}
	if err := temporary.Chmod(0o644); err != nil {
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}
