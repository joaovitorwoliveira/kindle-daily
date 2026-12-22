// Package feed downloads and parses the news feeds.
package feed

import (
	"html"
	"regexp"
	"strings"
	"time"
)

type Source struct {
	Name string
	URL  string
}

var Sources = []Source{
	{Name: "OpenAI", URL: "https://openai.com/news/rss.xml"},
	{Name: "Google AI", URL: "https://blog.google/innovation-and-ai/technology/ai/rss/"},
	{Name: "GitHub", URL: "https://blog.github.com/feed/"},
	{Name: "Meta Engineering", URL: "https://engineering.fb.com/feed/"},
}

// Item is one feed entry exactly as the source published it.
type Item struct {
	Title       string
	URL         string
	Text        string
	PublishedAt time.Time // zero when the feed gives no usable date
}

type TextKind string

const (
	TextEmpty    TextKind = "empty"
	TextHeadline TextKind = "headline"
	TextFull     TextKind = "full"
)

const fullTextWords = 100

var markup = regexp.MustCompile(`(?s)<!--.*?-->|<(?:"[^"]*"|'[^']*'|[^"'>])*>`)

// TextKind labels how much readable text the feed provided, ignoring HTML.
func (i Item) TextKind() TextKind {
	plain := html.UnescapeString(markup.ReplaceAllString(i.Text, " "))
	switch words := len(strings.Fields(plain)); {
	case words == 0:
		return TextEmpty
	case words < fullTextWords:
		return TextHeadline
	default:
		return TextFull
	}
}
