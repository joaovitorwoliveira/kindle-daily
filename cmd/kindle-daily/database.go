package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func openCollected(ctx context.Context, path string) (*store.Store, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: run \"kindle-daily collect\" first", store.ErrNoRuns)
	}
	db, err := store.OpenReadOnly(ctx, path)
	if errors.Is(err, store.ErrOldDatabase) {
		return nil, fmt.Errorf("%w: run \"kindle-daily collect\" to update it", err)
	}
	return db, err
}
