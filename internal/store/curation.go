package store

import (
	"context"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
)

type Candidate struct {
	ItemID   int64
	Source   string
	Title    string
	URL      string
	HTML     string
	LatestAt time.Time
}

type Review struct {
	ItemID  int64
	Score   int
	Reason  string
	Section string
	Event   string
	Model   string
}

type Summary struct {
	ItemID   int64
	Headline string
	Deck     string
	Body     string
	Words    int
	Model    string
	Tokens   int
	Diagrams []Diagram
}

type Diagram struct {
	AfterParagraph int
	Description    string
	PNG            []byte
}

type EditionStory struct {
	Section  string
	Headline string
	Deck     string
	Body     string
	Source   string
	URL      string
	Diagrams []Diagram
}

func (s *Store) Candidates(ctx context.Context, cutoff time.Time, edition string, minScore int) ([]Candidate, error) {
	rows, err := s.db.QueryContext(ctx, `
		WITH recent AS (
			SELECT item_id, MAX(COALESCE(published_at, collected_at)) AS latest
			FROM occurrences GROUP BY item_id
		)
		SELECT o.item_id, o.source, o.title, o.url,
			CASE WHEN o.text_kind = ?1 THEN o.text ELSE COALESCE(a.html, '') END, r.latest
		FROM recent r JOIN occurrences o ON o.id = (
			SELECT id FROM occurrences WHERE item_id = r.item_id ORDER BY text_kind = ?1 DESC, id LIMIT 1
		) LEFT JOIN articles a ON a.item_id = o.item_id
		WHERE r.latest >= ?2
			AND NOT EXISTS (SELECT 1 FROM summaries s WHERE s.item_id = o.item_id AND s.edition <> ?3)
			AND NOT EXISTS (SELECT 1 FROM reviews v WHERE v.item_id = o.item_id AND v.edition <> ?3 AND v.score < ?4)
		ORDER BY r.latest DESC, o.item_id`, feed.TextFull, formatTime(cutoff), edition, minScore)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var candidates []Candidate
	for rows.Next() {
		var c Candidate
		var latest string
		if err := rows.Scan(&c.ItemID, &c.Source, &c.Title, &c.URL, &c.HTML, &latest); err != nil {
			return nil, err
		}
		if c.LatestAt, err = time.Parse(timeFormat, latest); err != nil {
			return nil, err
		}
		candidates = append(candidates, c)
	}
	return candidates, rows.Err()
}

func (s *Store) PublishedEvents(ctx context.Context, from, to string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT event FROM reviews JOIN summaries USING (edition, item_id)
		WHERE edition BETWEEN ? AND ? ORDER BY event`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	events := []string{}
	for rows.Next() {
		var event string
		if err := rows.Scan(&event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, rows.Err()
}

func (s *Store) Reviews(ctx context.Context, edition string) (map[int64]Review, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT item_id, score, reason, section, event, model FROM reviews WHERE edition = ?`, edition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reviews := map[int64]Review{}
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ItemID, &r.Score, &r.Reason, &r.Section, &r.Event, &r.Model); err != nil {
			return nil, err
		}
		reviews[r.ItemID] = r
	}
	return reviews, rows.Err()
}

func (s *Store) SaveReviews(ctx context.Context, edition string, reviews []Review) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range reviews {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO reviews (edition, item_id, score, reason, section, event, model)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			edition, r.ItemID, r.Score, r.Reason, r.Section, r.Event, r.Model); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Summaries(ctx context.Context, edition string) (map[int64]Summary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT item_id, headline, deck, body, words, model, tokens FROM summaries WHERE edition = ?`, edition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	summaries := map[int64]Summary{}
	for rows.Next() {
		var m Summary
		if err := rows.Scan(&m.ItemID, &m.Headline, &m.Deck, &m.Body, &m.Words, &m.Model, &m.Tokens); err != nil {
			return nil, err
		}
		summaries[m.ItemID] = m
	}
	return summaries, rows.Err()
}

func (s *Store) SaveSummary(ctx context.Context, edition string, m Summary) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO summaries (item_id, edition, headline, deck, body, words, model, tokens)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ItemID, edition, m.Headline, m.Deck, m.Body, m.Words, m.Model, m.Tokens); err != nil {
		return err
	}
	for i, d := range m.Diagrams {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO diagrams (item_id, position, after_paragraph, description, png)
			VALUES (?, ?, ?, ?, ?)`,
			m.ItemID, i+1, d.AfterParagraph, d.Description, d.PNG); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) EditionStories(ctx context.Context, edition string) ([]EditionStory, error) {
	diagrams, err := s.diagrams(ctx, edition)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT m.item_id, r.section, m.headline, m.deck, m.body, o.source, o.url
		FROM summaries m JOIN reviews r USING (edition, item_id) JOIN occurrences o ON o.id = (
			SELECT id FROM occurrences WHERE item_id = m.item_id ORDER BY text_kind = ? DESC, id LIMIT 1
		)
		WHERE edition = ?
		ORDER BY r.score DESC, (
			SELECT MAX(COALESCE(published_at, collected_at)) FROM occurrences WHERE item_id = m.item_id
		) DESC, m.item_id`, feed.TextFull, edition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var stories []EditionStory
	for rows.Next() {
		var id int64
		var story EditionStory
		if err := rows.Scan(&id, &story.Section, &story.Headline, &story.Deck, &story.Body, &story.Source, &story.URL); err != nil {
			return nil, err
		}
		story.Diagrams = diagrams[id]
		stories = append(stories, story)
	}
	return stories, rows.Err()
}

func (s *Store) diagrams(ctx context.Context, edition string) (map[int64][]Diagram, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT item_id, after_paragraph, description, png
		FROM diagrams JOIN summaries USING (item_id)
		WHERE edition = ? ORDER BY item_id, position`, edition)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	diagrams := map[int64][]Diagram{}
	for rows.Next() {
		var id int64
		var d Diagram
		if err := rows.Scan(&id, &d.AfterParagraph, &d.Description, &d.PNG); err != nil {
			return nil, err
		}
		diagrams[id] = append(diagrams[id], d)
	}
	return diagrams, rows.Err()
}
