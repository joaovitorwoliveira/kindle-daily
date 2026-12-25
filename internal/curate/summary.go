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
	MaxDiagrams int    `json:"max_diagrams"`
	Language    string `json:"language"`
}

type summaryAnswer struct {
	Headline   string          `json:"headline"`
	Deck       string          `json:"deck"`
	Paragraphs []string        `json:"paragraphs"`
	Diagrams   []diagramChoice `json:"diagrams"`
}

func summarize(ctx context.Context, model ai.Model, brief Brief, story store.Candidate, lead bool) (store.Summary, ai.Reply, error) {
	article := plainArticle(story.HTML)
	targetWords := brief.targetWords(len(strings.Fields(article)), lead)
	var offered []store.Diagram
	if brief.MaxDiagrams > 0 {
		var markup string
		markup, offered = offerDiagrams(ctx, story)
		article = plainArticle(markup)
	}
	input, err := json.Marshal(summaryInput{
		Source:      story.Source,
		Title:       story.Title,
		Article:     article,
		TargetWords: targetWords,
		MaxDiagrams: min(brief.MaxDiagrams, len(offered)),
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
			summary, err = readSummary(answer, brief.LeadWords+extraWords, offered, brief.MaxDiagrams)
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

func plainArticle(markup string) string {
	return strings.Join(strings.Fields(feed.PlainText(markup)), " ")
}

func readSummary(answer []byte, mostWords int, offered []store.Diagram, mostDiagrams int) (store.Summary, error) {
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
		Diagrams: pickDiagrams(parsed.Diagrams, offered, len(paragraphs), mostDiagrams),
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
