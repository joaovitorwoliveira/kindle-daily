package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

const claude = "[[ai]]\nuse = \"claude\"\n"

const source = claude + runway

const runway = "[[sources]]\nname = \"Runway\"\nfeed = \"https://runway.example/rss\"\n"

func readText(t *testing.T, text string) (Newspaper, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "newspaper.toml")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return Read(path)
}

func TestExampleIsValid(t *testing.T) {
	if _, err := Read("../../config/newspaper.example.toml"); err != nil {
		t.Error(err)
	}
}

func TestLimitsAreOptional(t *testing.T) {
	newspaper, err := readText(t, "name = \"Fashion Daily\"\nmax_stories = 2\n"+source)
	if err != nil {
		t.Fatal(err)
	}
	if newspaper.MaxStories != 2 || newspaper.LeadWords != 650 || newspaper.StoryWords != 450 {
		t.Errorf("got %+v", newspaper)
	}
	if want := (feed.Source{Name: "Runway", URL: "https://runway.example/rss"}); newspaper.Sources[0] != want {
		t.Errorf("got source %+v, want %+v", newspaper.Sources[0], want)
	}
}

func TestTheDailySubjectIsOptional(t *testing.T) {
	for setting, want := range map[string]string{"": "", "every_day = \"System Design\"\n": "System Design"} {
		newspaper, err := readText(t, "name = \"News\"\n"+setting+source)
		if err != nil {
			t.Fatal(err)
		}
		if newspaper.EveryDay != want {
			t.Errorf("%q: got %q, want %q", setting, newspaper.EveryDay, want)
		}
	}
}

func TestTheDailySubjectHasNoLimitUnlessChosen(t *testing.T) {
	for setting, want := range map[string]int{"": mostStories, "every_day_max = 1\n": 1} {
		newspaper, err := readText(t, "name = \"News\"\nevery_day = \"System Design\"\n"+setting+source)
		if err != nil {
			t.Fatal(err)
		}
		if newspaper.EveryDayMax != want {
			t.Errorf("%q: got %d, want %d", setting, newspaper.EveryDayMax, want)
		}
	}
}

func TestDiagramsAreOffUnlessChosen(t *testing.T) {
	for setting, want := range map[string]int{"": 0, "max_diagrams = 2\n": 2} {
		newspaper, err := readText(t, "name = \"News\"\n"+setting+source)
		if err != nil {
			t.Fatal(err)
		}
		if newspaper.MaxDiagrams != want {
			t.Errorf("%q: got %d, want %d", setting, newspaper.MaxDiagrams, want)
		}
	}
}

func TestLanguageIsEnglishUnlessChosen(t *testing.T) {
	for setting, want := range map[string]string{"": "English", "language = \"pt-BR\"\n": "Brazilian Portuguese"} {
		newspaper, err := readText(t, "name = \"News\"\n"+setting+source)
		if err != nil {
			t.Fatal(err)
		}
		if newspaper.Language.Name != want {
			t.Errorf("%q: got %q, want %q", setting, newspaper.Language.Name, want)
		}
	}
}

func TestTheAIOrderIsKept(t *testing.T) {
	newspaper, err := readText(t, "name = \"News\"\n"+claude+"model = \"claude-custom\"\n[[ai]]\nuse = \"antigravity\"\n"+source)
	if err != nil {
		t.Fatal(err)
	}
	want := []ai.Choice{{Use: "claude", Model: "claude-custom"}, {Use: "antigravity"}, {Use: "claude"}}
	if !slices.Equal(newspaper.AI, want) {
		t.Errorf("got %+v, want %+v", newspaper.AI, want)
	}
}

func TestInvalidSettingsAreExplained(t *testing.T) {
	const name = "name = \"News\"\n"
	tests := map[string]struct{ text, want string }{
		"no name":            {source, "name must have"},
		"long name":          {"name = \"" + strings.Repeat("a", 41) + "\"\n" + source, "name must have"},
		"name in two lines":  {"name = \"News\\nToday\"\n" + source, "name must have"},
		"unknown letters":    {"name = \"朝刊\"\n" + source, "cover font"},
		"unknown language":   {name + "language = \"Klingon\"\n" + source, "language must be one of: en"},
		"no stories":         {name + "max_stories = 0\n" + source, "max_stories must be"},
		"two daily subjects": {name + "every_day = [\"A\", \"B\"]\n" + source, "every_day"},
		"long daily subject": {name + "every_day = \"" + strings.Repeat("a", 31) + "\"\n" + source, "every_day must be"},
		"no daily stories":   {name + "every_day = \"A\"\nevery_day_max = 0\n" + source, "every_day_max must be from 1 to 20"},
		"limit of nothing":   {name + "every_day_max = 1\n" + source, "every_day_max needs every_day"},
		"short summaries":    {name + "story_words = 10\n" + source, "story_words must be"},
		"lead is shorter":    {name + "lead_words = 300\n" + source, "lead_words must be"},
		"many diagrams":      {name + "max_diagrams = 5\n" + source, "max_diagrams must be from 0 to 4"},
		"no sources":         {name + claude, "at least one [[sources]]"},
		"repeated source":    {name + source + runway, `two sources have the name "Runway"`},
		"feed is not a link": {name + "[[sources]]\nname = \"A\"\nfeed = \"runway.example\"\n", "source 1 needs a feed"},
		"misspelled setting": {name + "max_storys = 3\n" + source, "unknown setting max_storys"},
		"misspelled feed":    {name + "[[sources]]\nname = \"A\"\nurl = \"https://a.example\"\n", "unknown setting sources.url"},
		"no ai":              {name + runway, "at least one [[ai]]"},
		"unknown ai":         {name + "[[ai]]\nuse = \"clod\"\n" + runway, "ai 1: use must be one of"},
		"repeated ai":        {name + claude + "model = \"claude-sonnet-5-6\"\n" + source, "ai 2 repeats claude"},
		"misspelled ai":      {name + claude + "modle = \"a\"\n" + runway, "unknown setting ai.modle"},
		"broken file":        {"name = News\n", "line 1"},
	}
	for name, test := range tests {
		if _, err := readText(t, test.text); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: got %v, want %q", name, err, test.want)
		}
	}
}

func TestMissingFileIsExplained(t *testing.T) {
	_, err := Read(filepath.Join(t.TempDir(), "none.toml"))
	if err == nil || !strings.Contains(err.Error(), "config/newspaper.example.toml") {
		t.Errorf("got %v", err)
	}
}
