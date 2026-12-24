package mail

import (
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
)

func inLanguage(t *testing.T, code string) language.Language {
	t.Helper()
	found, err := language.Find(code)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestDigestLinksEachHeadlineToTheOriginal(t *testing.T) {
	page, err := Digest{
		Name:     "Fast & Curious",
		Language: inLanguage(t, "en"),
		Date:     time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC),
		Links: []Link{
			{Headline: "Fast & <b>safe</b>", Source: "Blog", URL: "https://news.example/a?x=1&y=2"},
			{Headline: "Trap", Source: "Blog", URL: "javascript:alert(1)"},
		},
	}.HTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Fast &amp; Curious</h1>", "Wednesday, December 23, 2026", `href="https://news.example/a?x=1&amp;y=2"`, "Fast &amp; &lt;b&gt;safe&lt;/b&gt;</a>"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q in:\n%s", want, page)
		}
	}
	if strings.Contains(page, "javascript:") {
		t.Error("unsafe link in the email")
	}
}

func TestDigestFollowsTheLanguage(t *testing.T) {
	page, err := Digest{Name: "News", Language: inLanguage(t, "es"), Date: time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)}.HTML()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`<html lang="es">`, "Miércoles, 23 de diciembre de 2026"} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q in:\n%s", want, page)
		}
	}
}
