package mail

import (
	_ "embed"
	"html/template"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
)

//go:embed digest.html
var digestSource string

var digestTemplate = template.Must(template.New("digest").Parse(digestSource))

type Digest struct {
	Name     string
	Language language.Language
	Date     time.Time
	Links    []Link
}

type Link struct {
	Headline string
	Source   string
	URL      string
}

func (d Digest) HTML() (string, error) {
	var page strings.Builder
	err := digestTemplate.Execute(&page, d)
	return page.String(), err
}
