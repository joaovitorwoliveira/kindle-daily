package curate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

type fakeEditor struct {
	mu           sync.Mutex
	scores       map[string]int
	events       map[string]string
	failing      map[string]bool
	summaryWords int
	reviewed     []string
	known        []string
	batches      []int
	everyDay     []string
	targets      map[string]int
	languages    []string
	lengths      map[string]int
	sections     map[string]string
	articles     map[string]string
	maxDiagrams  []int
	diagrams     []diagramChoice
}

func (f *fakeEditor) Ask(_ context.Context, request ai.Request) (ai.Reply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var answer any
	if request.Schema == reviewSchema {
		var input reviewInput
		if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
			return ai.Reply{}, err
		}
		f.known = input.KnownEvents
		f.everyDay = append(f.everyDay, input.EveryDaySection)
		f.batches = append(f.batches, len(input.Stories))
		f.languages = append(f.languages, input.Language)
		var reviews []map[string]any
		for _, story := range input.Stories {
			f.reviewed = append(f.reviewed, story.Title)
			f.lengths[story.Title] = story.Words
			event := f.events[story.Title]
			if event == "" {
				event = "event " + story.Title
			}
			section := f.sections[story.Title]
			if section == "" {
				section = "Section " + story.Title
			}
			reviews = append(reviews, map[string]any{
				"id": story.ID, "score": f.scores[story.Title], "reason": "Because.", "section": section, "event": event,
			})
		}
		answer = map[string]any{"reviews": reviews}
	} else {
		var input summaryInput
		if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
			return ai.Reply{}, err
		}
		f.targets[input.Title] = input.TargetWords
		f.articles[input.Title] = input.Article
		f.maxDiagrams = append(f.maxDiagrams, input.MaxDiagrams)
		f.languages = append(f.languages, input.Language)
		if f.failing[input.Title] {
			return ai.Reply{}, errors.New("no summary")
		}
		answer = map[string]any{
			"headline": input.Title, "deck": "Deck.", "paragraphs": []string{strings.Repeat("word ", f.summaryWords)},
			"diagrams": f.diagrams,
		}
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return ai.Reply{}, err
	}
	return ai.Reply{Answer: encoded, Model: "fake", Tokens: 10}, request.Check(encoded)
}

func newEditor(scores map[string]int) *fakeEditor {
	return &fakeEditor{scores: scores, events: map[string]string{}, failing: map[string]bool{}, targets: map[string]int{}, lengths: map[string]int{}, sections: map[string]string{}, articles: map[string]string{}, summaryWords: 400}
}

func openStore(t *testing.T) *store.Store {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

var brief = Brief{Profile: "Reader", Language: "English", MaxStories: 4, LeadWords: 650, StoryWords: 450}

var today = time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)

func runEdition(t *testing.T, db *store.Store, editor *fakeEditor, day time.Time) (Edition, error) {
	t.Helper()
	return Run(t.Context(), db, editor, brief, day, 24*time.Hour)
}

func chosenTitles(edition Edition) []string {
	var titles []string
	for _, story := range edition.Stories {
		if story.Summary != nil {
			titles = append(titles, story.Title)
		}
	}
	return titles
}

func assertChosen(t *testing.T, edition Edition, want ...string) {
	t.Helper()
	if got := chosenTitles(edition); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("chosen %v, want %v", got, want)
	}
}

func addStories(t *testing.T, db *store.Store, runAt time.Time, titles ...string) {
	t.Helper()
	batch := store.Batch{RunAt: runAt, Source: "Blog"}
	for _, title := range titles {
		batch.Entries = append(batch.Entries, store.Entry{Key: "https://blog/" + title, Item: feed.Item{
			Title: title, URL: "https://blog/" + title, Text: "<p>" + strings.Repeat("fact ", 1000) + "</p>", PublishedAt: runAt.Add(-time.Hour),
		}})
	}
	if err := db.Save(t.Context(), batch); err != nil {
		t.Fatal(err)
	}
}

