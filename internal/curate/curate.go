package curate

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const (
	maxConcurrent   = 3
	reviewBatch     = 50
	eventMemoryDays = 7
	backlogWindow   = 7 * 24 * time.Hour
)

type Brief struct {
	Profile     string
	Language    string
	MaxStories  int
	EveryDay    string
	EveryDayMax int
	LeadWords   int
	StoryWords  int
	MaxDiagrams int
}

type Edition struct {
	Date        string
	Stories     []Story
	WithoutText int
	Tokens      int
	Skipped     []error
}

type Story struct {
	store.Candidate
	Review  store.Review
	Earlier bool
	Summary *store.Summary
	Err     error
}

type summaryResult struct {
	summary store.Summary
	reply   ai.Reply
	err     error
}

func Run(ctx context.Context, db *store.Store, model ai.Model, brief Brief, runAt time.Time, window time.Duration) (Edition, error) {
	edition := Edition{Date: runAt.Format(time.DateOnly)}
	candidates, err := db.Candidates(ctx, runAt.Add(-max(window, backlogWindow)), edition.Date, minScore)
	if err != nil {
		return edition, err
	}
	events, err := db.PublishedEvents(ctx, runAt.AddDate(0, 0, -eventMemoryDays).Format(time.DateOnly), edition.Date)
	if err != nil {
		return edition, err
	}
	reviews, err := db.Reviews(ctx, edition.Date)
	if err != nil {
		return edition, err
	}

	freshFrom := runAt.Add(-window)
	byID := map[int64]store.Candidate{}
	var pending []store.Candidate
	for _, candidate := range candidates {
		if candidate.HTML == "" {
			if !candidate.LatestAt.Before(freshFrom) {
				edition.WithoutText++
			}
			continue
		}
		byID[candidate.ItemID] = candidate
		if _, reviewed := reviews[candidate.ItemID]; !reviewed {
			pending = append(pending, candidate)
		}
	}
	knownEvents := slices.Clone(events)
	for batch := range slices.Chunk(pending, reviewBatch) {
		added, reply, err := reviewStories(ctx, model, brief, knownEvents, batch)
		if err != nil {
			return edition, fmt.Errorf("review stories: %w", err)
		}
		edition.record(reply)
		if err := db.SaveReviews(ctx, edition.Date, added); err != nil {
			return edition, fmt.Errorf("save reviews: %w", err)
		}
		for _, review := range added {
			reviews[review.ItemID] = review
			knownEvents = append(knownEvents, review.Event)
		}
	}

	summaries, err := db.Summaries(ctx, edition.Date)
	if err != nil {
		return edition, err
	}
	var ranked []store.Review
	var stories pool
	for _, candidate := range candidates {
		review, reviewed := reviews[candidate.ItemID]
		if !reviewed || candidate.HTML == "" {
			continue
		}
		ranked = append(ranked, review)
		if _, summarized := summaries[candidate.ItemID]; summarized {
			stories.done = append(stories.done, review)
		} else if candidate.LatestAt.Before(freshFrom) {
			stories.earlier = append(stories.earlier, review)
		} else {
			stories.fresh = append(stories.fresh, review)
		}
	}
	sortByScore(ranked)
	chosen := choose(stories, events, brief, brief.MaxStories-len(summaries))
	failures := map[int64]error{}
	lead := leadStory(ranked, chosen, summaries)
	for result := range summarizeAll(ctx, model, brief, chosen, byID, lead) {
		if ctx.Err() != nil {
			return edition, ctx.Err()
		}
		edition.record(result.reply)
		id := result.summary.ItemID
		if result.err != nil {
			failures[id] = result.err
			continue
		}
		if err := db.SaveSummary(ctx, edition.Date, result.summary); err != nil {
			return edition, fmt.Errorf("save summary: %w", err)
		}
		summaries[id] = result.summary
	}

	for _, review := range ranked {
		candidate := byID[review.ItemID]
		story := Story{Candidate: candidate, Review: review, Earlier: candidate.LatestAt.Before(freshFrom), Err: failures[review.ItemID]}
		if summary, done := summaries[review.ItemID]; done {
			story.Summary = &summary
		}
		edition.Stories = append(edition.Stories, story)
	}
	if len(failures) > 0 {
		return edition, fmt.Errorf("%d of %d summaries failed: run the command again to retry", len(failures), len(chosen))
	}
	return edition, nil
}

func (e *Edition) record(reply ai.Reply) {
	e.Tokens += reply.Tokens
	if reply.Skipped != nil {
		e.Skipped = append(e.Skipped, fmt.Errorf("used %s because %w", reply.Model, reply.Skipped))
	}
}

func leadStory(ranked, chosen []store.Review, summaries map[int64]store.Summary) int64 {
	for _, review := range ranked {
		if _, done := summaries[review.ItemID]; done {
			return review.ItemID
		}
		for _, c := range chosen {
			if c.ItemID == review.ItemID {
				return review.ItemID
			}
		}
	}
	return 0
}

func summarizeAll(ctx context.Context, model ai.Model, brief Brief, chosen []store.Review, stories map[int64]store.Candidate, lead int64) <-chan summaryResult {
	results := make(chan summaryResult, len(chosen))
	slots := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for _, review := range chosen {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			summary, reply, err := summarize(ctx, model, brief, stories[review.ItemID], review.ItemID == lead)
			results <- summaryResult{summary, reply, err}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
