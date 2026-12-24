package language

import (
	"embed"
	"fmt"
	"io/fs"
	"strconv"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const Default = "en"

//go:embed files/*.toml
var files embed.FS

type Language struct {
	Code      string   `toml:"-"`
	Name      string   `toml:"name"`
	LongDate  string   `toml:"long_date"`
	ShortDate string   `toml:"short_date"`
	Weekdays  []string `toml:"weekdays"`
	Months    []string `toml:"months"`
	Edition   Edition  `toml:"edition"`
	Notice    Notice   `toml:"notice"`
}

type Edition struct {
	FrontPage    string `toml:"front_page"`
	Contents     string `toml:"contents"`
	OneStory     string `toml:"one_story"`
	ManyStories  string `toml:"many_stories"`
	OneMinute    string `toml:"one_minute"`
	ManyMinutes  string `toml:"many_minutes"`
	StoryMinutes string `toml:"story_minutes"`
}

type Notice struct {
	SubjectMissing    string `toml:"subject_missing"`
	SubjectIncomplete string `toml:"subject_incomplete"`
	Missing           string `toml:"missing"`
	Incomplete        string `toml:"incomplete"`
	Problem           string `toml:"problem"`
	Details           string `toml:"details"`
	Retry             string `toml:"retry"`
	Next              string `toml:"next"`
}

func Find(code string) (Language, error) {
	for _, known := range Codes() {
		if known == code {
			language := Language{Code: code}
			_, err := toml.DecodeFS(files, "files/"+code+".toml", &language)
			return language, err
		}
	}
	return Language{}, fmt.Errorf("language must be one of: %s", strings.Join(Codes(), ", "))
}

func Codes() []string {
	paths, _ := fs.Glob(files, "files/*.toml")
	var codes []string
	for _, path := range paths {
		codes = append(codes, strings.TrimSuffix(strings.TrimPrefix(path, "files/"), ".toml"))
	}
	return codes
}

func (l Language) FormatLongDate(day time.Time) string { return l.formatDate(l.LongDate, day) }

func (l Language) FormatShortDate(day time.Time) string { return l.formatDate(l.ShortDate, day) }

func (l Language) formatDate(pattern string, day time.Time) string {
	return strings.NewReplacer(
		"{weekday}", l.Weekdays[day.Weekday()],
		"{day}", strconv.Itoa(day.Day()),
		"{month}", l.Months[day.Month()-1],
		"{year}", strconv.Itoa(day.Year()),
	).Replace(pattern)
}

func (e Edition) CountStories(number int) string {
	return count(number, e.OneStory, e.ManyStories)
}

func (e Edition) CountMinutes(number int) string {
	return count(number, e.OneMinute, e.ManyMinutes)
}

func (e Edition) CountStoryMinutes(number int) string {
	return count(number, e.StoryMinutes, e.StoryMinutes)
}

func count(number int, one, many string) string {
	text := many
	if number == 1 {
		text = one
	}
	return strings.ReplaceAll(text, "{number}", strconv.Itoa(number))
}