func TestEditionKeepsTheFourBestStories(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b", "c", "d", "e", "f")
	editor := newEditor(map[string]int{"a": 7, "b": 10, "c": 9, "d": 8, "e": 8, "f": 6})
	editor.summaryWords = 790
	edition, err := runEdition(t, db, editor, today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "b", "c", "d", "e")
	if editor.targets["b"] != 650 || editor.targets["c"] != 450 {
		t.Errorf("targets: %v", editor.targets)
	}
	words := 0
	for _, story := range edition.Stories {
		if story.Summary != nil {
			words += story.Summary.Words
		}
	}
	if minutes := epub.MinutesToRead(words); minutes > 15 {
		t.Errorf("the edition takes %d minutes", minutes)
	}
}

func TestBriefSetsTheNumberAndLengthOfTheStories(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b", "c")
	editor := newEditor(map[string]int{"a": 7, "b": 10, "c": 9})
	editor.summaryWords = 100
	short := Brief{Profile: "Reader", MaxStories: 2, LeadWords: 200, StoryWords: 120}
	edition, err := Run(t.Context(), db, editor, short, today, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "b", "c")
	if editor.targets["b"] != 200 || editor.targets["c"] != 120 {
		t.Errorf("targets: %v", editor.targets)
	}

	editor.summaryWords = 400
	addStories(t, db, today.AddDate(0, 0, 1), "d")
	editor.scores["d"] = 9
	if _, err := Run(t.Context(), db, editor, short, today.AddDate(0, 0, 1), 24*time.Hour); err == nil {
		t.Error("a summary of 400 words was accepted for a target of 200")
	}
}

func TestTheModelKnowsTheLanguage(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "Best")
	editor := newEditor(map[string]int{"Best": 9})
	spanish := brief
	spanish.Language = "Spanish"
	if _, err := Run(t.Context(), db, editor, spanish, today, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if want := []string{"Spanish", "Spanish"}; !slices.Equal(editor.languages, want) {
		t.Errorf("got languages %q, want %q", editor.languages, want)
	}
}

func TestTheModelKnowsTheLengthOfTheWholeArticle(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "Best")
	editor := newEditor(map[string]int{"Best": 9})
	if _, err := runEdition(t, db, editor, today); err != nil {
		t.Fatal(err)
	}
	if got := editor.lengths["Best"]; got != 1000 {
		t.Errorf("got %d words, want 1000", got)
	}
}

func TestWeakDayHasNoStories(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b")
	edition, err := runEdition(t, db, newEditor(map[string]int{"a": 6, "b": 2}), today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition)
}

func TestOnlyOneStoryPerEvent(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b")
	editor := newEditor(map[string]int{"a": 8, "b": 9})
	editor.events = map[string]string{"a": "Launch", "b": "launch"}
	edition, err := runEdition(t, db, editor, today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "b")
}

func TestSubjectsShareTheEdition(t *testing.T) {
	tests := map[string]struct {
		scores   map[string]int
		sections map[string]string
		want     []string
	}{
		"one strong subject leaves room for others": {
			scores:   map[string]int{"a": 9, "b": 8, "c": 8, "d": 8, "e": 7, "f": 7},
			sections: map[string]string{"a": "Economy", "b": "Economy", "c": "economy", "d": "Economy", "e": "Football", "f": "Gardening"},
			want:     []string{"a", "b", "e", "f"},
		},
		"a much better story beats a new subject": {
			scores:   map[string]int{"a": 10, "b": 10, "c": 10, "d": 10, "e": 7},
			sections: map[string]string{"a": "Economy", "b": "Economy", "c": "Economy", "d": "Economy", "e": "Football"},
			want:     []string{"a", "b", "c", "d"},
		},
		"a single subject fills the edition": {
			scores:   map[string]int{"a": 9, "b": 8, "c": 7, "d": 7},
			sections: map[string]string{"a": "Economy", "b": "Economy", "c": "Economy", "d": "Economy"},
			want:     []string{"a", "b", "c", "d"},
		},
		"a weak story never enters for variety": {
			scores:   map[string]int{"a": 9, "b": 8, "c": 6},
			sections: map[string]string{"a": "Economy", "b": "Economy", "c": "Football"},
			want:     []string{"a", "b"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			db := openStore(t)
			editor := newEditor(test.scores)
			editor.sections = test.sections
			titles := slices.Sorted(maps.Keys(test.scores))
			addStories(t, db, today, titles...)
			edition, err := runEdition(t, db, editor, today)
			if err != nil {
				t.Fatal(err)
			}
			assertChosen(t, edition, test.want...)
		})
	}
}

