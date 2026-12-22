package article

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fetchPage(t *testing.T, contentType, body string) (Article, error) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.Write([]byte(body))
	}))
	t.Cleanup(server.Close)
	return Fetch(t.Context(), server.URL+"/blog/post")
}

func TestFetchKeepsArticleStructureAndDropsNavigation(t *testing.T) {
	paragraph := "<p>" + strings.Repeat("The team measured the result, compared it, and wrote it down. ", 12) + "</p>"
	page := `<html><head><title>Release</title></head><body>
		<nav><a href="/">Site menu</a><a href="/jobs">Careers</a></nav>
		<article>` + paragraph + `<h2>How it works</h2>` + paragraph +
		`<ul><li>First point of the release</li></ul>
		<pre><code>go run .
exit 0</code></pre>
		<p>Read <a href="../docs">the documentation</a> for the details.</p>` + paragraph + `</article>
		<footer>Copyright notice</footer></body></html>`

	got, err := fetchPage(t, "text/html; charset=utf-8", page)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h2", "How it works", "<li>First point", "<pre>", "go run .\nexit 0", `/docs"`, `href="http://127.0.0.1`} {
		if !strings.Contains(got.HTML, want) {
			t.Errorf("missing %q in:\n%s", want, got.HTML)
		}
	}
	for _, unwanted := range []string{"Site menu", "Careers", "Copyright notice"} {
		if strings.Contains(got.HTML, unwanted) {
			t.Errorf("kept %q", unwanted)
		}
	}
}

func TestFetchCountsWords(t *testing.T) {
	for _, words := range []int{0, 99, 100} {
		body := "<html><body><article><p>" + strings.Repeat("measured ", words) + "</p></article></body></html>"
		if got, err := fetchPage(t, "text/html", body); err != nil || got.Words != words {
			t.Errorf("got %d words, %v; want %d", got.Words, err, words)
		}
	}
}

func TestFetchRejectsOtherContent(t *testing.T) {
	if _, err := fetchPage(t, "application/pdf", "%PDF-1.7"); err == nil {
		t.Error("a PDF was accepted")
	}
}
