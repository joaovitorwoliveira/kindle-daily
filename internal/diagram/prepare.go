package diagram

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"slices"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	narrowest       = 600
	widest          = 1600
	longestShape    = 3
	mostPixels      = 40_000_000
	shades          = 32
	flatShades      = 3
	smallestFlat    = 0.6
	largestOneShade = 0.99
	smallestLetter  = 0.0095
)

var (
	errTooSmall   = errors.New("the image is too small to read")
	errShape      = errors.New("the image is too tall or too long for the page")
	errTooLarge   = errors.New("the image has too many pixels")
	errNotDiagram = errors.New("the image looks like a photo or is empty")
	errNoLabels   = errors.New("the image has no text, like a logo")
	errTinyText   = errors.New("the text of the image is too small for the page")
)

func Prepare(content []byte) ([]byte, error) {
	size, _, err := image.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	switch {
	case size.Width < narrowest:
		return nil, errTooSmall
	case size.Height >= size.Width || size.Width > size.Height*longestShape:
		return nil, errShape
	case size.Width*size.Height > mostPixels:
		return nil, errTooLarge
	}
	original, _, err := image.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, err
	}
	page := onWhitePaper(original)
	if !looksDrawn(page) {
		return nil, errNotDiagram
	}
	letters, found := letterHeight(page)
	switch {
	case !found:
		return nil, errNoLabels
	case letters < smallestLetter:
		return nil, errTinyText
	}
	var file bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	if err := encoder.Encode(&file, page); err != nil {
		return nil, err
	}
	return file.Bytes(), nil
}

func onWhitePaper(original image.Image) *image.Gray {
	from := original.Bounds()
	width := min(from.Dx(), widest)
	page := image.NewGray(image.Rect(0, 0, width, max(1, from.Dy()*width/from.Dx())))
	draw.Draw(page, page.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.CatmullRom.Scale(page, page.Bounds(), original, from, draw.Over, nil)
	return page
}

func looksDrawn(page *image.Gray) bool {
	pixels := make([]int, shades)
	for _, shade := range page.Pix {
		pixels[int(shade)*shades/256]++
	}
	slices.Sort(pixels)
	slices.Reverse(pixels)
	flat := 0
	for _, count := range pixels[:flatShades] {
		flat += count
	}
	total := float64(len(page.Pix))
	return float64(flat)/total >= smallestFlat && float64(pixels[0])/total <= largestOneShade
}
