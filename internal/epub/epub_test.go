package epub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func sampleBook() Book {
	day := time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC)
	return Book{
		Title:       "Kindle Daily, 22 December 2026",
		CollectedAt: day,
		Sections: []Section{
			{Name: "R&D <Lab>", Stories: []Story{
				{Title: `Fast & "safe" <script> 🚀`, URL: "https://news.example/a?x=1&y=two words", Paragraphs: []string{"One < two.", "It's \x00\x0bdone."}, PublishedAt: day},
				{Title: "No text", URL: "https://news.example/b"},
			}},
			{Name: "Other", Stories: []Story{{Title: "Last", URL: "https://news.example/c", Paragraphs: []string{"Short."}}}},
		},
	}
}

func render(t *testing.T, book Book) []byte {
	t.Helper()
	var file bytes.Buffer
	if err := Write(&file, book); err != nil {
		t.Fatal(err)
	}
	return file.Bytes()
}

func unzip(t *testing.T, file []byte) map[string]string {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	if first := archive.File[0]; first.Name != "mimetype" || first.Method != zip.Store {
		t.Errorf("first file is %q with method %d, want an uncompressed mimetype", first.Name, first.Method)
	}
	pages := map[string]string{}
	for _, entry := range archive.File {
		reader, err := entry.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(reader)
		if err != nil {
			t.Fatal(err)
		}
		pages[entry.Name] = string(content)
	}
	return pages
}

func TestSpecialCharactersKeepPagesWellFormed(t *testing.T) {
	pages := unzip(t, render(t, sampleBook()))
	for name, content := range pages {
		if name == "mimetype" {
			continue
		}
		decoder := xml.NewDecoder(strings.NewReader(content))
		for {
			_, err := decoder.Token()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
	}
	section := pages["EPUB/section-0.xhtml"]
	for _, want := range []string{"R&amp;D &lt;Lab&gt;", "&lt;script&gt; 🚀", "One &lt; two.", "22 December 2026"} {
		if !strings.Contains(section, want) {
			t.Errorf("missing %q in:\n%s", want, section)
		}
	}
}

func TestContentsLinksReachEveryStory(t *testing.T) {
	pages := unzip(t, render(t, sampleBook()))
	links := regexp.MustCompile(`href="([^"#]+)#([^"]+)"`).FindAllStringSubmatch(pages["EPUB/nav.xhtml"], -1)
	if len(links) != 3 {
		t.Fatalf("got %d story links, want 3", len(links))
	}
	for _, link := range links {
		if !strings.Contains(pages["EPUB/"+link[1]], `id="`+link[2]+`"`) {
			t.Errorf("broken link %s#%s", link[1], link[2])
		}
	}
}

func TestSameBookProducesSameFile(t *testing.T) {
	if !bytes.Equal(render(t, sampleBook()), render(t, sampleBook())) {
		t.Error("two files from the same book differ")
	}
}

func TestReadingMinutesRoundsUp(t *testing.T) {
	for words, want := range map[int]int{1: 1, 230: 1, 231: 2} {
		book := Book{Sections: []Section{{Stories: []Story{{Paragraphs: []string{strings.Repeat("word ", words)}}}}}}
		if got := book.ReadingMinutes(); got != want {
			t.Errorf("%d words: got %d minutes, want %d", words, got, want)
		}
	}
}

func TestEPUBCheckAcceptsFile(t *testing.T) {
	checker := os.Getenv("EPUBCHECK_JAR")
	if checker == "" {
		t.Skip("EPUBCHECK_JAR is not set")
	}
	path := filepath.Join(t.TempDir(), "sample.epub")
	if err := os.WriteFile(path, render(t, sampleBook()), 0o600); err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("java", "-jar", checker, "--failonwarnings", path).CombinedOutput(); err != nil {
		t.Errorf("%v\n%s", err, output)
	}
}
