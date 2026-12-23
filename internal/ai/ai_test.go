package ai

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeModel struct {
	reply Reply
	err   error
	calls int
}

func (f *fakeModel) Ask(context.Context, Request) (Reply, error) {
	f.calls++
	return f.reply, f.err
}

func TestFallbackAnswersWhenTheFirstModelFails(t *testing.T) {
	first := &fakeModel{err: errors.New("broken")}
	second := &fakeModel{reply: Reply{Model: "second"}}
	models := NewFallback(first, second)
	for range 2 {
		reply, err := models.Ask(t.Context(), Request{})
		if err != nil || reply.Model != "second" || reply.Skipped == nil {
			t.Fatalf("got %+v, %v", reply, err)
		}
	}
	if first.calls != 2 {
		t.Errorf("a passing failure disabled the first model: %d calls", first.calls)
	}
}

func TestFallbackStopsAskingAnUnavailableModel(t *testing.T) {
	first := &fakeModel{err: describeFailure("weekly quota exhausted")}
	models := NewFallback(first, &fakeModel{reply: Reply{Model: "second"}})
	for range 2 {
		if _, err := models.Ask(t.Context(), Request{}); err != nil {
			t.Fatal(err)
		}
	}
	if first.calls != 1 {
		t.Errorf("got %d calls, want 1", first.calls)
	}
}

func TestFallbackRefusesAnInvalidAnswer(t *testing.T) {
	first := &fakeModel{reply: Reply{Model: "first", Answer: []byte("bad")}}
	second := &fakeModel{reply: Reply{Model: "second", Answer: []byte("good")}}
	reply, err := NewFallback(first, second).Ask(t.Context(), Request{Check: func(answer []byte) error {
		if string(answer) == "bad" {
			return errors.New("not good")
		}
		return nil
	}})
	if err != nil || reply.Model != "second" || !strings.Contains(reply.Skipped.Error(), "not good") {
		t.Errorf("got %+v, %v", reply, err)
	}
}

func TestFallbackReportsEveryFailure(t *testing.T) {
	models := NewFallback(&fakeModel{err: describeFailure("not logged in")}, &fakeModel{err: describeFailure("usage limit reached")})
	_, err := models.Ask(t.Context(), Request{})
	if !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "not logged in") || !strings.Contains(err.Error(), "usage limit") {
		t.Errorf("got %v", err)
	}
	if _, err := models.Ask(t.Context(), Request{}); !errors.Is(err, ErrUnavailable) {
		t.Errorf("got %v, want ErrUnavailable", err)
	}
}

func TestCancellationDoesNotSpendTheSecondModel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	second := &fakeModel{}
	if _, err := NewFallback(&fakeModel{err: errors.New("stopped")}, second).Ask(ctx, Request{}); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	if second.calls != 0 {
		t.Error("the second model was called after cancellation")
	}
}
