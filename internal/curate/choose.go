package curate

import (
	"cmp"
	"slices"
	"strings"

	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const minScore = 7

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
