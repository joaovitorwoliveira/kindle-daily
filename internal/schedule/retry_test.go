package schedule

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetryStopsAtTheFirstSuccessOrTheLastAttempt(t *testing.T) {
	failure := errors.New("offline")
	for _, test := range []struct {
		name                string
		failures, wantCalls int
		wantErr             error
	}{
		{"first try", 0, 1, nil},
		{"recovers", 2, 3, nil},
		{"gives up", 5, 3, failure},
	} {
		t.Run(test.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start, calls := time.Now(), 0
				err := Retry{Attempts: 3, Pause: time.Minute}.Do(t.Context(), func(error) {}, func() error {
					calls++
					if calls <= test.failures {
						return failure
					}
					return nil
				})
				if calls != test.wantCalls || !errors.Is(err, test.wantErr) {
					t.Errorf("got %d calls and %v, want %d and %v", calls, err, test.wantCalls, test.wantErr)
				}
				if waited := time.Since(start); waited != time.Duration(test.wantCalls-1)*time.Minute {
					t.Errorf("waited %v", waited)
				}
			})
		})
	}
}

func TestRetryStopsWaitingWhenCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		defer cancel()
		start := time.Now()
		err := Retry{Attempts: 3, Pause: time.Hour}.Do(ctx, func(error) {}, func() error { return errors.New("offline") })
		if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != time.Second {
			t.Errorf("got %v after %v", err, time.Since(start))
		}
	})
}
