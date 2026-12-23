package epub

import (
	"archive/zip"
	"bytes"
	"embed"
	"encoding/xml"
	"html/template"
	"io"
	"strconv"
	"strings"
	"time"
)

//go:embed templates
var templateFiles embed.FS

var templates = template.Must(template.ParseFS(templateFiles, "templates/*"))

const wordsPerMinute = 230

type Book struct {
	Title       string
	CollectedAt time.Time
	Sections    []Section
}

type Section struct {
	Name    string
	Stories []Story
}

type Story struct {
	Title       string
	URL         string
	Paragraphs  []string
	PublishedAt time.Time
}

func (b Book) StoryCount() int {
	count := 0
	for _, section := range b.Sections {
		count += len(section.Stories)
	}
	return count
}

func (b Book) ReadingMinutes() int {
	words := 0
	for _, section := range b.Sections {
		for _, story := range section.Stories {
			words += len(strings.Fields(story.Title))
			for _, paragraph := range story.Paragraphs {
				words += len(strings.Fields(paragraph))
			}
		}
	}
	return max(1, MinutesToRead(words))
}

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
	if err := addPage(archive, "META-INF/container.xml", "container.xml", nil); err != nil {
		return err
	}
	if err := addPage(archive, "EPUB/package.opf", "package.opf", book); err != nil {
		return err
	}
	if err := addPage(archive, "EPUB/nav.xhtml", "nav.xhtml", book); err != nil {
		return err
	}
	for i, section := range book.Sections {
		name := "EPUB/section-" + strconv.Itoa(i) + ".xhtml"
		if err := addPage(archive, name, "section.xhtml", section); err != nil {
			return err
		}
	}
	return archive.Close()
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
