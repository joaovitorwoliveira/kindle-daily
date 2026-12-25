package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/ai"
	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/mailtest"
	"github.com/joaovitorwoliveira/kindle-daily/internal/schedule"
)

type scriptedEditor struct{ failing string }

func (e scriptedEditor) Ask(_ context.Context, request ai.Request) (ai.Reply, error) {
	var input struct {
		Title   string
		Stories []struct{ ID int64 }
	}
	if err := json.Unmarshal([]byte(request.Input), &input); err != nil {
		return ai.Reply{}, err
	}
	var answer any
	if input.Stories != nil {
		var reviews []map[string]any
		for _, story := range input.Stories {
			reviews = append(reviews, map[string]any{"id": story.ID, "score": 9, "reason": "Because.", "section": "AI", "event": string(rune('a' + story.ID))})
		}
		answer = map[string]any{"reviews": reviews}
	} else {
		if input.Title == e.failing {
			return ai.Reply{}, errors.New("no answer")
		}
		answer = map[string]any{"headline": "Headline " + input.Title, "deck": "Deck.", "paragraphs": []string{strings.Repeat("word ", 90)}, "diagrams": []map[string]int{{"image": 1, "after_paragraph": 1}}}
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		return ai.Reply{}, err
	}
	return ai.Reply{Answer: encoded, Model: "scripted"}, request.Check(encoded)
}

func dailySettings(t *testing.T, server string) settings {
	t.Helper()
	settings := curateSettings(t)
	settings.mail = sendSettings(settings.db, server).mail
	settings.retry = schedule.Retry{Attempts: 2, Pause: time.Millisecond}
	return settings
}

func TestDailyCollectsChoosesAndSendsOnce(t *testing.T) {
	pages := serveArticles(t)
	source := serveFeed(t, rssItem("First", pages.URL+"/first", time.Hour), rssItem("Second", pages.URL+"/second", 2*time.Hour))
	sources := []feed.Source{{Name: "Blog", URL: source.URL}}
	server := mailtest.NewServer(t, nil)
	settings := dailySettings(t, server.Address)
	newModel := func() ai.Model { return scriptedEditor{} }

	for range 2 {
		if err := run(t.Context(), []string{"daily"}, withSources(settings, sources...), newModel, &strings.Builder{}); err != nil {
			t.Fatal(err)
		}
	}
	messages := server.Messages()
	if len(messages) != 2 {
		t.Fatalf("got %d messages after two runs, want 2", len(messages))
	}
	assertContains(t, mailtest.Read(t, messages[1]).HTML, "Headline First", "Headline Second")
}

func TestDailyRetriesTheCollectionAndTheModel(t *testing.T) {
	pages := serveArticles(t)
	good := serveFeed(t, rssItem("Story", pages.URL+"/story", time.Hour))
	var requests atomic.Int32
	flaky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requests.Add(1) == 1 {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, good.URL, http.StatusFound)
	}))
	t.Cleanup(flaky.Close)
	server := mailtest.NewServer(t, nil)
	models := 0
	newModel := func() ai.Model {
		models++
		if models == 1 {
			return scriptedEditor{failing: "Story"}
		}
		return scriptedEditor{}
	}

	var out strings.Builder
	err := run(t.Context(), []string{"daily"}, withSources(dailySettings(t, server.Address), feed.Source{Name: "Blog", URL: flaky.URL}), newModel, &out)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, out.String(), "collect failed, next try in", "curate failed, next try in", "sent to kindle")
}

func TestDailySendsTheReadyStoriesWhenOneSummaryFails(t *testing.T) {
	pages := serveArticles(t)
	source := serveFeed(t, rssItem("Ready", pages.URL+"/ready", time.Hour), rssItem("Broken", pages.URL+"/broken-summary", 2*time.Hour))
	server := mailtest.NewServer(t, nil)
	newModel := func() ai.Model { return scriptedEditor{failing: "Broken"} }

	err := run(t.Context(), []string{"daily"}, withSources(dailySettings(t, server.Address), feed.Source{Name: "Blog", URL: source.URL}), newModel, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "curate: 1 of 1 summaries failed") {
		t.Errorf("got %v", err)
	}
	messages := server.Messages()
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}
	if links := mailtest.Read(t, messages[1]).HTML; !strings.Contains(links, "Headline Ready") || strings.Contains(links, "Broken") {
		t.Errorf("got %s", links)
	}
}

