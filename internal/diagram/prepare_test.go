package diagram

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func drawPNG(t *testing.T, width, height int, shade func(x, y int) color.Color) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, shade(x, y))
		}
	}
	var file bytes.Buffer
	if err := png.Encode(&file, picture); err != nil {
		t.Fatal(err)
	}
	return file.Bytes()
}

func boxes(x, y int) color.Color {
	if x/50%2 == 0 && y/50%2 == 0 {
		return color.NRGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff}
	}
	return color.Transparent
}

func gradient(x, y int) color.Color { return color.Gray{Y: uint8((x + y) / 5)} }

func blank(int, int) color.Color { return color.White }

func TestDiagramBecomesGrayOnWhiteAndFitsTheScreen(t *testing.T) {
	prepared, err := Prepare(drawPNG(t, 2000, 1000, boxes))
	if err != nil {
		t.Fatal(err)
	}
	page, err := png.Decode(bytes.NewReader(prepared))
	if err != nil {
		t.Fatal(err)
	}
	gray, isGray := page.(*image.Gray)
	if !isGray || gray.Bounds().Dx() != 1600 || gray.Bounds().Dy() != 800 {
		t.Fatalf("got %T %v, want a gray image of 1600x800", page, page.Bounds())
	}
	if paper := gray.GrayAt(60, 60).Y; paper != 0xff {
		t.Errorf("the transparent part has shade %d, want white", paper)
	}
	if box := gray.GrayAt(20, 20).Y; box > 0x60 {
		t.Errorf("the dark box has shade %d", box)
	}
}

func TestSmallDiagramKeepsItsSize(t *testing.T) {
	prepared, err := Prepare(drawPNG(t, 800, 400, boxes))
	if err != nil {
		t.Fatal(err)
	}
	size, err := png.DecodeConfig(bytes.NewReader(prepared))
	if err != nil || size.Width != 800 || size.Height != 400 {
		t.Errorf("got %dx%d, %v", size.Width, size.Height, err)
	}
}

func TestImagesThatDoNotWorkOnTheKindleAreRefused(t *testing.T) {
	for name, test := range map[string]struct {
		content []byte
		want    error
	}{
		"small":  {drawPNG(t, 599, 300, boxes), errTooSmall},
		"square": {drawPNG(t, 700, 700, boxes), errShape},
		"banner": {drawPNG(t, 1000, 100, boxes), errShape},
		"photo":  {drawPNG(t, 800, 450, gradient), errNotDiagram},
		"blank":  {drawPNG(t, 800, 450, blank), errNotDiagram},
	} {
		if _, err := Prepare(test.content); !errors.Is(err, test.want) {
			t.Errorf("%s: got %v, want %v", name, err, test.want)
		}
	}
	if _, err := Prepare([]byte("<svg></svg>")); !errors.Is(err, image.ErrFormat) {
		t.Errorf("unknown format: got %v", err)
	}
}
