package schedule

import (
	"context"
	"fmt"
	"time"
)

const checkInterval = 30 * time.Second

type Clock struct{ hour, minute int }

func ParseClock(text string) (Clock, error) {
	at, err := time.Parse("15:04", text)
	if err != nil {
		return Clock{}, fmt.Errorf("invalid time %q: use 24-hour HH:MM, such as 06:45", text)
	}
	return Clock{at.Hour(), at.Minute()}, nil
}

func (c Clock) Next(now time.Time) time.Time {
	next := c.on(now, 0)
	if !next.After(now) {
		next = c.on(now, 1)
	}
	return next
}

func (c Clock) on(now time.Time, daysAhead int) time.Time {
	return time.Date(now.Year(), now.Month(), now.Day()+daysAhead, c.hour, c.minute, 0, 0, now.Location())
}

func Daily(ctx context.Context, at Clock, waiting func(next time.Time), job func(context.Context)) {
	for ctx.Err() == nil {
		next := at.Next(time.Now())
		waiting(next)
		if waitUntil(ctx, next) {
			job(ctx)
		}
	}
}

func waitUntil(ctx context.Context, moment time.Time) bool {
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for time.Now().Before(moment) {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
		}
	}
	return true
}
