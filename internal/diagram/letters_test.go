package diagram

import (
	"image"
	"image/color"
	"testing"

	"github.com/joaovitorwoliveira/kindle-daily/internal/diagramtest"
	"golang.org/x/image/draw"
)

func TestLettersAreMeasuredAgainstTheWidth(t *testing.T) {
	for name, test := range map[string]struct {
		width, textScale int
		ink, paper       color.Color
		least, most      float64
	}{
		"large":      {800, 2, color.Black, color.White, 0.012, 0.025},
		"tiny":       {1600, 1, color.Black, color.White, 0.003, 0.006},
		"white":      {800, 2, color.White, color.Black, 0.012, 0.025},
		"gray":       {800, 2, color.Gray{Y: 0x90}, color.White, 0.012, 0.025},
		"white tiny": {1600, 1, color.White, color.Black, 0.003, 0.006},
	} {
		page := onWhitePaper(diagramtest.Labelled(test.width, test.width/2, test.textScale, test.ink, test.paper))
		if share, found := letterHeight(page); !found || share < test.least || share > test.most {
			t.Errorf("%s: got %.4f, %t, want from %.4f to %.4f", name, share, found, test.least, test.most)
		}
	}
}

func TestDashedLinesAreNotLetters(t *testing.T) {
	labelled := diagramtest.Labelled(800, 400, 2, color.Black, color.White)
	want, _ := letterHeight(onWhitePaper(labelled))
	for y := 200; y < 400; y += 20 {
		for x := 0; x < 800; x += 10 {
			draw.Draw(labelled, image.Rect(x, y, x+6, y+3), image.Black, image.Point{}, draw.Src)
		}
	}
	if share, found := letterHeight(onWhitePaper(labelled)); !found || share != want {
		t.Errorf("got %.4f, %t with dashed lines, want %.4f", share, found, want)
	}
}

func TestPictureWithoutTextHasNoLetters(t *testing.T) {
	page := image.NewGray(image.Rect(0, 0, 800, 400))
	draw.Draw(page, image.Rect(100, 100, 300, 300), image.White, image.Point{}, draw.Src)
	if share, found := letterHeight(page); found {
		t.Errorf("found letters with %.4f of the width", share)
	}
}
