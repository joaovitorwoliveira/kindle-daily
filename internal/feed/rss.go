package feed

import (
	"encoding/xml"
	"net/mail"
	"strings"
)

const contentNamespace = "http://purl.org/rss/1.0/modules/content/"

type rssDocument struct {
	Items []struct {
		Fields []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"channel>item"`
}

func (doc rssDocument) items() []Item {
	items := make([]Item, 0, len(doc.Items))
	for _, entry := range doc.Items {
		var item Item
		var description, content string
		for _, field := range entry.Fields {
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
	return items
}
