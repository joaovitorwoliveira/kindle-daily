package main

import (
	"fmt"
	"html"
	"io"
	"strings"
	"unicode"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func printFetches(out io.Writer, sources []feed.Source, fetches []store.Fetch) {
	bySource := map[string]store.Fetch{}
	for _, f := range fetches {
		bySource[f.Source] = f
	}
	for _, source := range sources {
		f, ok := bySource[source.Name]
		switch {
		case !ok:
			fmt.Fprintf(out, "%s: not collected in this run\n", source.Name)
		case f.Error != "":
			fmt.Fprintf(out, "%s: FAILED: %s\n", source.Name, clean(f.Error))
		default:
			fmt.Fprintf(out, "%s: %d new, %d repeated, %d out of window, %d invalid\n",
				source.Name, f.New, f.Repeated, f.OutOfWindow, f.Invalid)
		}
	}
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
			fmt.Fprintf(out, "   %s | %s | %s\n   %s\n", o.Source, date, o.TextKind, clean(o.URL))
		}
	}
}

// clean makes feed text safe for a terminal: one line and no control characters.
func clean(s string) string {
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsPrint(r) {
			return r
		}
		return -1
	}, s)
}
