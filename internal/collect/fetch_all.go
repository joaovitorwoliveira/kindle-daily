package collect

import (
	"context"
	"sync"
	"time"
)

const (
	maxConcurrent = 3
	fetchTimeout  = 15 * time.Second
)

type result[In, Out any] struct {
	input  In
	output Out
	err    error
}

func fetchAll[In, Out any](ctx context.Context, inputs []In, fetch func(context.Context, In) (Out, error)) <-chan result[In, Out] {
	results := make(chan result[In, Out], len(inputs))
	slots := make(chan struct{}, maxConcurrent)
	var wg sync.WaitGroup
	for _, input := range inputs {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			fetchCtx, cancel := context.WithTimeout(ctx, fetchTimeout)
			defer cancel()
			output, err := fetch(fetchCtx, input)
			results <- result[In, Out]{input: input, output: output, err: err}
		})
	}
	go func() {
		wg.Wait()
		close(results)
	}()
	return results
}
