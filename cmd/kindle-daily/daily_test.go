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
		answer = map[string]any{"headline": "Headline " + input.Title, "deck": "Deck.", "paragraphs": []string{strings.Repeat("word ", 90)}}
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
