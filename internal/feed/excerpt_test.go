package feed

import (
	"slices"
	"strings"
	"testing"
)

func TestExcerpt(t *testing.T) {
	words := func(n int) string { return strings.TrimSpace(strings.Repeat("word ", n)) }
	tests := map[string]struct {
		text string
		kind TextKind
		want []string
	}{
		"empty":                    {"", TextEmpty, nil},
		"whole headline":           {"Fast &amp; <b>safe</b>\n news", TextHeadline, []string{"Fast & safe news"}},
		"paragraphs without code":  {"<h2>Title</h2><p>First<br>line.</p><pre>code</pre><p> </p><p>It&#39;s <a href='/x'>second</a>.</p>", TextFull, []string{"First line.", "It's second."}},
		"cuts in second paragraph": {"<p>" + words(50) + "</p><p>" + words(50) + "</p>", TextFull, []string{words(50), words(10) + "…"}},
		"stops at exact limit":     {"<p>" + words(60) + "</p><p>more</p>", TextFull, []string{words(60)}},
		"no paragraphs":            {words(120), TextFull, []string{words(60) + "…"}},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			if got := Excerpt(test.text, test.kind); !slices.Equal(got, test.want) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
