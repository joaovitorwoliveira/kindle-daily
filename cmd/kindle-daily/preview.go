package main

import (
	"context"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"strings"
	"time"
	"unicode"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func previewNews(ctx context.Context, path string, sources []feed.Source, window time.Duration, out io.Writer) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: run \"kindle-daily collect\" first", store.ErrNoRuns)
	}
	db, err := store.OpenReadOnly(ctx, path)
	if errors.Is(err, store.ErrOldDatabase) {
		return fmt.Errorf("%w: run \"kindle-daily collect\" to update it", err)
	}
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, fetches, err := db.LatestRun(ctx)
	if err != nil {
		return err
	}
	stories, err := db.StoriesSince(ctx, runAt.Add(-window))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Last collection: %s\n\n", runAt.Format("2006-01-02 15:04 UTC"))
	printFetches(out, sources, fetches)
	printStories(out, stories)
	return nil
}

func printStories(out io.Writer, stories []store.Story) {
	fmt.Fprintf(out, "\n%d stories\n", len(stories))
	for i, story := range stories {
		first := story.Occurrences[0]
		fmt.Fprintf(out, "\n%d. %s\n", i+1, clean(first.Title))
		for _, o := range story.Occurrences {
			date := "no date"
			if !o.PublishedAt.IsZero() {
				date = o.PublishedAt.Format("2006-01-02")
			}
			fmt.Fprintf(out, "   %s | %s | %s%s\n   %s\n", o.Source, date, o.TextKind, describeArticle(story.Article), clean(o.URL))
		}
	}
}

func describeArticle(a store.ArticleSummary) string {
	switch a.Status {
	case store.ArticleSaved:
		return fmt.Sprintf(" | article: %d words", a.Words)
	case store.ArticleTooShort:
		return " | article: too short"
	case store.ArticleFailed:
		return " | article: FAILED: " + clean(a.Error)
	default:
		return ""
	}
}

func clean(s string) string {
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
}
