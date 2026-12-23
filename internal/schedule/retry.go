package schedule

import (
	"context"
	"time"
)

type Retry struct {
	Attempts int
	Pause    time.Duration
}

func (r Retry) Do(ctx context.Context, failed func(err error), step func() error) error {
	for attempt := 1; ; attempt++ {
		err := step()
		if err == nil || attempt >= r.Attempts || ctx.Err() != nil {
			return err
		}
		failed(err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(r.Pause):
		}
	}
}
