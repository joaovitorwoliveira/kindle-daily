package diagramtest

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

var labels = []string{"client sends a request", "server checks the cache", "database keeps the rows"}

func Labelled(width, height, textScale int, ink, paper color.Color) *image.NRGBA {
	small := image.NewNRGBA(image.Rect(0, 0, width/textScale, height/textScale))
	draw.Draw(small, small.Bounds(), image.NewUniform(paper), image.Point{}, draw.Src)
	box := image.Rect(0, small.Bounds().Dy()*3/4, small.Bounds().Dx()/2, small.Bounds().Dy())
	draw.Draw(small, box, image.NewUniform(ink), image.Point{}, draw.Src)
	pen := font.Drawer{Dst: small, Src: image.NewUniform(ink), Face: basicfont.Face7x13}
	for i, label := range labels {
		pen.Dot = fixed.P(10, 20*(i+1))
		pen.DrawString(label)
	}
	page := image.NewNRGBA(image.Rect(0, 0, width, height))
	draw.NearestNeighbor.Scale(page, page.Bounds(), small, small.Bounds(), draw.Src, nil)
	return page
}
