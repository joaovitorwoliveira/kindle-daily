package ai

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
)

const callTimeout = 4 * time.Minute

var ErrUnavailable = errors.New("not available")

type Request struct {
	Instructions string
	Input        string
	Schema       string
	Check        func(answer []byte) error
}

type Reply struct {
	Answer  []byte
	Model   string
	Tokens  int
	Skipped error
}

type Model interface {
	Ask(context.Context, Request) (Reply, error)
}

type option struct {
	model       Model
	unavailable atomic.Bool
}

type Fallback struct{ options []*option }

func NewFallback(models ...Model) *Fallback {
	f := &Fallback{}
	for _, model := range models {
		f.options = append(f.options, &option{model: model})
	}
	return f
}

func (f *Fallback) Ask(ctx context.Context, request Request) (Reply, error) {
	var failures []error
	for _, option := range f.options {
		if option.unavailable.Load() {
			continue
		}
		reply, err := askOnce(ctx, option.model, request)
		if ctx.Err() != nil {
			return Reply{}, ctx.Err()
		}
		if err == nil {
			reply.Skipped = errors.Join(failures...)
			return reply, nil
		}
		if errors.Is(err, ErrUnavailable) {
			option.unavailable.Store(true)
		}
		failures = append(failures, err)
	}
	if len(failures) == 0 {
		return Reply{}, fmt.Errorf("every AI model failed earlier in this run: %w", ErrUnavailable)
	}
	return Reply{}, errors.Join(failures...)
}

func askOnce(ctx context.Context, model Model, request Request) (Reply, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	reply, err := model.Ask(ctx, request)
	if err != nil {
		return Reply{}, err
	}
	if request.Check != nil {
		if err := request.Check(reply.Answer); err != nil {
			return Reply{}, fmt.Errorf("%s: invalid answer: %w", reply.Model, err)
		}
	}
	return reply, nil
}
