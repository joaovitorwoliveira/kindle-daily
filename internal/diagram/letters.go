package diagram

import (
	"image"
	"slices"
)

const (
	inkContrast      = 28
	thickestStroke   = 60
	shortestLetter   = 3
	tallestLetter    = 12
	widestLetter     = 6
	letterGap        = 2
	letterNeighbours = 2
	fewestLetters    = 12
	solidShape       = 0.85
)

func letterHeight(page *image.Gray) (share float64, found bool) {
	width := page.Bounds().Dx()
	reach := max(4, width/thickestStroke/2)
	var heights []int
	for _, ink := range [][]bool{
		inkOn(page, reach, func(shade uint8) uint8 { return shade }),
		inkOn(page, reach, func(shade uint8) uint8 { return 255 - shade }),
	} {
		heights = append(heights, letterHeights(shapes(ink, width))...)
	}
	if len(heights) < fewestLetters {
		return 0, false
	}
	slices.Sort(heights)
	return float64(heights[len(heights)/2]) / float64(width), true
}

func inkOn(page *image.Gray, reach int, tone func(uint8) uint8) []bool {
	width, height := page.Bounds().Dx(), page.Bounds().Dy()
	shades := make([]uint8, len(page.Pix))
	for i, shade := range page.Pix {
		shades[i] = tone(shade)
	}
	brightest := func(a, b uint8) bool { return a >= b }
	darkest := func(a, b uint8) bool { return a <= b }
	paper := spread(spread(shades, width, height, reach, brightest), width, height, reach, darkest)
	ink := make([]bool, len(shades))
	for i, shade := range shades {
		ink[i] = int(paper[i])-int(shade) > inkContrast
	}
	return ink
}

func spread(shades []uint8, width, height, reach int, wins func(a, b uint8) bool) []uint8 {
	rows := make([]uint8, len(shades))
	for y := range height {
		spreadLine(shades, rows, y*width, 1, width, reach, wins)
	}
	result := make([]uint8, len(shades))
	for x := range width {
		spreadLine(rows, result, x, width, height, reach, wins)
	}
	return result
}

func spreadLine(from, to []uint8, start, step, length, reach int, wins func(a, b uint8) bool) {
	candidates := make([]int, 0, length)
	first, next := 0, 0
	for i := range length {
		for ; next < length && next <= i+reach; next++ {
			for len(candidates) > first && wins(from[start+next*step], from[start+candidates[len(candidates)-1]*step]) {
				candidates = candidates[:len(candidates)-1]
			}
			candidates = append(candidates, next)
		}
		for candidates[first] < i-reach {
			first++
		}
		to[start+i*step] = from[start+candidates[first]*step]
	}
}

func shapes(ink []bool, width int) []image.Rectangle {
	var found []image.Rectangle
	visited := make([]bool, len(ink))
	var waiting []int
	for start := range ink {
		if !ink[start] || visited[start] {
			continue
		}
		visited[start] = true
		waiting = append(waiting[:0], start)
		var bounds image.Rectangle
		pixels := 0
		for len(waiting) > 0 {
			at := waiting[len(waiting)-1]
			waiting = waiting[:len(waiting)-1]
			x, y := at%width, at/width
			pixels++
			bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			for ny := max(0, y-1); ny <= min(len(ink)/width-1, y+1); ny++ {
				for nx := max(0, x-1); nx <= min(width-1, x+1); nx++ {
					if near := ny*width + nx; ink[near] && !visited[near] {
						visited[near] = true
						waiting = append(waiting, near)
					}
				}
			}
		}
		if couldBeLetter(bounds, pixels, width) {
			found = append(found, bounds)
		}
	}
	return found
}

func couldBeLetter(shape image.Rectangle, pixels, width int) bool {
	solid := float64(pixels) >= solidShape*float64(shape.Dx()*shape.Dy())
	return !solid && shape.Dy() >= shortestLetter && shape.Dy() <= width/tallestLetter && shape.Dx() <= shape.Dy()*widestLetter
}

func letterHeights(shapes []image.Rectangle) []int {
	slices.SortFunc(shapes, func(a, b image.Rectangle) int { return a.Min.X - b.Min.X })
	neighbours := make([]int, len(shapes))
	for i, left := range shapes {
		for j := i + 1; j < len(shapes); j++ {
			right := shapes[j]
			if right.Min.X > left.Max.X+left.Dy()*letterGap {
				break
			}
			if sameLine(left, right) {
				neighbours[i]++
				neighbours[j]++
			}
		}
	}
	var heights []int
	for i, shape := range shapes {
		if neighbours[i] >= letterNeighbours {
			heights = append(heights, shape.Dy())
		}
	}
	return heights
}

func sameLine(a, b image.Rectangle) bool {
	small, large := min(a.Dy(), b.Dy()), max(a.Dy(), b.Dy())
	drop := a.Max.Y - b.Max.Y
	return large <= small*2 && max(drop, -drop)*3 <= large
}
