package schedule

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestNextKeepsTheClockTimeWhenDaylightSavingStarts(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	at := Clock{6, 45}
	for _, test := range []struct{ now, want time.Time }{
		{time.Date(2026, 3, 7, 6, 44, 59, 0, newYork), time.Date(2026, 3, 7, 6, 45, 0, 0, newYork)},
		{time.Date(2026, 3, 7, 6, 45, 0, 0, newYork), time.Date(2026, 3, 8, 6, 45, 0, 0, newYork)},
		{time.Date(2026, 12, 31, 12, 0, 0, 0, newYork), time.Date(2027, 1, 1, 6, 45, 0, 0, newYork)},
	} {
		if got := at.Next(test.now); !got.Equal(test.want) {
			t.Errorf("after %v got %v, want %v", test.now, got, test.want)
		}
	}
}

func TestDailyRunsOncePerDayUntilStopped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var runs []time.Time
		go Daily(ctx, Clock{6, 45}, func(time.Time) {}, func(context.Context) {
			runs = append(runs, time.Now())
			time.Sleep(10 * time.Minute)
		})
		time.Sleep(72 * time.Hour)
		cancel()
		synctest.Wait()
		if len(runs) != 3 {
			t.Fatalf("got %d runs in 3 days, want 3", len(runs))
		}
		for _, at := range runs {
			if late := at.Sub(time.Date(at.Year(), at.Month(), at.Day(), 6, 45, 0, 0, at.Location())); late < 0 || late > checkInterval {
				t.Errorf("ran at %v, want 06:45", at)
			}
		}
	})
}

func TestParseClockRefusesOtherFormats(t *testing.T) {
	for _, text := range []string{"", "7am", "24:00", "06:60"} {
		if _, err := ParseClock(text); err == nil {
			t.Errorf("accepted %q", text)
		}
	}
}
