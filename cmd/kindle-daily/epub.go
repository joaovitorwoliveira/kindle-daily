package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/config"
	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const noStories = "No stories were chosen for %s, so there is no edition. If you have not run \"kindle-daily curate\" for this collection, run it first.\n"

func createEdition(ctx context.Context, settings settings, out io.Writer) error {
	db, err := openCollected(ctx, settings.db)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, stories, err := latestEdition(ctx, db)
	if err != nil {
		return err
	}
	if len(stories) == 0 {
		fmt.Fprintf(out, noStories, runAt.Format(time.DateOnly))
		return nil
	}
	book := newBook(settings.newspaper, runAt, stories)
	path := filepath.Join(settings.editions, book.FileName())
	if err := saveBook(path, book); err != nil {
		return fmt.Errorf("save edition: %w", err)
	}
	fmt.Fprintf(out, "%s: %d stories, %d min read\n", path, len(book.Stories), book.Minutes())
	return nil
}

func latestEdition(ctx context.Context, db *store.Store) (time.Time, []store.EditionStory, error) {
	runAt, _, err := db.LatestRun(ctx)
	if err != nil {
		return time.Time{}, nil, err
	}
	stories, err := db.EditionStories(ctx, runAt.Format(time.DateOnly))
	return runAt, stories, err
}

func newBook(newspaper config.Newspaper, runAt time.Time, stories []store.EditionStory) epub.Book {
	book := epub.Book{Name: newspaper.Name, Language: newspaper.Language, CollectedAt: runAt}
	for _, story := range stories {
		var diagrams []epub.Diagram
		for _, diagram := range story.Diagrams {
			diagrams = append(diagrams, epub.Diagram(diagram))
		}
		book.Stories = append(book.Stories, epub.Story{
			Section:    story.Section,
			Headline:   story.Headline,
			Deck:       story.Deck,
			Source:     story.Source,
			Paragraphs: strings.Split(story.Body, "\n\n"),
			Diagrams:   diagrams,
		})
	}
	return book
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
