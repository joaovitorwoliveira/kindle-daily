package article

import (
	"bytes"
	"context"
	"fmt"
	"mime"
	"strings"

	"codeberg.org/readeck/go-readability/v2"

	"github.com/joaovitorwoliveira/kindle-daily/internal/download"
)

type Article struct {
	HTML  string
	Words int
}

func Fetch(ctx context.Context, address string) (Article, error) {
	page, err := download.Get(ctx, address)
	if err != nil {
		return Article{}, err
	}
	mediaType, _, err := mime.ParseMediaType(page.ContentType)
	if err != nil || (mediaType != "text/html" && mediaType != "application/xhtml+xml") {
		return Article{}, fmt.Errorf("not an HTML page: %q", page.ContentType)
	}
	extracted, err := readability.FromReader(bytes.NewReader(page.Body), page.URL)
	if err != nil {
		return Article{}, fmt.Errorf("extract article: %w", err)
	}
	if extracted.Node == nil {
		return Article{}, nil
	}
	var markup, text strings.Builder
	if err := extracted.RenderHTML(&markup); err != nil {
		return Article{}, fmt.Errorf("render article: %w", err)
	}
	if err := extracted.RenderText(&text); err != nil {
		return Article{}, fmt.Errorf("read article text: %w", err)
	}
	return Article{HTML: markup.String(), Words: len(strings.Fields(text.String()))}, nil
}
