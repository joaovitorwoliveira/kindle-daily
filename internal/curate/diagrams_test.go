package curate

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/joaovitorwoliveira/kindle-daily/internal/feed"
	"github.com/joaovitorwoliveira/kindle-daily/internal/store"
)

func serveImages(t *testing.T, requests *[]string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*requests = append(*requests, r.URL.Path)
		if r.URL.Path == "/missing.png" {
			http.NotFound(w, r)
			return
		}
		size := image.Rect(0, 0, 800, 400)
		if r.URL.Path == "/small.png" {
			size = image.Rect(0, 0, 80, 40)
		}
		picture := image.NewGray(size)
		draw.Draw(picture, picture.Bounds(), image.White, image.Point{}, draw.Src)
		draw.Draw(picture, image.Rect(0, 0, size.Dx()/4, size.Dy()), image.NewUniform(color.Black), image.Point{}, draw.Src)
		if err := png.Encode(w, picture); err != nil {
			t.Error(err)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func addIllustratedStory(t *testing.T, db *store.Store, server string) {
	t.Helper()
	text := "<p>" + strings.Repeat("fact ", 1000) + `</p><img src="/small.png"><img src="/missing.png">` +
		`<p>First part.</p><img src="/flow.png" alt="The &quot;flow&quot;"><p>Second part.</p><img src="/map.png"><img src="/flow.png">`
	batch := store.Batch{RunAt: today, Source: "Blog", Entries: []store.Entry{{Key: server, Item: feed.Item{
		Title: "a", URL: server + "/post", Text: text, PublishedAt: today.Add(-time.Hour),
	}}}}
	if err := db.Save(t.Context(), batch); err != nil {
		t.Fatal(err)
	}
}

func TestTheModelPlacesReadableDiagrams(t *testing.T) {
	var requests []string
	server := serveImages(t, &requests)
	db := openStore(t)
	addIllustratedStory(t, db, server.URL)
	editor := newEditor(map[string]int{"a": 9})
	editor.diagrams = []diagramChoice{{Image: 3, AfterParagraph: 1}, {Image: 1, AfterParagraph: 9}, {Image: 1, AfterParagraph: 1}, {Image: 1, AfterParagraph: 1}}
	illustrated := brief
	illustrated.MaxDiagrams = 3
	if _, err := Run(t.Context(), db, editor, illustrated, today, 24*time.Hour); err != nil {
		t.Fatal(err)
	}
	if article := editor.articles["a"]; !strings.HasSuffix(article, `fact First part. [image 1: The "flow"] Second part. [image 2: ]`) {
		t.Errorf("the model read %q", article[len(article)-100:])
	}
	if len(requests) != 4 || editor.maxDiagrams[0] != 2 {
		t.Errorf("downloaded %v and allowed %v diagrams", requests, editor.maxDiagrams)
	}
	stories, err := db.EditionStories(t.Context(), "2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	diagrams := stories[0].Diagrams
	if len(diagrams) != 1 || diagrams[0].Description != `The "flow"` || diagrams[0].AfterParagraph != 1 || len(diagrams[0].PNG) == 0 {
		t.Errorf("saved %+v", diagrams)
	}
}

func TestImagesAreNotDownloadedWhenDiagramsAreOff(t *testing.T) {
	var requests []string
	server := serveImages(t, &requests)
	db := openStore(t)
	addIllustratedStory(t, db, server.URL)
	editor := newEditor(map[string]int{"a": 9})
	editor.diagrams = []diagramChoice{{Image: 1, AfterParagraph: 1}}
	if _, err := runEdition(t, db, editor, today); err != nil {
		t.Fatal(err)
	}
	stories, err := db.EditionStories(t.Context(), "2026-12-23")
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 0 || strings.Contains(editor.articles["a"], "[image") || len(stories[0].Diagrams) != 0 {
		t.Errorf("requested %v, saved %d diagrams", requests, len(stories[0].Diagrams))
	}
}

func TestExtraDiagramsAreLeftOut(t *testing.T) {
	offered := []store.Diagram{{Description: "one"}, {Description: "two"}, {Description: "three"}}
	picked := pickDiagrams([]diagramChoice{{2, 1}, {3, 2}, {1, 2}}, offered, 2, 2)
	if len(picked) != 2 || picked[0].Description != "two" || picked[1].Description != "three" {
		t.Errorf("picked %+v", picked)
	}
}
