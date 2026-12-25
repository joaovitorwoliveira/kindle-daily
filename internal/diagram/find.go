package diagram

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
)

type Image struct {
	URL         string
	Description string
}

func ReplaceImages(markup, page string, replacement func(Image) string) string {
	base, err := url.Parse(page)
	if err != nil {
		return markup
	}
	var replaced strings.Builder
	tokens := html.NewTokenizer(strings.NewReader(markup))
	for tokens.Next() != html.ErrorToken {
		raw := string(tokens.Raw())
		if image, found := readImage(tokens.Token(), base); found {
			raw = replacement(image)
		}
		replaced.WriteString(raw)
	}
	return replaced.String()
}

func readImage(token html.Token, base *url.URL) (Image, bool) {
	if token.Data != "img" || token.Type != html.StartTagToken && token.Type != html.SelfClosingTagToken {
		return Image{}, false
	}
	var image Image
	for _, attribute := range token.Attr {
		switch attribute.Key {
		case "src":
			address, err := base.Parse(strings.TrimSpace(attribute.Val))
			if err != nil || address.Host == "" || address.Scheme != "https" && address.Scheme != "http" {
				return Image{}, false
			}
			image.URL = address.String()
		case "alt":
			image.Description = strings.Join(strings.Fields(attribute.Val), " ")
		}
	}
	return image, image.URL != ""
}
