package diagram

import (
	"slices"
	"strings"
	"testing"
)

func TestReplaceImagesFindsWebImagesAndKeepsTheRest(t *testing.T) {
	const markup = `<p>Before &lt;b&gt;</p><IMG alt="A  big
map" src="https://news.example/a.png?x=1&amp;y=2"><figure><img src="/b.png"/><figcaption>Figure 2</figcaption></figure>` +
		`<img src="data:image/png;base64,AAAA"><img alt="no address"><picture><source srcset="c.webp"></picture>`
	var found []Image
	got := ReplaceImages(markup, "https://blog.example/post/1", func(image Image) string {
		found = append(found, image)
		return "[" + image.Description + "]"
	})
	want := []Image{{URL: "https://news.example/a.png?x=1&y=2", Description: "A big map"}, {URL: "https://blog.example/b.png"}}
	if !slices.Equal(found, want) {
		t.Errorf("found %q, want %q", found, want)
	}
	for _, part := range []string{"<p>Before &lt;b&gt;</p>[A big map]<figure>[]<figcaption>Figure 2", "data:image/png", `alt="no address"`} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in %q", part, got)
		}
	}
}