func TestDailyChecksTheSettingsBeforeCollecting(t *testing.T) {
	settings := dailySettings(t, "")
	settings.mail.password = ""
	var out strings.Builder
	err := run(t.Context(), []string{"daily"}, settings, noModel, &out)
	if err == nil || !strings.Contains(err.Error(), "KINDLE_DAILY_SMTP_PASSWORD") || out.Len() > 0 {
		t.Errorf("got %v and output %q", err, out.String())
	}
}

func TestScheduledDailyChecksTheTimeAndStopsCleanly(t *testing.T) {
	settings := dailySettings(t, "")
	err := run(t.Context(), []string{"daily", "-at", "7am"}, settings, noModel, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "HH:MM") {
		t.Errorf("got %v", err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	inTwoHours := time.Now().Add(2 * time.Hour).Format("15:04")
	var out strings.Builder
	if err := run(ctx, []string{"daily", "-at", inTwoHours}, settings, noModel, &out); err != nil {
		t.Errorf("got %v when stopped", err)
	}
	assertContains(t, out.String(), "Next edition: ", " at "+inTwoHours)
	if strings.Contains(out.String(), "collect") {
		t.Errorf("published before the time:\n%s", out.String())
	}
}

func TestScheduledDailyWarnsTheReaderAboutAFailure(t *testing.T) {
	pages := serveArticles(t)
	good := serveFeed(t, rssItem("Ready", pages.URL+"/ready", time.Hour), rssItem("Broken", pages.URL+"/broken-summary", 2*time.Hour))
	bad := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(bad.Close)
	for _, test := range []struct {
		name, feed, failing string
		wantMessages        int
		wantSubject         string
		wantProblem         string
	}{
		{"no problem", good.URL, "", 2, "", ""},
		{"nothing collected", bad.URL, "", 1, "Test News: no edition today", "collect: every source failed"},
		{"one summary missing", good.URL, "Broken", 3, "Test News: a problem with today's edition", "curate: 1 of 1 summaries failed"},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := mailtest.NewServer(t, nil)
			settings := withSources(dailySettings(t, server.Address), feed.Source{Name: "Blog", URL: test.feed})
			newModel := func() ai.Model { return scriptedEditor{failing: test.failing} }
			publishOrWarn(t.Context(), settings, newModel, &strings.Builder{})
			messages := server.Messages()
			if len(messages) != test.wantMessages {
				t.Fatalf("got %d messages, want %d", len(messages), test.wantMessages)
			}
			if test.wantSubject == "" {
				return
			}
			notice := mailtest.Read(t, messages[len(messages)-1])
			if notice.Header.Get("To") != "reader@example.com" || notice.Subject != test.wantSubject {
				t.Errorf("got %q to %q", notice.Subject, notice.Header.Get("To"))
			}
			assertContains(t, notice.HTML, test.wantProblem)
		})
	}
}

func TestScheduledDailyReportsAWarningThatWasNotSent(t *testing.T) {
	bad := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(bad.Close)
	server := mailtest.NewServer(t, nil)
	server.Refuse("reader@example.com")
	settings := withSources(dailySettings(t, server.Address), feed.Source{Name: "Blog", URL: bad.URL})
	var out strings.Builder
	publishOrWarn(t.Context(), settings, noModel, &out)
	assertContains(t, out.String(), "warning failed, next try in", "error: warn the reader: 550")
}

func TestScheduledDailyDoesNotWarnWhenStopped(t *testing.T) {
	server := mailtest.NewServer(t, nil)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	publishOrWarn(ctx, withSources(dailySettings(t, server.Address), feed.Source{Name: "Blog", URL: "http://127.0.0.1:1"}), noModel, &strings.Builder{})
	if server.SignIns() != 0 {
		t.Error("sent a warning after the program was stopped")
	}
}
