package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	netmail "net/mail"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/epub"
	"github.com/joaovitorwoliveira/kindle-daily/internal/mail"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

type mailSettings struct {
	server   string
	address  string
	password string
	kindle   string
	reader   string
}

type delivery struct {
	target  store.Target
	message mail.Message
}

func sendEdition(ctx context.Context, settings settings, again bool, out io.Writer) error {
	if err := settings.mail.check(); err != nil {
		return err
	}
	db, err := openForWriting(ctx, settings.db)
	if err != nil {
		return err
	}
	defer db.Close()
	runAt, stories, err := latestEdition(ctx, db)
	if err != nil {
		return err
	}
	edition := runAt.Format(time.DateOnly)
	if len(stories) == 0 {
		fmt.Fprintf(out, noStories, edition)
		return nil
	}
	deliveries, err := newDeliveries(settings, runAt, stories)
	if err != nil {
		return err
	}
	var failures []error
	for _, delivery := range deliveries {
		if err := deliver(ctx, db, settings.mail.account(), edition, delivery, again, out); err != nil {
			failures = append(failures, fmt.Errorf("send to %s: %w", delivery.target, err))
		}
	}
	return errors.Join(failures...)
}

func deliver(ctx context.Context, db *store.Store, account mail.Account, edition string, delivery delivery, again bool, out io.Writer) error {
	delivered, err := db.Delivered(ctx, edition, delivery.target)
	if err != nil {
		return err
	}
	if delivered && !again {
		fmt.Fprintf(out, "Edition %s was already sent to %s. To repeat it, run \"kindle-daily send -again\".\n", edition, delivery.target)
		return nil
	}
	if err := account.Send(ctx, delivery.message); err != nil {
		return err
	}
	if err := db.SaveDelivery(ctx, edition, delivery.target, time.Now()); err != nil {
		return fmt.Errorf("the message was sent, but not recorded: %w", err)
	}
	fmt.Fprintf(out, "Edition %s sent to %s\n", edition, delivery.target)
	return nil
}

func newDeliveries(settings settings, runAt time.Time, stories []store.EditionStory) ([]delivery, error) {
	var file bytes.Buffer
	book := newBook(settings.newspaper, runAt, stories)
	if err := epub.Write(&file, book); err != nil {
		return nil, err
	}
	digest := mail.Digest{Name: book.Name, Language: book.Language, Date: runAt}
	for _, story := range stories {
		digest.Links = append(digest.Links, mail.Link{Headline: story.Headline, Source: story.Source, URL: story.URL})
	}
	page, err := digest.HTML()
	if err != nil {
		return nil, err
	}
	return []delivery{
		{store.TargetKindle, mail.Message{
			To:         settings.mail.kindle,
			Subject:    book.Title(),
			HTML:       book.Title(),
			Attachment: &mail.Attachment{Name: book.FileName(), Type: "application/epub+zip", Content: file.Bytes()},
		}},
		{store.TargetEmail, mail.Message{To: settings.mail.reader, Subject: book.Title(), HTML: page}},
	}, nil
}

func (s mailSettings) account() mail.Account {
	return mail.Account{Server: s.server, Address: s.address, Password: s.password}
}

func (s mailSettings) check() error {
	var missing []string
	if s.password == "" {
		missing = append(missing, "KINDLE_DAILY_SMTP_PASSWORD")
	}
	for _, setting := range []struct{ name, value string }{
		{"KINDLE_DAILY_SMTP_ADDRESS", s.address},
		{"KINDLE_DAILY_KINDLE_ADDRESS", s.kindle},
		{"KINDLE_DAILY_READER_ADDRESS", s.reader},
	} {
		if address, err := netmail.ParseAddress(setting.value); err != nil || address.Address != setting.value {
			missing = append(missing, setting.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing or invalid settings: %s. See \"Set up the email\" in the README", strings.Join(missing, ", "))
	}
	return nil
}
