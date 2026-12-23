package feed

import (
	"encoding/xml"
	"html"
	"net/url"
	"strings"
	"time"
)

var atomRoot = xml.Name{Space: "http://www.w3.org/2005/Atom", Local: "feed"}

type atomDocument struct {
	Attributes []xml.Attr  `xml:",any,attr"`
	Entries    []atomEntry `xml:"http://www.w3.org/2005/Atom entry"`
}

type atomEntry struct {
	Title     atomText   `xml:"http://www.w3.org/2005/Atom title"`
	Links     []atomLink `xml:"http://www.w3.org/2005/Atom link"`
	Summary   atomText   `xml:"http://www.w3.org/2005/Atom summary"`
	Content   atomText   `xml:"http://www.w3.org/2005/Atom content"`
	Published string     `xml:"http://www.w3.org/2005/Atom published"`
	Updated   string     `xml:"http://www.w3.org/2005/Atom updated"`
}

type atomLink struct {
	Relation string `xml:"rel,attr"`
	Address  string `xml:"href,attr"`
}

type atomText struct {
	Type   string `xml:"type,attr"`
	Value  string `xml:",chardata"`
	Markup string `xml:",innerxml"`
}

func (doc atomDocument) items(address *url.URL) []Item {
	base := doc.base(address)
	items := make([]Item, 0, len(doc.Entries))
	for _, entry := range doc.Entries {
		text := entry.Content.html()
		if strings.TrimSpace(text) == "" {
			text = entry.Summary.html()
		}
		items = append(items, Item{
			Title:       strings.Join(strings.Fields(PlainText(entry.Title.html())), " "),
			URL:         resolve(base, entry.link()),
			Text:        text,
			PublishedAt: entry.date(),
		})
	}
	return items
}

func (doc atomDocument) base(address *url.URL) *url.URL {
	for _, attribute := range doc.Attributes {
		if attribute.Name.Local != "base" {
			continue
		}
		if base, err := address.Parse(strings.TrimSpace(attribute.Value)); err == nil {
			return base
		}
	}
	return address
}

func (entry atomEntry) link() string {
	for _, link := range entry.Links {
		if link.Relation == "" || link.Relation == "alternate" {
			return strings.TrimSpace(link.Address)
		}
	}
	return ""
}

func (entry atomEntry) date() time.Time {
	for _, text := range []string{entry.Published, entry.Updated} {
		if date, err := time.Parse(time.RFC3339, strings.TrimSpace(text)); err == nil {
			return date.UTC()
		}
	}
	return time.Time{}
}

func (text atomText) html() string {
	switch text.Type {
	case "xhtml":
		return text.Markup
	case "html", "text/html":
		return text.Value
	default:
		return html.EscapeString(text.Value)
	}
}

func resolve(base *url.URL, address string) string {
	if address == "" {
		return ""
	}
	absolute, err := base.Parse(address)
	if err != nil {
		return address
	}
	return absolute.String()
}
