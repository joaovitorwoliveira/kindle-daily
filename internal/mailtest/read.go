package mailtest

import (
	"bytes"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"testing"
)

type Received struct {
	Header     mail.Header
	Subject    string
	HTML       string
	FileName   string
	Attachment []byte
}

func Read(t *testing.T, raw []byte) Received {
	t.Helper()
	message, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	received := Received{Header: message.Header}
	if received.Subject, err = new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject")); err != nil {
		t.Fatal(err)
	}
	_, params, err := mime.ParseMediaType(message.Header.Get("Content-Type"))
	if err != nil {
		t.Fatal(err)
	}
	parts := multipart.NewReader(message.Body, params["boundary"])
	for {
		part, err := parts.NextPart()
		if err == io.EOF {
			return received
		}
		if err != nil {
			t.Fatal(err)
		}
		if part.FileName() == "" {
			html, err := io.ReadAll(part)
			if err != nil {
				t.Fatal(err)
			}
			received.HTML = string(html)
			continue
		}
		received.FileName = part.FileName()
		if received.Attachment, err = io.ReadAll(base64.NewDecoder(base64.StdEncoding, part)); err != nil {
			t.Fatal(err)
		}
	}
}
