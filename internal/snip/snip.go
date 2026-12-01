// Package snip is the picture that snip4win cuts out of the screen and what
// is drawn on it: the lines of a pen and of a highlighter, and the boxes
// that black out a part. It has no user interface and is tested on any
// platform.
package snip

import (
	"image"
	"image/color"
	"image/draw"
)

// Kind is what a mark is.
type Kind int

const (
	Pen         Kind = iota // a line that covers what is under it
	Highlighter             // a wide line that colours what is under it
	Box                     // a rectangle that blacks out what is under it
)

// Mark is something that is drawn on a snip.
type Mark struct {
	Kind   Kind
	Color  color.RGBA      // of a line
	Width  int             // of a line, in pixels
	Points []image.Point   // of a line: where the mouse went
	Rect   image.Rectangle // of a box
}

// moved returns the mark at another place.
func (m Mark) moved(by image.Point) Mark {
	if m.Kind == Box {
		m.Rect = m.Rect.Add(by)
		return m
	}
	points := make([]image.Point, len(m.Points))
	for i, p := range m.Points {
		points[i] = p.Add(by)
	}
	m.Points = points
	return m
}

// Bounds returns the rectangle that holds all of a mark.
func (m Mark) Bounds() image.Rectangle {
	if m.Kind == Box {
		return m.Rect
	}
	var r image.Rectangle
	reach := m.Width/2 + 2
	for i, p := range m.Points {
		dot := image.Rect(p.X-reach, p.Y-reach, p.X+reach+1, p.Y+reach+1)
		if i == 0 {
			r = dot
		} else {
			r = r.Union(dot)
		}
	}
	return r
}

// Hit tells whether a point is on a mark, or no more than reach pixels
// from it.
func (m Mark) Hit(p image.Point, reach int) bool {
	if m.Kind == Box {
		return p.In(m.Rect.Inset(-reach))
	}
	limit := float64(m.Width)/2 + float64(reach)
	for i := range m.Points {
		a := m.Points[i]
		b := a
		if i+1 < len(m.Points) {
			b = m.Points[i+1]
		}
		if distance(p.X, p.Y, a, b) <= limit {
			return true
		}
	}
	return false
}

// Snip is a picture that was cut out of the screen, with the marks that
// are drawn on it. The picture stays as it was cut out, so a mark can be
// taken off again: what a file or the clipboard gets is Image, in which
// what is under a box is not there. Nor is what Crop cut off, which Undo
// brings back.
type Snip struct {
	base       *image.RGBA
	marks      []Mark
	flat       *image.RGBA // the picture with the marks, nil until asked for
	undo, redo []state
}

// state is a snip as it was or as it will be again: its picture and the
// marks on it.
type state struct {
	base  *image.RGBA
	marks []Mark
}

// New makes a snip of a picture.
func New(img *image.RGBA) *Snip {
	if img.Rect.Min != (image.Point{}) || img.Stride != img.Rect.Dx()*4 {
		fresh := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx(), img.Rect.Dy()))
		draw.Draw(fresh, fresh.Rect, img, img.Rect.Min, draw.Src)
		img = fresh
	}
	return &Snip{base: img}
}

// Bounds returns the size of the snip, from 0, 0.
func (s *Snip) Bounds() image.Rectangle { return s.base.Rect }

// Marks returns what is drawn on the snip, the first drawn first.
func (s *Snip) Marks() []Mark { return s.marks }

// set replaces the picture and the marks by others, and remembers what
// there was.
func (s *Snip) set(base *image.RGBA, marks []Mark) {
	s.undo = append(s.undo, state{s.base, s.marks})
	s.redo = nil
	s.base, s.marks, s.flat = base, marks, nil
}

// Add draws a mark on the snip. It reports whether there was anything to
// draw: a line needs a point and a box a part that is on the snip.
func (s *Snip) Add(m Mark) bool {
	if m.Kind == Box {
		m.Rect = m.Rect.Canon().Intersect(s.base.Rect)
		if m.Rect.Empty() {
			return false
		}
	} else if len(m.Points) == 0 || m.Width < 1 {
		return false
	}
	s.set(s.base, append(s.marks[:len(s.marks):len(s.marks)], m))
	return true
}

// Crop makes a part of the snip the snip. The marks stay where they are on
// the picture, and those that are not on the part are gone. It reports
// whether there was anything to cut off: the part is on the snip and is
// not all of it.
func (s *Snip) Crop(r image.Rectangle) bool {
	r = r.Canon().Intersect(s.base.Rect)
	if r.Empty() || r == s.base.Rect {
		return false
	}
	part := Crop(s.base, r)
	var marks []Mark
	for _, m := range s.marks {
		if m = m.moved(image.Point{}.Sub(r.Min)); m.Bounds().Overlaps(part.Rect) {
			marks = append(marks, m)
		}
	}
	s.set(part, marks)
	return true
}

