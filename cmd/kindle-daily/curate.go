package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/curate"
	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
)

func curateNews(ctx context.Context, settings settings, model ai.Model, window time.Duration, out io.Writer) error {
	profile, err := readProfile(settings.profile)
	if err != nil {
		return err
	}
	db, err := openForWriting(ctx, settings.db)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, _, err := db.LatestRun(ctx)
	if err != nil {
		return err
	}
	edition, err := curate.Run(ctx, db, model, curate.Brief{
		Profile:     profile,
		Language:    settings.newspaper.Language.Name,
		MaxStories:  settings.newspaper.MaxStories,
		EveryDay:    settings.newspaper.EveryDay,
		EveryDayMax: settings.newspaper.EveryDayMax,
		LeadWords:   settings.newspaper.LeadWords,
		StoryWords:  settings.newspaper.StoryWords,
		MaxDiagrams: settings.newspaper.MaxDiagrams,
	}, runAt, window)
	printCuration(out, edition)
	if errors.Is(err, ai.ErrUnavailable) {
		return fmt.Errorf("%w\nIf a program is not installed or not signed in, see \"Set up the AI\" in the README", err)
	}
	return err
}

func readProfile(path string) (string, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("no reader profile at %s: copy config/profile.example.md to that path and edit it", path)
	}
	if err != nil {
		return "", err
	}
	profile := strings.TrimSpace(string(content))
	if profile == "" {
		return "", fmt.Errorf("the reader profile %s is empty", path)
	}
	return profile, nil
}

func printCuration(out io.Writer, edition curate.Edition) {
	shown := map[string]bool{}
	for _, skipped := range edition.Skipped {
		message := clean(skipped.Error())
		if !shown[message] {
			shown[message] = true
			fmt.Fprintf(out, "Fallback: %s\n", message)
		}
	}
	words, chosen := 0, 0
	var selected, rejected strings.Builder
	for _, story := range edition.Stories {
		source := clean(story.Source)
		if story.Earlier {
			source += ", earlier story"
		}
		line := fmt.Sprintf("[%d] %s (%s)\n    %s\n", story.Review.Score, clean(story.Title), source, clean(story.Review.Reason))
		switch {
		case story.Summary != nil:
			chosen++
			words += story.Summary.Words
			length := fmt.Sprintf("%d words", story.Summary.Words)
			if diagrams := len(story.Summary.Diagrams); diagrams > 0 {
				length += fmt.Sprintf(", diagrams: %d", diagrams)
			}
			fmt.Fprintf(&selected, "\n%s    %s | %s | %s\n", line, clean(story.Review.Section), length, story.Summary.Model)
		case story.Err != nil:
			fmt.Fprintf(&selected, "\n%s    FAILED: %s\n", line, clean(story.Err.Error()))
		default:
			fmt.Fprintf(&rejected, "\n%s", line)
		}
	}
	fmt.Fprintf(out, "Edition %s: %d of %d stories chosen, %d min read, %d tokens used in this run\n",
		edition.Date, chosen, len(edition.Stories), epub.MinutesToRead(words), edition.Tokens)
	if edition.WithoutText > 0 {
		fmt.Fprintf(out, "%d stories without a full article were not reviewed\n", edition.WithoutText)
	}
	if selected.Len() > 0 {
		fmt.Fprintf(out, "\nChosen\n%s", selected.String())
	}
	if rejected.Len() > 0 {
		fmt.Fprintf(out, "\nNot chosen\n%s", rejected.String())
	}
}
