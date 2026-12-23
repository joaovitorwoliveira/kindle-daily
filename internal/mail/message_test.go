package mail

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/mailtest"
)

func TestMessageKeepsTextAndAttachment(t *testing.T) {
	file := bytes.Repeat([]byte{0, 1, 2, 250, 251, '\r', '\n', '.'}, 1000)
	message := Message{
		To:         "reader@example.com",
		Subject:    "Café news\r\nBcc: other@example.com",
		HTML:       "<p>" + strings.Repeat("“Quotes” = fine. ", 100) + "</p>",
		Attachment: &Attachment{Name: "news.epub", Type: "application/epub+zip", Content: file},
	}
	date := time.Date(2026, 12, 23, 8, 0, 0, 0, time.UTC)
	raw, err := message.encode("sender@example.com", date)
	if err != nil {
		t.Fatal(err)
	}

	received := mailtest.Read(t, raw)
	if received.Header.Get("From") != "sender@example.com" || received.Header.Get("To") != message.To || received.Header.Get("Bcc") != "" {
		t.Errorf("got headers %v", received.Header)
	}
	if received.Subject != message.Subject || received.HTML != message.HTML {
		t.Errorf("got subject %q and body %q", received.Subject, received.HTML)
	}
	if received.FileName != "news.epub" || !bytes.Equal(received.Attachment, file) {
		t.Errorf("got file %q with %d bytes, want the original", received.FileName, len(received.Attachment))
	}
	if sent, err := received.Header.Date(); err != nil || !sent.Equal(date) {
		t.Errorf("got date %v, %v", sent, err)
	}
	for _, line := range bytes.Split(raw, []byte("\r\n")) {
		if len(line) > 998 {
			t.Errorf("line with %d characters, more than email allows", len(line))
		}
	}
}