// MarkAt returns the number of the mark at a point, or within reach
// pixels of it, and -1 for none. Of marks that are over each other it is
// the one that was drawn last.
func (s *Snip) MarkAt(p image.Point, reach int) int {
	for i := len(s.marks) - 1; i >= 0; i-- {
		if s.marks[i].Hit(p, reach) {
			return i
		}
	}
	return -1
}

// Erase takes the mark at a point off the snip. It reports whether there
// was one.
func (s *Snip) Erase(p image.Point, reach int) bool {
	i := s.MarkAt(p, reach)
	if i < 0 {
		return false
	}
	marks := make([]Mark, 0, len(s.marks)-1)
	marks = append(append(marks, s.marks[:i]...), s.marks[i+1:]...)
	s.set(s.base, marks)
	return true
}

func (s *Snip) CanUndo() bool { return len(s.undo) > 0 }
func (s *Snip) CanRedo() bool { return len(s.redo) > 0 }

// Undo takes back the last mark that was drawn or erased, or the last
// crop.
func (s *Snip) Undo() bool {
	if len(s.undo) == 0 {
		return false
	}
	was := s.undo[len(s.undo)-1]
	s.redo = append(s.redo, state{s.base, s.marks})
	s.base, s.marks, s.undo, s.flat = was.base, was.marks, s.undo[:len(s.undo)-1], nil
	return true
}

// Redo does again what Undo took back.
func (s *Snip) Redo() bool {
	if len(s.redo) == 0 {
		return false
	}
	will := s.redo[len(s.redo)-1]
	s.undo = append(s.undo, state{s.base, s.marks})
	s.base, s.marks, s.redo, s.flat = will.base, will.marks, s.redo[:len(s.redo)-1], nil
	return true
}

// Image returns the snip as it is shown, saved and copied: the picture
// with the marks on it. It is kept until the marks change, and is not to
// be changed by who asks for it.
func (s *Snip) Image() *image.RGBA {
	if s.flat == nil {
		flat := clone(s.base)
		var cover []uint8
		for _, m := range s.marks {
			if m.Kind == Box {
				draw.Draw(flat, m.Rect, image.Black, image.Point{}, draw.Src)
				continue
			}
			if cover == nil {
				cover = make([]uint8, flat.Rect.Dx()*flat.Rect.Dy())
			}
			r := lineCover(cover, flat.Rect, m)
			paint(flat, flat, cover, r, m)
			clearCover(cover, flat.Rect, r)
		}
		s.flat = flat
	}
	return s.flat
}

func clone(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(img.Rect)
	copy(out.Pix, img.Pix)
	return out
}

// Stroke is a line while it is being drawn with the mouse. The snip gets
// it when it ends.
type Stroke struct {
	snip  *Snip
	mark  Mark
	img   *image.RGBA // the snip with the line as far as it is
	cover []uint8     // how much of every pixel the line covers
}

// Begin starts a line of a pen or a highlighter at a point.
func (s *Snip) Begin(kind Kind, c color.RGBA, width int, at image.Point) *Stroke {
	flat := s.Image()
	st := &Stroke{snip: s, mark: Mark{Kind: kind, Color: c, Width: max(width, 1)},
		img: clone(flat), cover: make([]uint8, flat.Rect.Dx()*flat.Rect.Dy())}
	st.mark.Points = []image.Point{at}
	st.segment(at, at)
	return st
}

// segment draws a part of the line and returns the rectangle that changed.
func (st *Stroke) segment(a, b image.Point) image.Rectangle {
	flat := st.snip.Image()
	r := segmentCover(st.cover, flat.Rect, a, b, st.mark.Width)
	paint(st.img, flat, st.cover, r, st.mark)
	return r
}

// To takes the line on to a point. It returns the part of the picture
// that changed.
func (st *Stroke) To(p image.Point) image.Rectangle {
	last := st.mark.Points[len(st.mark.Points)-1]
	if p == last {
		return image.Rectangle{}
	}
	st.mark.Points = append(st.mark.Points, p)
	return st.segment(last, p)
}

// Level takes the line on to a point as To does, but no higher and no
// lower than it is: the line goes left or right only, as it does under a
// line of text.
func (st *Stroke) Level(p image.Point) image.Rectangle {
	p.Y = st.mark.Points[len(st.mark.Points)-1].Y
	return st.To(p)
}

// Image returns the snip with the line as far as it is.
func (st *Stroke) Image() *image.RGBA { return st.img }

// Bounds returns the part of the picture that the line is on.
func (st *Stroke) Bounds() image.Rectangle {
	return st.mark.Bounds().Intersect(st.img.Rect)
}

// End draws the line on the snip.
func (st *Stroke) End() {
	if st.snip.Add(st.mark) {
		st.snip.flat = st.img // which is what the snip looks like now
	}
}
