package mail

import (
	_ "embed"
	"html/template"
	"strings"
	"time"
)

//go:embed notice.html
var noticeSource string

var noticeTemplate = template.Must(template.New("notice").Parse(noticeSource))

type Notice struct {
	Name     string
	Date     time.Time
	OnKindle bool
	Problem  string
}

func (n Notice) Subject() string {
	if n.OnKindle {
		return n.Name + ": a problem with today's edition"
	}
	return n.Name + ": no edition today"
}

func (n Notice) HTML() (string, error) {
	var page strings.Builder
	err := noticeTemplate.Execute(&page, n)
	return page.String(), err
}
