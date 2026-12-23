package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDeliveriesAreSeparateForEachEditionAndTarget(t *testing.T) {
	db, err := Open(t.Context(), filepath.Join(t.TempDir(), "news.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for range 2 {
		if err := db.SaveDelivery(t.Context(), "2026-12-23", TargetKindle, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	for _, test := range []struct {
		edition string
		target  Target
		want    bool
	}{
		{"2026-12-23", TargetKindle, true},
		{"2026-12-23", TargetEmail, false},
		{"2026-12-24", TargetKindle, false},
	} {
		if got, err := db.Delivered(t.Context(), test.edition, test.target); err != nil || got != test.want {
			t.Errorf("%s to %s: got %v, %v; want %v", test.edition, test.target, got, err, test.want)
		}
	}
}
