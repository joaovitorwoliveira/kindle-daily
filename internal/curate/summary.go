package curate

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const extraWords = 150

//go:embed prompts/summary.md
var summaryInstructions string

//go:embed prompts/summary.json
var summarySchema string

type summaryInput struct {
	Source      string `json:"source"`
	Title       string `json:"title"`
	Article     string `json:"article"`
	TargetWords int    `json:"target_words"`
	Language    string `json:"language"`
}

type summaryAnswer struct {
	Headline   string   `json:"headline"`
	Deck       string   `json:"deck"`
	Paragraphs []string `json:"paragraphs"`
}

func summarize(ctx context.Context, model ai.Model, brief Brief, story store.Candidate, lead bool) (store.Summary, ai.Reply, error) {
	article := strings.Join(strings.Fields(feed.PlainText(story.HTML)), " ")
	input, err := json.Marshal(summaryInput{
		Source:      story.Source,
		Title:       story.Title,
		Article:     article,
		TargetWords: brief.targetWords(len(strings.Fields(article)), lead),
		Language:    brief.Language,
	})
	if err != nil {
		return store.Summary{}, ai.Reply{}, err
	}
	var summary store.Summary
	reply, err := model.Ask(ctx, ai.Request{
		Instructions: summaryInstructions,
		Input:        string(input),
		Schema:       summarySchema,
		Check: func(answer []byte) error {
			var err error
			summary, err = readSummary(answer, brief.LeadWords+extraWords)
			return err
		},
	})
	summary.ItemID = story.ItemID
	summary.Model = reply.Model
	summary.Tokens = reply.Tokens
	return summary, reply, err
}

func (b Brief) targetWords(articleWords int, lead bool) int {
	target := b.StoryWords
	if lead {
		target = b.LeadWords
	}
	return min(target, articleWords*3/4)
}

func readSummary(answer []byte, mostWords int) (store.Summary, error) {
	var parsed summaryAnswer
	if err := json.Unmarshal(answer, &parsed); err != nil {
		return store.Summary{}, err
	}
	var paragraphs []string
	for _, paragraph := range parsed.Paragraphs {
		if text := strings.Join(strings.Fields(paragraph), " "); text != "" {
			paragraphs = append(paragraphs, text)
		}
	}
	summary := store.Summary{
		Headline: strings.Join(strings.Fields(parsed.Headline), " "),
		Deck:     strings.Join(strings.Fields(parsed.Deck), " "),
		Body:     strings.Join(paragraphs, "\n\n"),
	}
	if summary.Headline == "" || summary.Deck == "" || summary.Body == "" {
		return store.Summary{}, errors.New("the summary has an empty field")
	}
	summary.Words = len(strings.Fields(summary.Headline + " " + summary.Deck + " " + summary.Body))
	if summary.Words > mostWords {
		return store.Summary{}, fmt.Errorf("the summary has %d words, more than %d", summary.Words, mostWords)
	}
	return summary, nil
}
