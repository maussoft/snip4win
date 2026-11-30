package snip

import (
	"image"
	"image/color"
	"math"
	"sort"
)

// A line is drawn through how much of every pixel it covers, from 0 to
// 255. A pixel that two parts of a line cover is covered once, by the most
// of the two, so a highlighter does not get darker where it crosses itself
// or where one part of it follows the other.

// distance returns how far a pixel is from the part of a line between two
// points.
func distance(x, y int, a, b image.Point) float64 {
	px, py := float64(x-a.X), float64(y-a.Y)
	dx, dy := float64(b.X-a.X), float64(b.Y-a.Y)
	if length := dx*dx + dy*dy; length > 0 {
		t := math.Max(0, math.Min(1, (px*dx+py*dy)/length))
		px, py = px-t*dx, py-t*dy
	}
	return math.Hypot(px, py)
}

// segmentCover raises the cover of the pixels that the part of a line
// between two points is on, for a line of a width with a round tip. It
// returns the rectangle of those pixels, in bounds.
func segmentCover(cover []uint8, bounds image.Rectangle, a, b image.Point, width int) image.Rectangle {
	radius := float64(width) / 2
	reach := int(radius) + 2
	r := image.Rect(min(a.X, b.X)-reach, min(a.Y, b.Y)-reach, max(a.X, b.X)+reach+1, max(a.Y, b.Y)+reach+1).Intersect(bounds)
	w := bounds.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := cover[(y-bounds.Min.Y)*w:]
		for x := r.Min.X; x < r.Max.X; x++ {
			v := radius + 0.5 - distance(x, y, a, b)
			if v <= 0 {
				continue
			}
			c := uint8(255)
			if v < 1 {
				c = uint8(v*255 + 0.5)
			}
			if i := x - bounds.Min.X; c > row[i] {
				row[i] = c
			}
		}
	}
	return r
}

// lineCover raises the cover of the pixels that a line is on and returns
// the rectangle of them.
func lineCover(cover []uint8, bounds image.Rectangle, m Mark) image.Rectangle {
	var all image.Rectangle
	for i, a := range m.Points {
		b := a
		if i+1 < len(m.Points) {
			b = m.Points[i+1]
		} else if i > 0 {
			break // the last point ends the part before it
		}
		all = all.Union(segmentCover(cover, bounds, a, b, m.Width))
	}
	return all
}

func clearCover(cover []uint8, bounds, r image.Rectangle) {
	w := bounds.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		clear(cover[(y-bounds.Min.Y)*w+r.Min.X-bounds.Min.X : (y-bounds.Min.Y)*w+r.Max.X-bounds.Min.X])
	}
}

// paint writes the pixels of a rectangle of dst: those of src with the
// line of a mark over them, as far as it covers them. A pen puts its
// colour over what is there. A highlighter takes away what its colour
// does not have, as a marker on paper does: white becomes the colour and
// black stays black.
func paint(dst, src *image.RGBA, cover []uint8, r image.Rectangle, m Mark) {
	r = r.Intersect(src.Rect)
	w := src.Rect.Dx()
	ink := [3]int{int(m.Color.R), int(m.Color.G), int(m.Color.B)}
	for y := r.Min.Y; y < r.Max.Y; y++ {
		from := src.Pix[src.PixOffset(r.Min.X, y):src.PixOffset(r.Max.X, y)]
		to := dst.Pix[dst.PixOffset(r.Min.X, y):dst.PixOffset(r.Max.X, y)]
		row := cover[(y-src.Rect.Min.Y)*w+r.Min.X-src.Rect.Min.X:]
		for x := 0; x < r.Dx(); x++ {
			a := int(row[x])
			for k := 0; k < 3; k++ {
				was := int(from[x*4+k])
				will := ink[k]
				if m.Kind == Highlighter {
					will = was * ink[k] / 255
				}
				to[x*4+k] = uint8(was + (will-was)*a/255)
			}
			to[x*4+3] = 0xFF
		}
	}
}

