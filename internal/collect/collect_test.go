package collect

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func TestSilentSourcesTimeOutWithAtMostThreeAtOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "news.db")
	// synctest uses a fake clock, so the 15-second deadlines pass instantly.
	synctest.Test(t, func(t *testing.T) {
		db, err := store.Open(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var sources []feed.Source
		for i := range 7 {
			sources = append(sources, feed.Source{Name: fmt.Sprint(i)})
		}
		var active, peak atomic.Int32
		silent := func(ctx context.Context, s feed.Source) ([]feed.Item, error) {
			if s.Name == "6" {
				return nil, nil
			}
			peak.Store(max(peak.Load(), active.Add(1)))
			defer active.Add(-1)
			<-ctx.Done()
			return nil, ctx.Err()
		}

		start := time.Now()
		if err := Run(t.Context(), db, sources, silent, time.Hour); err != nil {
			t.Fatal(err)
		}
		if peak.Load() != 3 {
			t.Errorf("peak was %d simultaneous fetches, want 3", peak.Load())
		}
		if took := time.Since(start); took != 30*time.Second {
			t.Errorf("six silent sources took %s, want two rounds of 15s", took)
		}
		_, fetches, err := db.LatestRun(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		timedOut := 0
		for _, f := range fetches {
			if strings.Contains(f.Error, "deadline exceeded") {
				timedOut++
			}
		}
		if len(fetches) != 7 || timedOut != 6 {
			t.Errorf("recorded %d fetches with %d timeouts, want 7 with 6", len(fetches), timedOut)
		}
	})
}

func TestNormalizeURL(t *testing.T) {
	const want = "https://news.example/Post?id=7"
	for _, raw := range []string{
		"https://news.example/Post?id=7",
		"https://NEWS.example/Post/?id=7",
		"https://news.example/Post?utm_source=x&id=7&UTM_Medium=y#comments",
	} {
		if got, err := normalizeURL(raw); err != nil || got != want {
			t.Errorf("normalizeURL(%q) = %q, %v; want %q", raw, got, err, want)
		}
	}
	if got, _ := normalizeURL("https://news.example/Post?id=8"); got == want {
		t.Error("different id parameters produced the same key")
	}
	for _, raw := range []string{"", "/relative", "javascript:alert(1)"} {
		if got, err := normalizeURL(raw); err == nil {
			t.Errorf("normalizeURL(%q) = %q, want an error", raw, got)
		}
	}
}
