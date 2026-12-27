package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
)

const (
	longestName    = 40
	longestSection = 30
	mostStories    = 20
	fewestWords    = 100
	mostWords      = 1500
	mostDiagrams   = 4
)

type Newspaper struct {
	Name         string            `toml:"name"`
	LanguageCode string            `toml:"language"`
	Language     language.Language `toml:"-"`
	MaxStories   int               `toml:"max_stories"`
	EveryDay     string            `toml:"every_day"`
	EveryDayMax  int               `toml:"every_day_max"`
	LeadWords    int               `toml:"lead_words"`
	StoryWords   int               `toml:"story_words"`
	MaxDiagrams  int               `toml:"max_diagrams"`
	AI           []ai.Choice       `toml:"ai"`
	Sources      []feed.Source     `toml:"sources"`
}

func Read(path string) (Newspaper, error) {
	newspaper := Newspaper{LanguageCode: language.Default, MaxStories: 4, EveryDayMax: mostStories, LeadWords: 650, StoryWords: 450}
	details, err := toml.DecodeFile(path, &newspaper)
	if errors.Is(err, os.ErrNotExist) {
		return Newspaper{}, fmt.Errorf("no newspaper settings at %s: copy config/newspaper.example.toml to that path and edit it", path)
	}
	if err != nil {
		return Newspaper{}, fmt.Errorf("%s: %w", path, err)
	}
	problems := newspaper.problems()
	newspaper.Language, err = language.Find(newspaper.LanguageCode)
	if err != nil {
		problems = append(problems, err)
	}
	for _, key := range details.Undecoded() {
		problems = append(problems, fmt.Errorf("unknown setting %s", key))
	}
	if len(problems) > 0 {
		return Newspaper{}, fmt.Errorf("%s has invalid settings:\n%w", path, errors.Join(problems...))
	}
	return newspaper, nil
}

func (n Newspaper) problems() []error {
	var problems []error
	report := func(valid bool, format string, args ...any) {
		if !valid {
			problems = append(problems, fmt.Errorf(format, args...))
		}
	}
	report(isLabel(n.Name) && utf8.RuneCountInString(n.Name) <= longestName, "name must have 1 to %d characters in one line", longestName)
	if err := epub.CheckName(n.Name); err != nil {
		problems = append(problems, fmt.Errorf("name: %w", err))
	}
	report(n.MaxStories >= 1 && n.MaxStories <= mostStories, "max_stories must be from 1 to %d", mostStories)
	report(n.EveryDay == "" || isLabel(n.EveryDay) && utf8.RuneCountInString(n.EveryDay) <= longestSection, "every_day must be one section name with up to %d characters", longestSection)
	report(n.EveryDayMax >= 1 && n.EveryDayMax <= mostStories, "every_day_max must be from 1 to %d", mostStories)
	report(n.EveryDay != "" || n.EveryDayMax == mostStories, "every_day_max needs every_day")
	report(n.StoryWords >= fewestWords && n.StoryWords <= mostWords, "story_words must be from %d to %d", fewestWords, mostWords)
	report(n.LeadWords >= n.StoryWords && n.LeadWords <= mostWords, "lead_words must be from story_words to %d", mostWords)
	report(n.MaxDiagrams >= 0 && n.MaxDiagrams <= mostDiagrams, "max_diagrams must be from 0 to %d", mostDiagrams)
	report(len(n.AI) > 0, "add at least one [[ai]]")
	chosen := map[ai.Choice]bool{}
	for i, choice := range n.AI {
		if err := choice.Check(); err != nil {
			problems = append(problems, fmt.Errorf("ai %d: %w", i+1, err))
			continue
		}
		choice = choice.WithDefaultModel()
		report(!chosen[choice], "ai %d repeats %s with the same model", i+1, choice.Use)
		chosen[choice] = true
	}
	report(len(n.Sources) > 0, "add at least one [[sources]]")
	used := map[string]bool{}
	for i, source := range n.Sources {
		report(isLabel(source.Name), "source %d needs a name in one line", i+1)
		report(!used[source.Name], "two sources have the name %q", source.Name)
		used[source.Name] = true
		report(isWebAddress(source.URL), "source %d needs a feed that starts with https:// or http://", i+1)
	}
	return problems
}

func isLabel(text string) bool {
	unprintable := func(r rune) bool { return !unicode.IsPrint(r) }
	return text != "" && strings.TrimSpace(text) == text && !strings.ContainsFunc(text, unprintable)
}

func isWebAddress(text string) bool {
	address, err := url.Parse(text)
	return err == nil && address.Host != "" && (address.Scheme == "https" || address.Scheme == "http")
}