func TestLaterStoriesDoNotRepeatTheEventsOfTheEdition(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a")
	editor := newEditor(map[string]int{"a": 9, "b": 9})
	editor.events = map[string]string{"a": "launch", "b": "launch"}
	if _, err := runEdition(t, db, editor, today); err != nil {
		t.Fatal(err)
	}
	later := today.Add(time.Hour)
	addStories(t, db, later, "b")
	edition, err := runEdition(t, db, editor, later)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "a")
}

func TestManyStoriesAreReviewedInBatches(t *testing.T) {
	db := openStore(t)
	editor := newEditor(map[string]int{"story 00": 9})
	var titles []string
	for i := range 60 {
		titles = append(titles, fmt.Sprintf("story %02d", i))
	}
	addStories(t, db, today, titles...)
	edition, err := runEdition(t, db, editor, today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "story 00")
	if want := []int{50, 10}; !slices.Equal(editor.batches, want) {
		t.Errorf("got batches of %v, want %v", editor.batches, want)
	}
	if len(editor.known) != 50 || editor.known[0] != "event story 00" {
		t.Errorf("the second batch knew the events %v", editor.known)
	}
}

func TestWeakDaysUseGoodStoriesFromTheLastDays(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b", "c", "d", "e", "f", "weak")
	editor := newEditor(map[string]int{"a": 9, "b": 9, "c": 9, "d": 9, "e": 8, "f": 7, "weak": 6, "new": 7})
	edition, err := runEdition(t, db, editor, today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "a", "b", "c", "d")

	tomorrow := today.AddDate(0, 0, 1)
	addStories(t, db, tomorrow, "new")
	editor.reviewed = nil
	edition, err = runEdition(t, db, editor, tomorrow)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "e", "new", "f")
	if want := []string{"new", "e", "f"}; !slices.Equal(editor.reviewed, want) {
		t.Errorf("reviewed %v, want %v", editor.reviewed, want)
	}
	for _, story := range edition.Stories {
		if story.Earlier != (story.Title != "new") {
			t.Errorf("%s: earlier is %t", story.Title, story.Earlier)
		}
	}
	stories, err := db.EditionStories(t.Context(), edition.Date)
	if err != nil || len(stories) != 3 {
		t.Errorf("the newspaper has %d stories, %v", len(stories), err)
	}
}

