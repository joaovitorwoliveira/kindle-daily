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
	daily      string
	dailyMax   int
}

func choose(stories pool, publishedEvents []string, brief Brief, places int) []store.Review {
	selected := selection{
		usedEvents: map[string]bool{},
		inSection:  map[string]int{},
		daily:      strings.ToLower(brief.EveryDay),
		dailyMax:   brief.EveryDayMax,
	}
	for _, event := range publishedEvents {
		selected.usedEvents[event] = true
	}
	for _, review := range stories.done {
		selected.count(review)
	}
	if brief.EveryDay != "" && selected.inSection[selected.daily] == 0 {
		selected.fill(inSection(brief.EveryDay, stories.fresh, stories.earlier), min(1, places))
	}
	selected.fill(stories.fresh, places)
	selected.fill(stories.earlier, places)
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
		if review.Score < minScore || s.usedEvents[review.Event] || s.dailyIsFull(review) {
			continue
		}
		value := review.Score - s.inSection[sectionKey(review)]
		if !found || value > bestValue || value == bestValue && review.Score > best.Score {
			best, bestValue, found = review, value, true
		}
	}
	return best, found
}

func (s *selection) dailyIsFull(review store.Review) bool {
	return s.daily != "" && sectionKey(review) == s.daily && s.inSection[s.daily] >= s.dailyMax
}

func (s *selection) count(review store.Review) {
	s.usedEvents[review.Event] = true
	s.inSection[sectionKey(review)]++
}

func inSection(section string, groups ...[]store.Review) []store.Review {
	return slices.DeleteFunc(slices.Concat(groups...), func(review store.Review) bool {
		return sectionKey(review) != strings.ToLower(section)
	})
}

func sectionKey(review store.Review) string { return strings.ToLower(review.Section) }

func sortByScore(reviews []store.Review) {
	slices.SortStableFunc(reviews, func(a, b store.Review) int { return cmp.Compare(b.Score, a.Score) })
}
