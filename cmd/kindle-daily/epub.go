package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func createEdition(ctx context.Context, settings settings, out io.Writer) error {
	db, err := openCollected(ctx, settings.db)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, _, err := db.LatestRun(ctx)
	if err != nil {
		return err
	}
	date := runAt.Format(time.DateOnly)
	stories, err := db.EditionStories(ctx, date)
	if err != nil {
		return err
	}
	if len(stories) == 0 {
		fmt.Fprintf(out, "No stories were chosen for %s, so no file was created. If you have not run \"kindle-daily curate\" for this collection, run it first.\n", date)
		return nil
	}
	book := newBook(runAt, stories)
	path := filepath.Join(settings.editions, "the-morning-news-"+date+".epub")
	if err := saveBook(path, book); err != nil {
		return fmt.Errorf("save edition: %w", err)
	}
	fmt.Fprintf(out, "%s: %d stories, %d min read\n", path, len(book.Stories), book.Minutes())
	return nil
}

func newBook(runAt time.Time, stories []store.EditionStory) epub.Book {
	book := epub.Book{CollectedAt: runAt}
	for _, story := range stories {
		book.Stories = append(book.Stories, epub.Story{
			Section:    story.Section,
			Headline:   story.Headline,
			Deck:       story.Deck,
			Source:     story.Source,
			Paragraphs: strings.Split(story.Body, "\n\n"),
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
