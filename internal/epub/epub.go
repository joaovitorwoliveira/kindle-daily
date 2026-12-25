package epub

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/xml"
	"errors"
	"fmt"
	"html/template"
	"io"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
	"golang.org/x/text/unicode/norm"
)

//go:embed templates
var templateFiles embed.FS

//go:embed assets
var assets embed.FS

var templates = template.Must(template.ParseFS(templateFiles, "templates/*"))

const wordsPerMinute = 230

type Book struct {
	Name        string
	Language    language.Language
	CollectedAt time.Time
	Stories     []Story
}

type Story struct {
	Section    string
	Headline   string
	Deck       string
	Source     string
	Paragraphs []string
	Diagrams   []Diagram
}

type Diagram struct {
	AfterParagraph int
	Description    string
	PNG            []byte
}

type storyPage struct {
	Story
	Number   int
	Language language.Language
}

func (b Book) Title() string {
	return b.Name + ", " + b.Language.FormatShortDate(b.CollectedAt)
}

func (b Book) FileName() string {
	plain := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return unicode.ToLower(r)
	}, norm.NFD.String(b.Name))
	words := strings.FieldsFunc(plain, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	})
	if len(words) == 0 {
		words = []string{"newspaper"}
	}
	return strings.Join(words, "-") + "-" + b.CollectedAt.Format(time.DateOnly) + ".epub"
}

func (b Book) Minutes() int {
	words := 0
	for _, story := range b.Stories {
		words += story.words()
	}
	return MinutesToRead(words)
}

func (s Story) Minutes() int { return MinutesToRead(s.words()) }

func (s Story) words() int {
	return len(strings.Fields(s.Headline + " " + s.Deck + " " + strings.Join(s.Paragraphs, " ")))
}

func (d Diagram) Follows(paragraphIndex int) bool { return d.AfterParagraph == paragraphIndex+1 }

func MinutesToRead(words int) int {
	return (words + wordsPerMinute - 1) / wordsPerMinute
}

func Write(w io.Writer, book Book) error {
	archive := zip.NewWriter(w)
	mimetype, err := archive.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return err
	}
	if _, err := io.WriteString(mimetype, "application/epub+zip"); err != nil {
		return err
	}
	if err := errors.Join(
		addPage(archive, "META-INF/container.xml", "container.xml", nil),
		addPage(archive, "EPUB/package.opf", "package.opf", book),
		addPage(archive, "EPUB/nav.xhtml", "nav.xhtml", book),
		addCover(archive, book),
		addAsset(archive, "EPUB/style.css", "style.css"),
		addPage(archive, "EPUB/front.xhtml", "front.xhtml", book),
	); err != nil {
		return err
	}
	for i, story := range book.Stories {
		name := "EPUB/story-" + strconv.Itoa(i) + ".xhtml"
		if err := addPage(archive, name, "story.xhtml", storyPage{story, i, book.Language}); err != nil {
			return err
		}
		for n, diagram := range story.Diagrams {
			if err := addFile(archive, fmt.Sprintf("EPUB/diagram-%d-%d.png", i, n), diagram.PNG); err != nil {
				return err
			}
		}
	}
	return archive.Close()
}

func addCover(archive *zip.Writer, book Book) error {
	file, err := archive.Create("EPUB/cover.jpg")
	if err != nil {
		return err
	}
	return writeCover(file, book.Name, book.CollectedAt.Weekday())
}

func addAsset(archive *zip.Writer, name, asset string) error {
	content, err := assets.ReadFile("assets/" + asset)
	if err != nil {
		return err
	}
	return addFile(archive, name, content)
}

func addFile(archive *zip.Writer, name string, content []byte) error {
	file, err := archive.Create(name)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return err
}

func addPage(archive *zip.Writer, name, templateName string, data any) error {
	var page bytes.Buffer
	if err := templates.ExecuteTemplate(&page, templateName, data); err != nil {
		return err
	}
	file, err := archive.Create(name)
	if err != nil {
		return err
	}
	if _, err := io.WriteString(file, xml.Header); err != nil {
		return err
	}
	_, err = file.Write(bytes.Map(dropInvalidXML, page.Bytes()))
	return err
}

func dropInvalidXML(r rune) rune {
	switch {
	case r == '\t', r == '\n', r == '\r',
		r >= 0x20 && r <= 0xD7FF,
		r >= 0xE000 && r <= 0xFFFD,
		r >= 0x10000:
		return r
	default:
		return -1
	}
}
