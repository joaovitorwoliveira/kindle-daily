package mail

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/textproto"
	"time"
)

const encodedLineLength = 76

type Message struct {
	To         string
	Subject    string
	HTML       string
	Attachment *Attachment
}

type Attachment struct {
	Name    string
	Type    string
	Content []byte
}

func (m Message) encode(from string, date time.Time) ([]byte, error) {
	var encoded bytes.Buffer
	parts := multipart.NewWriter(&encoded)
	fmt.Fprintf(&encoded, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMIME-Version: 1.0\r\nContent-Type: multipart/mixed; boundary=%s\r\n\r\n",
		from, m.To, mime.QEncoding.Encode("utf-8", m.Subject), date.Format(time.RFC1123Z), parts.Boundary())
	if err := addHTML(parts, m.HTML); err != nil {
		return nil, err
	}
	if m.Attachment != nil {
		if err := addAttachment(parts, *m.Attachment); err != nil {
			return nil, err
		}
	}
	if err := parts.Close(); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

func addHTML(parts *multipart.Writer, content string) error {
	part, err := parts.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {"text/html; charset=utf-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	encoder := quotedprintable.NewWriter(part)
	if _, err := io.WriteString(encoder, content); err != nil {
		return err
	}
	return encoder.Close()
}

func addAttachment(parts *multipart.Writer, file Attachment) error {
	part, err := parts.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {file.Type},
		"Content-Transfer-Encoding": {"base64"},
		"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": file.Name})},
	})
	if err != nil {
		return err
	}
	content := base64.StdEncoding.EncodeToString(file.Content)
	for len(content) > 0 {
		line := content[:min(encodedLineLength, len(content))]
		if _, err := io.WriteString(part, line+"\r\n"); err != nil {
			return err
		}
		content = content[len(line):]
	}
	return nil
}