func TestTheDailySubjectKeepsOnePlace(t *testing.T) {
	news := map[string]int{"a": 10, "b": 10, "c": 9, "d": 9}
	tests := map[string]struct {
		earlier, fresh map[string]int
		want           []string
	}{
		"a new story": {
			fresh: map[string]int{"design": 7},
			want:  []string{"a", "b", "c", "design"},
		},
		"an earlier story when today has none": {
			earlier: map[string]int{"design": 8},
			want:    []string{"a", "b", "c", "design"},
		},
		"the best of the week, only one": {
			earlier: map[string]int{"design 1": 9, "design 2": 8},
			fresh:   map[string]int{"design 3": 7},
			want:    []string{"a", "b", "c", "design 1"},
		},
		"never a weak story": {
			fresh: map[string]int{"design": 6},
			want:  []string{"a", "b", "c", "d"},
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			db := openStore(t)
			editor := newEditor(maps.Clone(news))
			for _, stories := range []map[string]int{test.earlier, test.fresh} {
				for title, score := range stories {
					editor.scores[title] = score
					editor.sections[title] = "system design"
				}
			}
			addStories(t, db, today.AddDate(0, 0, -3), slices.Sorted(maps.Keys(test.earlier))...)
			addStories(t, db, today, slices.Concat(slices.Sorted(maps.Keys(news)), slices.Sorted(maps.Keys(test.fresh)))...)
			withDesign := brief
			withDesign.EveryDay, withDesign.EveryDayMax = "System Design", 20
			for range 2 {
				edition, err := Run(t.Context(), db, editor, withDesign, today, 24*time.Hour)
				if err != nil {
					t.Fatal(err)
				}
				if got := slices.Sorted(slices.Values(chosenTitles(edition))); !slices.Equal(got, test.want) {
					t.Errorf("chosen %v, want %v", got, test.want)
				}
			}
			if want := []string{"System Design"}; !slices.Equal(editor.everyDay, want) {
				t.Errorf("the model was told %q, want %q", editor.everyDay, want)
			}
		})
	}
}

func TestTheDailySubjectStopsAtItsLimit(t *testing.T) {
	tests := map[string]struct {
		limit int
		want  []string
	}{
		"one":      {limit: 1, want: []string{"design 2", "news"}},
		"two":      {limit: 2, want: []string{"design 1", "design 2", "news"}},
		"no limit": {limit: 20, want: []string{"design 1", "design 2", "design 3", "news"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			db := openStore(t)
			addStories(t, db, today, "design 1", "design 2", "design 3", "news")
			editor := newEditor(map[string]int{"design 1": 9, "design 2": 10, "design 3": 8, "news": 7})
			for _, title := range []string{"design 1", "design 2", "design 3"} {
				editor.sections[title] = "System Design"
			}
			withDesign := brief
			withDesign.EveryDay, withDesign.EveryDayMax = "system design", test.limit
			for range 2 {
				edition, err := Run(t.Context(), db, editor, withDesign, today, 24*time.Hour)
				if err != nil {
					t.Fatal(err)
				}
				if got := slices.Sorted(slices.Values(chosenTitles(edition))); !slices.Equal(got, test.want) {
					t.Errorf("chosen %v, want %v", got, test.want)
				}
			}
		})
	}
}

func TestNewStoriesComeBeforeBetterEarlierOnes(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "earlier")
	tomorrow := today.AddDate(0, 0, 1)
	addStories(t, db, tomorrow, "a", "b", "c", "d")
	editor := newEditor(map[string]int{"earlier": 10, "a": 7, "b": 7, "c": 7, "d": 7})
	edition, err := runEdition(t, db, editor, tomorrow)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "a", "b", "c", "d")
}

func TestOldStoriesAreForgotten(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "old")
	edition, err := runEdition(t, db, nil, today.AddDate(0, 0, 8))
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition)
}

func TestTheNextDayDoesNotRepeatStoriesOrEvents(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a")
	editor := newEditor(map[string]int{"a": 9, "b": 9, "c": 8})
	editor.events = map[string]string{"a": "launch", "b": "launch"}
	if _, err := runEdition(t, db, editor, today); err != nil {
		t.Fatal(err)
	}
	tomorrow := today.AddDate(0, 0, 1)
	addStories(t, db, tomorrow, "b", "c")
	edition, err := Run(t.Context(), db, editor, brief, tomorrow, 7*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "c")
	if len(edition.Stories) != 2 || fmt.Sprint(editor.known) != "[launch]" {
		t.Errorf("reviewed %d stories with events %v", len(edition.Stories), editor.known)
	}
}

func TestRunningAgainReusesFinishedWork(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b")
	if _, err := runEdition(t, db, newEditor(map[string]int{"a": 9, "b": 3}), today); err != nil {
		t.Fatal(err)
	}
	edition, err := Run(t.Context(), db, nil, brief, today, 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "a")
	if edition.Tokens != 0 {
		t.Errorf("the second run reported %d tokens", edition.Tokens)
	}
}

