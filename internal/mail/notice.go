package mail

import (
	_ "embed"
	"html/template"
	"strings"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
)

//go:embed notice.html
var noticeSource string

var noticeTemplate = template.Must(template.New("notice").Parse(noticeSource))

type Notice struct {
	Name     string
	Language language.Language
	Date     time.Time
	OnKindle bool
	Problem  string
}

func (n Notice) Subject() string {
	if n.OnKindle {
		return n.Name + ": " + n.Language.Notice.SubjectIncomplete
	}
	return n.Name + ": " + n.Language.Notice.SubjectMissing
}

func (n Notice) HTML() (string, error) {
	var page strings.Builder
	err := noticeTemplate.Execute(&page, n)
	return page.String(), err
}
