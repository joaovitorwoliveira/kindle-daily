package feed

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/download"
)

func fetchBody(t *testing.T, body string) ([]Item, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(body))
	}))
	defer server.Close()
	return Fetch(t.Context(), Source{Name: "test", URL: server.URL})
}

func TestFetchKeepsRSSFieldsAndIgnoresExtensions(t *testing.T) {
	items, err := fetchBody(t, `<?xml version="1.0"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:atom="http://www.w3.org/2005/Atom">
<channel><title>Blog</title>
<item><title>Q&amp;A</title><link> https://news.example/1 </link><atom:link href="https://other.example"/>
<description>Summary</description><media:description>Photo caption</media:description>
<content:encoded><![CDATA[<p>Whole article</p>]]></content:encoded><pubDate>Mon, 21 Dec 2026 14:00:00 -0300</pubDate></item>
<item><title>Two</title><link>https://news.example/2</link><description>Only summary</description><media:description>Photo</media:description><pubDate>soon</pubDate></item>
</channel></rss>`)
	if err != nil {
		t.Fatal(err)
	}
	want := []Item{
		{Title: "Q&A", URL: "https://news.example/1", Text: "<p>Whole article</p>", PublishedAt: time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC)},
		{Title: "Two", URL: "https://news.example/2", Text: "Only summary"},
	}
	assertItems(t, items, want)
}

func assertItems(t *testing.T, items, want []Item) {
	t.Helper()
	if len(items) != len(want) {
		t.Fatalf("got %d items, want %d", len(items), len(want))
	}
	for i := range want {
		if items[i] != want[i] {
			t.Errorf("item %d: got %+v, want %+v", i, items[i], want[i])
		}
	}
}

func TestFetchReadsAtom(t *testing.T) {
	items, err := fetchBody(t, `<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:media="http://search.yahoo.com/mrss/" xml:base="https://news.example/blog/">
<title>Blog</title><link href="https://news.example"/>
<entry><title type="html">Q&amp;amp;A about &lt;em&gt;tags&lt;/em&gt;</title><media:title>Photo</media:title>
<link rel="self" href="https://news.example/1.atom"/><link rel="alternate" href="https://news.example/1"/>
<published>2026-12-21T14:00:00-03:00</published><updated>2026-12-22T00:00:00Z</updated>
<summary>Short</summary><content type="html">&lt;p&gt;Whole article&lt;/p&gt;</content></entry>
<entry><title>Is a &lt; b?</title><link href="2"/><updated>2026-12-22T10:00:00Z</updated>
<summary>Use a &lt; b</summary><content type="image/png" src="https://news.example/2.png"/></entry>
<entry><title>Three</title><link rel="enclosure" href="https://news.example/3.mp3"/>
<content type="xhtml"><div xmlns="http://www.w3.org/1999/xhtml"><p>Whole <b>text</b></p></div></content></entry>
</feed>`)
	if err != nil {
		t.Fatal(err)
	}
	assertItems(t, items, []Item{
		{Title: "Q&A about tags", URL: "https://news.example/1", Text: "<p>Whole article</p>", PublishedAt: time.Date(2026, 12, 21, 17, 0, 0, 0, time.UTC)},
		{Title: "Is a < b?", URL: "https://news.example/blog/2", Text: "Use a &lt; b", PublishedAt: time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)},
		{Title: "Three", Text: `<div xmlns="http://www.w3.org/1999/xhtml"><p>Whole <b>text</b></p></div>`},
	})
}

func TestFetchRejectsBadResponses(t *testing.T) {
	for name, body := range map[string]string{
		"HTML page":      `<html><body>Blocked</body></html>`,
		"truncated RSS":  `<rss><channel><item><title>Half`,
		"truncated Atom": `<feed xmlns="http://www.w3.org/2005/Atom"><entry><title>Half`,
		"over 10 MB":     `<rss><channel></channel></rss>` + strings.Repeat(" ", download.MaxBytes),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := fetchBody(t, body); err == nil {
				t.Error("got no error")
			}
		})
	}
}

func TestTextKind(t *testing.T) {
	for _, test := range []struct {
		name, text string
		want       TextKind
	}{
		{"no text", "", TextEmpty},
		{"only markup", `<p><img alt="a > b" src="x"></p>&nbsp;`, TextEmpty},
		{"99 words", "<p>" + strings.Repeat("word ", 99) + "</p>", TextHeadline},
		{"100 words", "<p>" + strings.Repeat("word ", 100) + "</p>", TextFull},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := (Item{Text: test.text}).TextKind(); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}
