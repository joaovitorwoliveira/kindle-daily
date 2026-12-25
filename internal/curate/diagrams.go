package curate

import (
	"context"
	"fmt"
	"html"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/diagram"
	"github.com/joaovitorwoliveira/kindle-daily/internal/download"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

const (
	mostImages    = 20
	imagesTimeout = time.Minute
)

type diagramChoice struct {
	Image          int `json:"image"`
	AfterParagraph int `json:"after_paragraph"`
}

func offerDiagrams(ctx context.Context, story store.Candidate) (string, []store.Diagram) {
	ctx, cancel := context.WithTimeout(ctx, imagesTimeout)
	defer cancel()
	var offered []store.Diagram
	seen := map[string]bool{}
	markup := diagram.ReplaceImages(story.HTML, story.URL, func(image diagram.Image) string {
		if seen[image.URL] || len(seen) == mostImages {
			return ""
		}
		seen[image.URL] = true
		content, err := fetchDiagram(ctx, image.URL)
		if err != nil {
			return ""
		}
		offered = append(offered, store.Diagram{Description: image.Description, PNG: content})
		return html.EscapeString(fmt.Sprintf(" [image %d: %s] ", len(offered), image.Description))
	})
	return markup, offered
}

func fetchDiagram(ctx context.Context, address string) ([]byte, error) {
	response, err := download.Get(ctx, address)
	if err != nil {
		return nil, err
	}
	return diagram.Prepare(response.Body)
}

func pickDiagrams(choices []diagramChoice, offered []store.Diagram, paragraphs, most int) []store.Diagram {
	var picked []store.Diagram
	used := map[int]bool{}
	for _, choice := range choices {
		valid := choice.Image >= 1 && choice.Image <= len(offered) &&
			choice.AfterParagraph >= 1 && choice.AfterParagraph <= paragraphs
		if !valid || used[choice.Image] || len(picked) == most {
			continue
		}
		used[choice.Image] = true
		chosen := offered[choice.Image-1]
		chosen.AfterParagraph = choice.AfterParagraph
		picked = append(picked, chosen)
	}
	return picked
}