// Crop returns a part of a picture as a picture of its own, or nil when
// nothing of the rectangle is on the picture.
func Crop(img *image.RGBA, r image.Rectangle) *image.RGBA {
	r = r.Canon().Intersect(img.Rect)
	if r.Empty() {
		return nil
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for y := 0; y < r.Dy(); y++ {
		copy(out.Pix[y*out.Stride:(y+1)*out.Stride], img.Pix[img.PixOffset(r.Min.X, r.Min.Y+y):])
	}
	return out
}

// Frame draws a line of a width along the edges of a picture, inside it.
func Frame(img *image.RGBA, c color.RGBA, width int) {
	r := img.Rect
	width = min(width, r.Dx()/2, r.Dy()/2)
	for _, band := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+width),
		image.Rect(r.Min.X, r.Max.Y-width, r.Max.X, r.Max.Y),
		image.Rect(r.Min.X, r.Min.Y, r.Min.X+width, r.Max.Y),
		image.Rect(r.Max.X-width, r.Min.Y, r.Max.X, r.Max.Y),
	} {
		for y := band.Min.Y; y < band.Max.Y; y++ {
			row := img.Pix[img.PixOffset(band.Min.X, y):img.PixOffset(band.Max.X, y)]
			for i := 0; i+3 < len(row); i += 4 {
				row[i], row[i+1], row[i+2], row[i+3] = c.R, c.G, c.B, 0xFF
			}
		}
	}
}

// Trace draws a line of a width along points on a picture, and back from
// the last point to the first.
func Trace(img *image.RGBA, pts []image.Point, c color.RGBA, width int) {
	if len(pts) == 0 || width < 1 {
		return
	}
	m := Mark{Kind: Pen, Color: c, Width: width, Points: append(pts[:len(pts):len(pts)], pts[0])}
	cover := make([]uint8, img.Rect.Dx()*img.Rect.Dy())
	paint(img, img, cover, lineCover(cover, img.Rect, m), m)
}

// Lasso cuts out of a picture what is inside a line that was drawn around
// it. The line goes back from its last point to its first. It returns the
// part of the picture that the line is on, white outside the line, and
// the points of the line on that picture. It returns nil when the line is
// around nothing.
func Lasso(img *image.RGBA, pts []image.Point) (*image.RGBA, []image.Point) {
	if len(pts) < 3 {
		return nil, nil
	}
	var box image.Rectangle
	for i, p := range pts {
		dot := image.Rect(p.X, p.Y, p.X+1, p.Y+1)
		if i == 0 {
			box = dot
		} else {
			box = box.Union(dot)
		}
	}
	box = box.Intersect(img.Rect)
	if box.Dx() < 2 || box.Dy() < 2 {
		return nil, nil
	}
	w, h := box.Dx(), box.Dy()
	moved := make([]image.Point, len(pts))
	for i, p := range pts {
		moved[i] = p.Sub(box.Min)
	}
	bounds := image.Rect(0, 0, w, h)

	// The line itself is inside.
	inside := make([]uint8, w*h)
	closed := Mark{Kind: Pen, Width: 1, Points: append(moved[:len(moved):len(moved)], moved[0])}
	lineCover(inside, bounds, closed)
	for i, v := range inside {
		if v < 128 {
			inside[i] = 0
		}
	}
	// And so is what it goes around, however often: for every row of
	// pixels, where the line crosses it and in which direction.
	type crossing struct {
		x    float64
		turn int
	}
	var row []crossing
	for y := 0; y < h; y++ {
		row = row[:0]
		for i, a := range moved {
			b := moved[(i+1)%len(moved)]
			if a.Y == b.Y {
				continue
			}
			turn := 1
			if a.Y > b.Y {
				a, b, turn = b, a, -1
			}
			if y < a.Y || y >= b.Y {
				continue
			}
			x := float64(a.X) + float64(y-a.Y)*float64(b.X-a.X)/float64(b.Y-a.Y)
			row = append(row, crossing{x, turn})
		}
		sort.Slice(row, func(i, j int) bool { return row[i].x < row[j].x })
		turns := 0
		for i := 0; i+1 < len(row); i++ {
			turns += row[i].turn
			if turns == 0 {
				continue
			}
			from := max(int(math.Ceil(row[i].x)), 0)
			to := min(int(math.Ceil(row[i+1].x)), w)
			for x := from; x < to; x++ {
				inside[y*w+x] = 255
			}
		}
	}

	out := image.NewRGBA(bounds)
	for y := 0; y < h; y++ {
		src := img.Pix[img.PixOffset(box.Min.X, box.Min.Y+y):]
		dst := out.Pix[y*out.Stride : (y+1)*out.Stride]
		for x := 0; x < w; x++ {
			if inside[y*w+x] != 0 {
				copy(dst[x*4:x*4+4], src[x*4:x*4+4])
				dst[x*4+3] = 0xFF
			} else {
				dst[x*4], dst[x*4+1], dst[x*4+2], dst[x*4+3] = 0xFF, 0xFF, 0xFF, 0xFF
			}
		}
	}
	return out, moved
}
