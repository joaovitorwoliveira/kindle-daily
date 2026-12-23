package epub

import (
	"bytes"
	"image"
	"image/jpeg"
	"strings"
	"testing"
	"time"
)

func drawCover(t *testing.T, name string) image.Image {
	t.Helper()
	var file bytes.Buffer
	if err := writeCover(&file, name, time.Monday); err != nil {
		t.Fatal(err)
	}
	cover, err := jpeg.Decode(&file)
	if err != nil {
		t.Fatal(err)
	}
	return cover
}

func nameEdges(cover image.Image) (left, right int) {
	const top, bottom = 200, 425
	left = cover.Bounds().Dx()
	for y := top; y < bottom; y++ {
		for x := range cover.Bounds().Dx() {
			if red, _, _, _ := cover.At(x, y).RGBA(); red < 0x8000 {
				left, right = min(left, x), max(right, x)
			}
		}
	}
	return left, right
}

func TestCoverNameIsCenteredAndFitsBetweenTheMargins(t *testing.T) {
	const margin, tolerance = 130, 20
	for _, name := range []string{"Moda", "The Morning News", "Notícias da Manhã", strings.Repeat("W", 40)} {
		left, right := nameEdges(drawCover(t, name))
		if left < margin || right > 1600-margin || left >= right {
			t.Errorf("%s: drawn from %d to %d", name, left, right)
		}
		if middle := (left + right) / 2; middle < 800-tolerance || middle > 800+tolerance {
			t.Errorf("%s: middle at %d, want 800", name, middle)
		}
	}
}

func TestNameNeedsCharactersThatTheCoverCanShow(t *testing.T) {
	for _, name := range []string{"The Morning News", "Notícias da Manhã", "Dziennik Łódzki", "Утро"} {
		if err := CheckName(name); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := CheckName("朝刊"); err == nil {
		t.Error("accepted a name that the cover cannot show")
	}
}
