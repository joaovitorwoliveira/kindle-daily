package mail

import (
	"strings"
	"testing"
	"time"
)

func TestNoticeExplainsTheProblem(t *testing.T) {
	const retry = "docker compose run --rm kindle-daily daily"
	for _, test := range []struct {
		name            string
		language, date  string
		onKindle        bool
		subject, status string
		offersRetry     bool
	}{
		{"nothing sent", "en", "Thursday, December 24, 2026", false, "My News: no edition today", "was not sent to your Kindle", true},
		{"incomplete", "en", "Thursday, December 24, 2026", true, "My News: a problem with today's edition", "was sent to your Kindle, but", false},
		{"nothing sent in Portuguese", "pt-BR", "Quinta-feira, 24 de dezembro de 2026", false, "My News: sem edição hoje", "não foi enviada para o seu Kindle", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			notice := Notice{
				Name:     "My News",
				Language: inLanguage(t, test.language),
				Date:     time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
				OnKindle: test.onKindle,
				Problem:  "curate: <b>login</b> expired",
			}
			page, err := notice.HTML()
			if err != nil {
				t.Fatal(err)
			}
			if notice.Subject() != test.subject {
				t.Errorf("got subject %q, want %q", notice.Subject(), test.subject)
			}
			for _, want := range []string{test.date, test.status, "curate: &lt;b&gt;login&lt;/b&gt; expired"} {
				if !strings.Contains(page, want) {
					t.Errorf("missing %q in:\n%s", want, page)
				}
			}
			if strings.Contains(page, retry) != test.offersRetry {
				t.Errorf("offers to retry: got %v, want %v", !test.offersRetry, test.offersRetry)
			}
		})
	}
}
