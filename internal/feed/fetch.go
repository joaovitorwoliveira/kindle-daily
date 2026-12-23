package feed

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"

	"github.com/joaovitorwoliveira/kindle-daily/internal/download"
)

func Fetch(ctx context.Context, source Source) ([]Item, error) {
	response, err := download.Get(ctx, source.URL)
	if err != nil {
		return nil, err
	}
	return parse(response)
}

func parse(response download.Response) ([]Item, error) {
	decoder := xml.NewDecoder(bytes.NewReader(response.Body))
	root, err := findRoot(decoder)
	if err != nil {
		return nil, fmt.Errorf("parse feed: %w", err)
	}
	switch root.Name.Local {
	case "rss":
		var doc rssDocument
		if err := decoder.DecodeElement(&doc, &root); err != nil {
			return nil, fmt.Errorf("parse RSS: %w", err)
		}
		return doc.items(), nil
	default:
		return nil, fmt.Errorf("not an RSS feed: the page starts with <%s>", root.Name.Local)
	}
}

func findRoot(decoder *xml.Decoder) (xml.StartElement, error) {
	for {
		token, err := decoder.Token()
		if err != nil {
			return xml.StartElement{}, err
		}
		if root, ok := token.(xml.StartElement); ok {
			return root, nil
		}
	}
}
