package epub

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"strings"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

const (
	coverFont     = "assets/fonts/PlayfairDisplay-ExtraBold.ttf"
	coverQuality  = 88
	nameSize      = 146
	nameMaxWidth  = 1300
	nameMiddle    = 313
	pointsPerInch = 72
)

var ink = color.RGBA{0x11, 0x11, 0x11, 0xff}

func CheckName(name string) error {
	letters, err := readCoverFont()
	if err != nil {
		return err
	}
	var buffer sfnt.Buffer
	for _, letter := range name {
		glyph, err := letters.GlyphIndex(&buffer, letter)
		if err != nil {
			return err
		}
		if glyph == 0 {
			return fmt.Errorf("the cover font does not have the character %q", letter)
		}
	}
	return nil
}

func writeCover(w io.Writer, name string, day time.Weekday) error {
	drawing, err := assets.ReadFile("assets/covers/" + strings.ToLower(day.String()) + ".png")
	if err != nil {
		return err
	}
	background, err := png.Decode(bytes.NewReader(drawing))
	if err != nil {
		return err
	}
	cover := image.NewRGBA(background.Bounds())
	draw.Draw(cover, cover.Bounds(), background, image.Point{}, draw.Src)
	if err := drawName(cover, name); err != nil {
		return err
	}
	return jpeg.Encode(w, cover, &jpeg.Options{Quality: coverQuality})
}

func drawName(cover draw.Image, name string) error {
	letters, err := readCoverFont()
	if err != nil {
		return err
	}
	face, err := newFace(letters, nameSize)
	if err != nil {
		return err
	}
	if width := font.MeasureString(face, name).Ceil(); width > nameMaxWidth {
		face, err = newFace(letters, nameSize*nameMaxWidth/float64(width))
		if err != nil {
			return err
		}
	}
	capital, _ := font.BoundString(face, "H")
	pen := font.Drawer{Dst: cover, Src: image.NewUniform(ink), Face: face}
	pen.Dot = fixed.Point26_6{
		X: (fixed.I(cover.Bounds().Dx()) - pen.MeasureString(name)) / 2,
		Y: fixed.I(nameMiddle) - capital.Min.Y/2,
	}
	pen.DrawString(name)
	return nil
}

func readCoverFont() (*sfnt.Font, error) {
	content, err := assets.ReadFile(coverFont)
	if err != nil {
		return nil, err
	}
	return opentype.Parse(content)
}

func newFace(letters *sfnt.Font, size float64) (font.Face, error) {
	return opentype.NewFace(letters, &opentype.FaceOptions{Size: size, DPI: pointsPerInch, Hinting: font.HintingNone})
}
