package epub

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/language"
)

func inLanguage(code string) language.Language {
	found, err := language.Find(code)
	if err != nil {
		panic(err)
	}
	return found
}

func samplePNG() []byte {
	var file bytes.Buffer
	if err := png.Encode(&file, image.NewGray(image.Rect(0, 0, 60, 30))); err != nil {
		panic(err)
	}
	return file.Bytes()
}

func sampleBook() Book {
	return Book{
		Name:        "Fast & Curious",
		Language:    inLanguage("en"),
		CollectedAt: time.Date(2026, 12, 22, 9, 30, 0, 0, time.UTC),
		Stories: []Story{
			{Section: "R&D <Lab>", Headline: `Fast & "safe" <script> 🚀`, Deck: "Less <b>noise</b>.", Source: "Q&A Blog", Paragraphs: []string{"One < two.", "It's \x00\x0bdone. See https://news.example/a."}, Diagrams: []Diagram{
				{AfterParagraph: 2, Description: `Boxes & "arrows"`, PNG: samplePNG()}, {AfterParagraph: 1, PNG: samplePNG()},
			}},
			{Section: "Tools", Headline: "Second", Deck: "Deck.", Source: "Blog", Paragraphs: []string{"Short."}},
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
		if name == "mimetype" || name == "EPUB/cover.jpg" || strings.HasSuffix(name, ".png") || name == "EPUB/style.css" {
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
	assertContains(t, pages["EPUB/story-0.xhtml"], "R&amp;D &lt;Lab&gt;", "&lt;script&gt; 🚀", "Less &lt;b&gt;noise&lt;/b&gt;.", "Q&amp;A Blog", "One &lt; two.", "done.")
}

func assertContains(t *testing.T, content string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(content, want) {
			t.Errorf("missing %q in:\n%s", want, content)
		}
	}
}

func TestFrontPageLinksToEveryStory(t *testing.T) {
	pages := unzip(t, render(t, sampleBook()))
	front := pages["EPUB/front.xhtml"]
	assertContains(t, front, "2 stories · 1 minute of reading", "Tuesday, December 22, 2026", "Q&amp;A Blog · 1 min read")
	for _, page := range []string{front, pages["EPUB/nav.xhtml"]} {
		assertContains(t, page, `<a href="story-0.xhtml">Fast &amp;`, `<a href="story-1.xhtml">Second</a>`)
	}
}

func TestNameAppearsInTheLibraryAndOnTheFrontPage(t *testing.T) {
	pages := unzip(t, render(t, sampleBook()))
	assertContains(t, pages["EPUB/package.opf"], "<dc:title>Fast &amp; Curious, December 22</dc:title>", "<dc:creator>Fast &amp; Curious</dc:creator>")
	assertContains(t, pages["EPUB/front.xhtml"], `<p class="name">Fast &amp; Curious</p>`)
}

func TestFixedTextsFollowTheLanguage(t *testing.T) {
	book := sampleBook()
	book.Language = inLanguage("pt-BR")
	pages := unzip(t, render(t, book))
	assertContains(t, pages["EPUB/package.opf"], "<dc:language>pt-BR</dc:language>", "Fast &amp; Curious, 22 de dezembro</dc:title>")
	assertContains(t, pages["EPUB/front.xhtml"], "2 notícias · 1 minuto de leitura", "Terça-feira, 22 de dezembro de 2026", "Blog · 1 min de leitura")
	assertContains(t, pages["EPUB/nav.xhtml"], "<h1>Sumário</h1>", ">Primeira página</a>")
	assertContains(t, pages["EPUB/story-0.xhtml"], "Blog · 1 min de leitura")
	for _, page := range []string{"front", "nav", "story-0", "story-1"} {
		assertContains(t, pages["EPUB/"+page+".xhtml"], `xml:lang="pt-BR" lang="pt-BR"`)
	}
}

func TestFileNameIsSafeOnEveryComputer(t *testing.T) {
	for name, want := range map[string]string{
		"The Morning News":  "the-morning-news-2026-12-22.epub",
		"Notícias da Manhã": "noticias-da-manha-2026-12-22.epub",
		"../AI: 24/7?":      "ai-24-7-2026-12-22.epub",
		"Утро":              "newspaper-2026-12-22.epub",
	} {
		book := sampleBook()
		book.Name = name
		if got := book.FileName(); got != want {
			t.Errorf("got %q for %q, want %q", got, name, want)
		}
	}
}

func TestDiagramsComeAfterTheirParagraphs(t *testing.T) {
	pages := unzip(t, render(t, sampleBook()))
	story := pages["EPUB/story-0.xhtml"]
	assertContains(t, story, `alt="Boxes &amp; &#34;arrows&#34;"`, `alt="Q&amp;A Blog"`, `<p class="credit">Q&amp;A Blog</p>`)
	last := -1
	for _, part := range []string{"One &lt; two.", "diagram-0-1.png", "done.", "diagram-0-0.png"} {
		position := strings.Index(story, part)
		if position <= last {
			t.Errorf("%q is at %d, want it after %d", part, position, last)
		}
		last = position
	}
	for _, name := range []string{"diagram-0-0.png", "diagram-0-1.png"} {
		assertContains(t, pages["EPUB/package.opf"], `href="`+name+`" media-type="image/png"`)
		if pages["EPUB/"+name] != string(samplePNG()) {
			t.Errorf("%s has other content", name)
		}
	}
	if strings.Contains(pages["EPUB/story-1.xhtml"], "<img") {
		t.Error("the story without diagrams has an image")
	}
}

func TestOnlyFrontPageAndContentsHaveLinks(t *testing.T) {
	for name, content := range unzip(t, render(t, sampleBook())) {
		if strings.HasPrefix(name, "EPUB/story-") && strings.Contains(content, "<a ") {
			t.Errorf("%s has a link", name)
		}
	}
}

func TestContentsStayOutOfTheReadingOrder(t *testing.T) {
	_, spine, _ := strings.Cut(unzip(t, render(t, sampleBook()))["EPUB/package.opf"], "<spine>")
	ids := regexp.MustCompile(`idref="([^"]+)"`).FindAllStringSubmatch(spine, -1)
	var order []string
	for _, id := range ids {
		order = append(order, id[1])
	}
	if want := []string{"front", "story-0", "story-1"}; !slices.Equal(order, want) {
		t.Errorf("got reading order %v, want %v", order, want)
	}
}

func TestEachWeekdayHasItsOwnCover(t *testing.T) {
	covers := map[string]bool{}
	book := sampleBook()
	for range 7 {
		cover := unzip(t, render(t, book))["EPUB/cover.jpg"]
		size, err := jpeg.DecodeConfig(strings.NewReader(cover))
		if err != nil || size.Width != 1600 || size.Height != 2560 {
			t.Errorf("%s: got cover %dx%d, %v", book.CollectedAt.Weekday(), size.Width, size.Height, err)
		}
		covers[cover] = true
		book.CollectedAt = book.CollectedAt.AddDate(0, 0, 1)
	}
	if len(covers) != 7 {
		t.Errorf("got %d different covers, want 7", len(covers))
	}
}

func TestSameBookProducesSameFile(t *testing.T) {
	if !bytes.Equal(render(t, sampleBook()), render(t, sampleBook())) {
		t.Error("two files from the same book differ")
	}
}

func TestReadingMinutesRoundsUp(t *testing.T) {
	for words, want := range map[int]int{1: 1, 230: 1, 231: 2} {
		book := Book{Stories: []Story{{Paragraphs: []string{strings.Repeat("word ", words)}}}}
		if got := book.Minutes(); got != want {
			t.Errorf("%d words: got %d minutes, want %d", words, got, want)
		}
	}
}

func TestEPUBCheckAcceptsFile(t *testing.T) {
	checker := os.Getenv("EPUBCHECK_JAR")
	if checker == "" {
		t.Skip("EPUBCHECK_JAR is not set")
	}
	for _, code := range language.Codes() {
		book := sampleBook()
		book.Language = inLanguage(code)
		path := filepath.Join(t.TempDir(), code+".epub")
		if err := os.WriteFile(path, render(t, book), 0o600); err != nil {
			t.Fatal(err)
		}
		if output, err := exec.Command("java", "-jar", checker, "--failonwarnings", path).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", code, err, output)
		}
	}
}
