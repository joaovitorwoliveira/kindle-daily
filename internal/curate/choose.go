package curate

import (
	"cmp"
	"slices"
	"strings"

	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const minScore = 7

type pool struct {
	done    []store.Review
	fresh   []store.Review
	earlier []store.Review
}

type selection struct {
	places     int
	chosen     []store.Review
	usedEvents map[string]bool
	inSection  map[string]int
}

func choose(stories pool, publishedEvents []string, places int) []store.Review {
	selected := selection{places: places, usedEvents: map[string]bool{}, inSection: map[string]int{}}
	for _, event := range publishedEvents {
		selected.usedEvents[event] = true
	}
	for _, review := range stories.done {
		selected.count(review)
	}
	selected.fill(stories.fresh)
	selected.fill(stories.earlier)
	return selected.chosen
}

func (s *selection) fill(reviews []store.Review) {
	for len(s.chosen) < s.places {
		best, found := s.best(reviews)
		if !found {
			return
		}
		s.chosen = append(s.chosen, best)
		s.count(best)
	}
}

func (s *selection) best(reviews []store.Review) (best store.Review, found bool) {
	bestValue := 0
	for _, review := range reviews {
		if review.Score < minScore || s.usedEvents[review.Event] {
			continue
		}
		value := review.Score - s.inSection[sectionKey(review)]
		if !found || value > bestValue || value == bestValue && review.Score > best.Score {
			best, bestValue, found = review, value, true
		}
	}
	return best, found
}

func (s *selection) count(review store.Review) {
	s.usedEvents[review.Event] = true
	s.inSection[sectionKey(review)]++
}

func sectionKey(review store.Review) string { return strings.ToLower(review.Section) }

func sortByScore(reviews []store.Review) {
	slices.SortStableFunc(reviews, func(a, b store.Review) int { return cmp.Compare(b.Score, a.Score) })
}
