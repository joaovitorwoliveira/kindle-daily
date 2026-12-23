package feed

import (
	"html"
	"regexp"
	"strings"
	"time"
)

type Source struct {
	Name string `toml:"name"`
	URL  string `toml:"feed"`
}

var Sources = []Source{
	{Name: "OpenAI", URL: "https://openai.com/news/rss.xml"},
	{Name: "Google AI", URL: "https://blog.google/innovation-and-ai/technology/ai/rss/"},
	{Name: "GitHub", URL: "https://blog.github.com/feed/"},
	{Name: "Meta Engineering", URL: "https://engineering.fb.com/feed/"},
	{Name: "The Decoder", URL: "https://the-decoder.com/feed/"},
}

type Item struct {
	Title       string
	URL         string
	Text        string
	PublishedAt time.Time
}

type TextKind string

const (
	TextEmpty    TextKind = "empty"
	TextHeadline TextKind = "headline"
	TextFull     TextKind = "full"
)

const FullTextWords = 100

var markup = regexp.MustCompile(`(?s)<!--.*?-->|<(?:"[^"]*"|'[^']*'|[^"'>])*>`)

func (i Item) TextKind() TextKind {
	switch words := len(strings.Fields(PlainText(i.Text))); {
	case words == 0:
		return TextEmpty
	case words < FullTextWords:
		return TextHeadline
	default:
		return TextFull
	}
}

func PlainText(text string) string {
	return html.UnescapeString(markup.ReplaceAllString(text, " "))
}
