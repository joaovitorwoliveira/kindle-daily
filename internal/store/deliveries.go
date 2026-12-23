package store

import (
	"context"
	"time"
)

type Target string

const (
	TargetKindle Target = "kindle"
	TargetEmail  Target = "email"
)

func (s *Store) Delivered(ctx context.Context, edition string, target Target) (bool, error) {
	var delivered bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM deliveries WHERE edition = ? AND target = ?)`, edition, target).Scan(&delivered)
	return delivered, err
}

func (s *Store) SaveDelivery(ctx context.Context, edition string, target Target, sentAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO deliveries (edition, target, sent_at) VALUES (?, ?, ?)
		ON CONFLICT (edition, target) DO UPDATE SET sent_at = excluded.sent_at`,
		edition, target, formatTime(sentAt))
	return err
}