func TestNewStoriesOnlyFillFreePlaces(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b", "c")
	editor := newEditor(map[string]int{"a": 7, "b": 7, "c": 7, "d": 9, "e": 10})
	if _, err := runEdition(t, db, editor, today); err != nil {
		t.Fatal(err)
	}
	later := today.Add(time.Hour)
	addStories(t, db, later, "d", "e")
	edition, err := runEdition(t, db, editor, later)
	if err != nil {
		t.Fatal(err)
	}
	if got := chosenTitles(edition); len(got) != 4 || got[0] != "e" {
		t.Errorf("chosen %v", got)
	}
	if len(editor.reviewed) != 5 {
		t.Errorf("reviewed %v", editor.reviewed)
	}
}

func TestFailedSummaryKeepsTheOthersAndIsRetried(t *testing.T) {
	db := openStore(t)
	addStories(t, db, today, "a", "b")
	editor := newEditor(map[string]int{"a": 9, "b": 8})
	editor.failing["a"] = true
	edition, err := runEdition(t, db, editor, today)
	if err == nil {
		t.Fatal("the failed summary was not reported")
	}
	assertChosen(t, edition, "b")

	retry := newEditor(nil)
	edition, err = runEdition(t, db, retry, today)
	if err != nil {
		t.Fatal(err)
	}
	assertChosen(t, edition, "a", "b")
	if len(retry.reviewed) != 0 || len(retry.targets) != 1 {
		t.Errorf("the retry reviewed %v and summarized %v", retry.reviewed, retry.targets)
	}
}

func TestStoriesWithoutTheArticleAreCountedButNotReviewed(t *testing.T) {
	db := openStore(t)
	batch := store.Batch{RunAt: today, Source: "Blog", Entries: []store.Entry{{Key: "https://blog/x", Item: feed.Item{Title: "x", URL: "https://blog/x"}}}}
	if err := db.Save(t.Context(), batch); err != nil {
		t.Fatal(err)
	}
	edition, err := Run(t.Context(), db, nil, brief, today, 24*time.Hour)
	if err != nil || edition.WithoutText != 1 || len(edition.Stories) != 0 {
		t.Errorf("got %+v, %v", edition, err)
	}
}

func TestInvalidReviewsAreRefused(t *testing.T) {
	stories := []store.Candidate{{ItemID: 1}, {ItemID: 2}}
	const valid = `{"id":1,"score":7,"reason":"r","section":"s","event":"e"}`
	tests := map[string]string{
		"unknown story":  valid + `,{"id":3,"score":7,"reason":"r","section":"s","event":"e"}`,
		"repeated story": valid + `,` + valid,
		"missing story":  valid,
		"score above 10": valid + `,{"id":2,"score":11,"reason":"r","section":"s","event":"e"}`,
		"negative score": valid + `,{"id":2,"score":-1,"reason":"r","section":"s","event":"e"}`,
		"empty reason":   valid + `,{"id":2,"score":7,"reason":" ","section":"s","event":"e"}`,
	}
	for name, reviews := range tests {
		if _, err := readReviews([]byte(`{"reviews":[`+reviews+`]}`), stories); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestLongOrEmptySummariesAreRefused(t *testing.T) {
	for name, paragraph := range map[string]string{"long": strings.Repeat("word ", 800), "empty": " "} {
		answer, err := json.Marshal(summaryAnswer{Headline: "Headline", Deck: "Deck", Paragraphs: []string{paragraph}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readSummary(answer, 800, nil, 0); err == nil {
			t.Errorf("%s summary was accepted", name)
		}
	}
}

func TestShortArticlesGetShorterSummaries(t *testing.T) {
	if got := brief.targetWords(200, true); got != 150 {
		t.Errorf("got %d words, want 150", got)
	}
}
