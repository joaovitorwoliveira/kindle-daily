package curate

import (
	"cmp"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const (
	minScore     = 7
	previewWords = 300
)

//go:embed prompts/review.md
var reviewInstructions string

//go:embed prompts/review.json
var reviewSchema string

type reviewInput struct {
	ReaderProfile   string         `json:"reader_profile"`
	Language        string         `json:"language"`
	PublishedEvents []string       `json:"published_events"`
	Stories         []storyPreview `json:"stories"`
}

type storyPreview struct {
	ID     int64  `json:"id"`
	Source string `json:"source"`
	Title  string `json:"title"`
	Words  int    `json:"words"`
	Start  string `json:"start"`
}

type reviewAnswer struct {
	Reviews []struct {
		ID      int64  `json:"id"`
		Score   int    `json:"score"`
		Reason  string `json:"reason"`
		Section string `json:"section"`
		Event   string `json:"event"`
	} `json:"reviews"`
}

func reviewStories(ctx context.Context, model ai.Model, brief Brief, events []string, stories []store.Candidate) ([]store.Review, ai.Reply, error) {
	input := reviewInput{ReaderProfile: brief.Profile, Language: brief.Language, PublishedEvents: events}
	for _, story := range stories {
		words := strings.Fields(feed.PlainText(story.HTML))
		input.Stories = append(input.Stories, storyPreview{
			ID:     story.ItemID,
			Source: story.Source,
			Title:  story.Title,
			Words:  len(words),
			Start:  strings.Join(words[:min(len(words), previewWords)], " "),
		})
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return nil, ai.Reply{}, err
	}
	var reviews []store.Review
	reply, err := model.Ask(ctx, ai.Request{
		Instructions: reviewInstructions,
		Input:        string(encoded),
		Schema:       reviewSchema,
		Check: func(answer []byte) error {
			var err error
			reviews, err = readReviews(answer, stories)
			return err
		},
	})
	for i := range reviews {
		reviews[i].Model = reply.Model
	}
	return reviews, reply, err
}

func readReviews(answer []byte, stories []store.Candidate) ([]store.Review, error) {
	var parsed reviewAnswer
	if err := json.Unmarshal(answer, &parsed); err != nil {
		return nil, err
	}
	missing := map[int64]bool{}
	for _, story := range stories {
		missing[story.ItemID] = true
	}
	var reviews []store.Review
	for _, r := range parsed.Reviews {
		if !missing[r.ID] {
			return nil, fmt.Errorf("unknown or repeated story %d", r.ID)
		}
		delete(missing, r.ID)
		if r.Score < 0 || r.Score > 10 {
			return nil, fmt.Errorf("story %d has score %d", r.ID, r.Score)
		}
		review := store.Review{
			ItemID:  r.ID,
			Score:   r.Score,
			Reason:  strings.TrimSpace(r.Reason),
			Section: strings.TrimSpace(r.Section),
			Event:   strings.ToLower(strings.TrimSpace(r.Event)),
		}
		if review.Reason == "" || review.Section == "" || review.Event == "" {
			return nil, fmt.Errorf("story %d has an empty field", r.ID)
		}
		reviews = append(reviews, review)
	}
	if len(missing) > 0 {
		return nil, errors.New("some stories have no review")
	}
	return reviews, nil
}

func choose(waiting, done []store.Review, publishedEvents []string, places int) []store.Review {
	usedEvents, inSection := map[string]bool{}, map[string]int{}
	for _, event := range publishedEvents {
		usedEvents[event] = true
	}
	use := func(review store.Review) {
		usedEvents[review.Event] = true
		inSection[strings.ToLower(review.Section)]++
	}
	for _, review := range done {
		use(review)
	}
	var chosen []store.Review
	for len(chosen) < places {
		best, bestValue := -1, 0
		for i, review := range waiting {
			if review.Score < minScore || usedEvents[review.Event] {
				continue
			}
			value := review.Score - inSection[strings.ToLower(review.Section)]
			if best < 0 || value > bestValue || value == bestValue && review.Score > waiting[best].Score {
				best, bestValue = i, value
			}
		}
		if best < 0 {
			break
		}
		chosen = append(chosen, waiting[best])
		use(waiting[best])
	}
	return chosen
}

func sortByScore(reviews []store.Review) {
	slices.SortStableFunc(reviews, func(a, b store.Review) int { return cmp.Compare(b.Score, a.Score) })
}
