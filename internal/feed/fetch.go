package feed

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
)

const (
	maxFeedBytes     = 10 << 20
	contentNamespace = "http://purl.org/rss/1.0/modules/content/"
)

// Fetch downloads one source. The context sets the deadline.
func Fetch(ctx context.Context, source Source) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "kindle-daily/0.1")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected HTTP status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxFeedBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read feed: %w", err)
	}
	if len(body) > maxFeedBytes {
		return nil, fmt.Errorf("feed is larger than %d bytes", maxFeedBytes)
	}
	return parse(body)
}

type rssDocument struct {
	XMLName xml.Name `xml:"rss"`
	Items   []struct {
		Fields []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"channel>item"`
}

func parse(body []byte) ([]Item, error) {
	var doc rssDocument
	if err := xml.NewDecoder(bytes.NewReader(body)).Decode(&doc); err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}
	items := make([]Item, 0, len(doc.Items))
	for _, entry := range doc.Items {
		var item Item
		var description, content string
		for _, field := range entry.Fields {
			// The namespace separates <description> from extensions such as <media:description>.
			switch field.XMLName {
			case xml.Name{Local: "title"}:
				item.Title = strings.TrimSpace(field.Value)
			case xml.Name{Local: "link"}:
				item.URL = strings.TrimSpace(field.Value)
			case xml.Name{Local: "description"}:
				description = field.Value
			case xml.Name{Space: contentNamespace, Local: "encoded"}:
				content = field.Value
			case xml.Name{Local: "pubDate"}:
				if date, err := mail.ParseDate(strings.TrimSpace(field.Value)); err == nil {
					item.PublishedAt = date.UTC()
				}
			}
		}
		item.Text = description
		if strings.TrimSpace(content) != "" {
			item.Text = content
		}
		items = append(items, item)
	}
	return items, nil
}
