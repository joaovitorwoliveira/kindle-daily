package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/joaovitorwoliveira/kindle-daily/internal/mailtest"
)

func sendSettings(db, server string) settings {
	settings := testSettings(db)
	settings.mail = mailSettings{
		server:   server,
		address:  mailtest.Address,
		password: mailtest.Password,
		kindle:   "reader@kindle.example",
		reader:   "reader@example.com",
	}
	return settings
}

func runSend(t *testing.T, settings settings, args ...string) (string, error) {
	t.Helper()
	var out strings.Builder
	err := run(t.Context(), append([]string{"send"}, args...), settings, nil, &out)
	return out.String(), err
}

func TestSendDeliversTheEditionOnce(t *testing.T) {
	db := collectForEdition(t, "Best", "Rejected")
	saveCuration(t, db, map[string]int{"Best": 9, "Rejected": 2})
	server := mailtest.NewServer(t, nil)
	settings := sendSettings(db, server.Address)

	output, err := runSend(t, settings)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "sent to kindle", "sent to email")
	messages := server.Messages()
	if len(messages) != 2 {
		t.Fatalf("got %d messages, want 2", len(messages))
	}

	mustRun(t, "epub", db, nil)
	file, err := os.ReadFile(onlyEdition(t, db))
	if err != nil {
		t.Fatal(err)
	}
	kindle, email := mailtest.Read(t, messages[0]), mailtest.Read(t, messages[1])
	if kindle.Header.Get("To") != "reader@kindle.example" || !bytes.Equal(kindle.Attachment, file) {
		t.Errorf("the Kindle got %d bytes at %q, want the edition", len(kindle.Attachment), kindle.Header.Get("To"))
	}
	if email.Header.Get("To") != "reader@example.com" || email.FileName != "" {
		t.Errorf("the email went to %q with file %q", email.Header.Get("To"), email.FileName)
	}
	assertContains(t, email.Subject, "Test News, ")
	assertContains(t, email.HTML, "Test News</h1>", "/Best\"", "Headline Best</a>", "Blog")
	if strings.Contains(email.HTML, "Rejected") || strings.Contains(email.HTML, "First of Best") {
		t.Errorf("the email has more than the chosen links:\n%s", email.HTML)
	}

	output, err = runSend(t, settings)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "already sent to kindle", "already sent to email")
	if count := len(server.Messages()); count != 2 {
		t.Errorf("got %d messages after a repeated run, want 2", count)
	}
	if _, err := runSend(t, settings, "-again"); err != nil {
		t.Fatal(err)
	}
	if count := len(server.Messages()); count != 4 {
		t.Errorf("got %d messages after -again, want 4", count)
	}
}

func TestFailedDeliveryIsTheOnlyOneRetried(t *testing.T) {
	db := collectForEdition(t, "Best")
	saveCuration(t, db, map[string]int{"Best": 9})
	server := mailtest.NewServer(t, nil)
	server.Refuse("reader@kindle.example")
	settings := sendSettings(db, server.Address)

	output, err := runSend(t, settings)
	if err == nil || !strings.Contains(err.Error(), "send to kindle: 550") {
		t.Errorf("got %v", err)
	}
	assertContains(t, output, "sent to email")

	server.Refuse("")
	output, err = runSend(t, settings)
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "sent to kindle", "already sent to email")
	if count := len(server.Messages()); count != 2 {
		t.Errorf("got %d messages, want 2", count)
	}
}

func TestNothingIsSentWithoutChosenStories(t *testing.T) {
	db := collectForEdition(t, "Weak")
	server := mailtest.NewServer(t, nil)
	output, err := runSend(t, sendSettings(db, server.Address))
	if err != nil {
		t.Fatal(err)
	}
	assertContains(t, output, "No stories were chosen")
	if server.SignIns() != 0 {
		t.Error("send signed in without an edition")
	}
}

func TestSendNamesMissingSettingsWithoutTheirValues(t *testing.T) {
	settings := sendSettings("unused.db", "")
	settings.mail.password = ""
	settings.mail.kindle = "private-typo"
	_, err := runSend(t, settings)
	if err == nil {
		t.Fatal("send accepted invalid settings")
	}
	assertContains(t, err.Error(), "KINDLE_DAILY_SMTP_PASSWORD", "KINDLE_DAILY_KINDLE_ADDRESS")
	if strings.Contains(err.Error(), "private-typo") || strings.Contains(err.Error(), "KINDLE_DAILY_READER_ADDRESS") {
		t.Errorf("got %v", err)
	}
}
