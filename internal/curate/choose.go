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
	chosen     []store.Review
	usedEvents map[string]bool
	inSection  map[string]int
}

func choose(stories pool, publishedEvents []string, everyDay string, places int) []store.Review {
	selected := selection{usedEvents: map[string]bool{}, inSection: map[string]int{}}
	for _, event := range publishedEvents {
		selected.usedEvents[event] = true
	}
	for _, review := range stories.done {
		selected.count(review)
	}
	daily := strings.ToLower(everyDay)
	isDaily := func(review store.Review) bool { return sectionKey(review) == daily }
	if everyDay != "" && selected.inSection[daily] == 0 {
		selected.fill(only(slices.Concat(stories.fresh, stories.earlier), isDaily), min(1, places))
	}
	isOther := func(review store.Review) bool { return !isDaily(review) }
	selected.fill(only(stories.fresh, isOther), places)
	selected.fill(only(stories.earlier, isOther), places)
	return selected.chosen
}

func (s *selection) fill(reviews []store.Review, places int) {
	for len(s.chosen) < places {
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

func only(reviews []store.Review, wanted func(store.Review) bool) []store.Review {
	var kept []store.Review
	for _, review := range reviews {
		if wanted(review) {
			kept = append(kept, review)
		}
	}
	return kept
}

func sectionKey(review store.Review) string { return strings.ToLower(review.Section) }

func sortByScore(reviews []store.Review) {
	slices.SortStableFunc(reviews, func(a, b store.Review) int { return cmp.Compare(b.Score, a.Score) })
}
