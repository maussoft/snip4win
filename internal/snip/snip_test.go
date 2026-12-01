package snip

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"slices"
	"testing"
)

var (
	red    = color.RGBA{0xE0, 0x20, 0x20, 0xFF}
	yellow = color.RGBA{0xFF, 0xFF, 0x00, 0xFF}
	white  = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	black  = color.RGBA{0x00, 0x00, 0x00, 0xFF}
)

// picture makes a picture of one colour.
func picture(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func at(img *image.RGBA, x, y int) color.RGBA { return img.RGBAAt(x, y) }

func same(a, b *image.RGBA) bool { return a.Rect == b.Rect && bytes.Equal(a.Pix, b.Pix) }

func TestPenCoversWhatIsUnderIt(t *testing.T) {
	s := New(picture(40, 20, white))
	if !s.Add(Mark{Kind: Pen, Color: red, Width: 4, Points: []image.Point{{5, 10}, {35, 10}}}) {
		t.Fatal("the line was not drawn")
	}
	img := s.Image()
	if got := at(img, 20, 10); got != red {
		t.Errorf("on the line: %v, want %v", got, red)
	}
	if got := at(img, 20, 11); got != red {
		t.Errorf("in the line: %v, want %v", got, red)
	}
	if got := at(img, 20, 15); got != white {
		t.Errorf("next to the line: %v, want white", got)
	}
	if got := at(img, 2, 10); got != white { // before the round end of the line
		t.Errorf("before the line: %v, want white", got)
	}
	if got := at(s.base, 20, 10); got != white {
		t.Errorf("the picture itself changed: %v", got)
	}
}

func TestHighlighterKeepsWhatIsDark(t *testing.T) {
	base := picture(40, 20, white)
	for x := 10; x < 14; x++ { // a black letter, say
		base.SetRGBA(x, 10, black)
	}
	s := New(base)
	s.Add(Mark{Kind: Highlighter, Color: yellow, Width: 12, Points: []image.Point{{5, 10}, {35, 10}}})
	img := s.Image()
	if got := at(img, 25, 10); got != yellow {
		t.Errorf("white under the highlighter: %v, want yellow", got)
	}
	if got := at(img, 12, 10); got != black {
		t.Errorf("black under the highlighter: %v, want black", got)
	}
}

// A highlighter that goes over itself is no darker there: every pixel is
// coloured once.
func TestLineOverItselfIsDrawnOnce(t *testing.T) {
	grey := color.RGBA{0x80, 0x80, 0x80, 0xFF}
	ink := color.RGBA{0xFF, 0x80, 0x00, 0xFF}
	once := New(picture(60, 30, grey))
	once.Add(Mark{Kind: Highlighter, Color: ink, Width: 10, Points: []image.Point{{10, 15}, {50, 15}}})
	twice := New(picture(60, 30, grey))
	twice.Add(Mark{Kind: Highlighter, Color: ink, Width: 10, Points: []image.Point{{10, 15}, {50, 15}, {10, 15}, {50, 15}}})
	if !same(once.Image(), twice.Image()) {
		t.Error("a line that goes over itself differs from the line")
	}
}

// What is drawn with the mouse, point by point, is what the snip shows
// when it draws the same line at once.
func TestStrokeIsTheLineItBecomes(t *testing.T) {
	pts := []image.Point{{4, 4}, {20, 9}, {21, 30}, {8, 22}, {40, 5}, {40, 5}, {70, 38}}
	for _, kind := range []Kind{Pen, Highlighter} {
		base := picture(64, 40, color.RGBA{0xC0, 0xD0, 0xE0, 0xFF})
		s := New(base)
		s.Add(Mark{Kind: Pen, Color: red, Width: 3, Points: []image.Point{{0, 0}, {63, 39}}})
		st := s.Begin(kind, yellow, 9, pts[0])
		var changed image.Rectangle
		for _, p := range pts[1:] {
			changed = changed.Union(st.To(p))
		}
		if changed.Empty() || !changed.In(s.Bounds()) {
			t.Errorf("kind %d: changed %v", kind, changed)
		}
		live := clone(st.Image())
		st.End()
		if len(s.Marks()) != 2 {
			t.Fatalf("kind %d: %d marks, want 2", kind, len(s.Marks()))
		}
		if !same(live, s.Image()) {
			t.Errorf("kind %d: the snip differs from what was drawn", kind)
		}
		s.flat = nil // draw it again, from the marks
		if !same(live, s.Image()) {
			t.Errorf("kind %d: the snip drawn again differs from what was drawn", kind)
		}
	}
}

// A line that is kept level stays at the height that it was at, wherever
// the mouse goes, and is free again after that.
func TestLevelStrokeGoesLeftAndRightOnly(t *testing.T) {
	s := New(picture(64, 40, white))
	st := s.Begin(Highlighter, yellow, 9, image.Pt(4, 4))
	st.To(image.Pt(10, 20))
	if changed := st.Level(image.Pt(50, 33)); changed.Empty() || changed.Max.Y > 20+9 {
		t.Errorf("changed %v, want a part at the height of the line", changed)
	}
	st.Level(image.Pt(30, 2))
	if changed := st.Level(image.Pt(30, 38)); !changed.Empty() {
		t.Errorf("changed %v for a move up and down only, want nothing", changed)
	}
	st.To(image.Pt(34, 30))
	st.End()
	want := []image.Point{{4, 4}, {10, 20}, {50, 20}, {30, 20}, {34, 30}}
	if got := s.Marks()[0].Points; !slices.Equal(got, want) {
		t.Errorf("points %v, want %v", got, want)
	}
}

func TestBoxBlacksOut(t *testing.T) {
	s := New(picture(30, 30, white))
	if s.Add(Mark{Kind: Box, Rect: image.Rect(40, 40, 50, 50)}) {
		t.Error("a box next to the snip was drawn")
	}
	if !s.Add(Mark{Kind: Box, Rect: image.Rect(25, 20, 10, 5)}) { // from the right to the left
		t.Fatal("the box was not drawn")
	}
	s.Add(Mark{Kind: Box, Rect: image.Rect(20, 20, 99, 99)})
	if got := s.Marks()[1].Rect; got != image.Rect(20, 20, 30, 30) {
		t.Errorf("box over the edge: %v", got)
	}
	img := s.Image()
	for _, p := range []image.Point{{10, 5}, {24, 19}, {29, 29}} {
		if got := at(img, p.X, p.Y); got != black {
			t.Errorf("in a box at %v: %v", p, got)
		}
	}
	for _, p := range []image.Point{{9, 5}, {25, 19}, {10, 4}, {19, 20}} {
		if got := at(img, p.X, p.Y); got != white {
			t.Errorf("next to a box at %v: %v", p, got)
		}
	}
	// What is under a box is in no file.
	for _, format := range []string{FormatPNG, FormatJPEG} {
		data, err := Encode(img, format)
		if err != nil {
			t.Fatal(err)
		}
		back, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if r, g, b, _ := back.At(15, 10).RGBA(); r>>8 > 8 || g>>8 > 8 || b>>8 > 8 {
			t.Errorf("%s: under the box is %d %d %d", format, r>>8, g>>8, b>>8)
		}
	}
}

func TestEraseUndoRedo(t *testing.T) {
	s := New(picture(50, 50, white))
	clean := clone(s.Image())
	s.Add(Mark{Kind: Pen, Color: red, Width: 2, Points: []image.Point{{5, 5}, {45, 5}}})
	one := clone(s.Image())
	s.Add(Mark{Kind: Box, Rect: image.Rect(10, 20, 30, 40)})
	two := clone(s.Image())

	if s.Erase(image.Pt(40, 40), 2) {
		t.Error("erased where nothing is")
	}
	if s.MarkAt(image.Pt(20, 7), 2) != 0 || s.MarkAt(image.Pt(20, 30), 0) != 1 {
		t.Error("the marks are not found where they are")
	}
	if !s.Erase(image.Pt(20, 6), 2) { // the line, from a pixel next to it
		t.Fatal("the line was not erased")
	}
	if len(s.Marks()) != 1 || s.Marks()[0].Kind != Box {
		t.Fatalf("marks after erasing: %v", s.Marks())
	}
	if got := at(s.Image(), 20, 5); got != white {
		t.Errorf("where the line was: %v", got)
	}

	steps := []*image.RGBA{two, one, clean}
	for i, want := range steps {
		if !s.Undo() {
			t.Fatalf("undo %d: nothing to undo", i)
		}
		if !same(s.Image(), want) {
			t.Errorf("undo %d: not as it was", i)
		}
	}
	if s.Undo() || s.CanUndo() {
		t.Error("more to undo than was done")
	}
	for i, want := range []*image.RGBA{one, two} {
		if !s.Redo() || !same(s.Image(), want) {
			t.Errorf("redo %d: not as it was", i)
		}
	}
	// Something new ends what can be done again.
	s.Add(Mark{Kind: Box, Rect: image.Rect(0, 0, 5, 5)})
	if s.CanRedo() || s.Redo() {
		t.Error("redo after a new mark")
	}
}

// A snip that is cropped is the part of what it was, with the marks where
// they were on the picture, and Undo brings back what was cut off.
func TestCropUndoRedo(t *testing.T) {
	img := picture(50, 40, white)
	img.SetRGBA(22, 12, red)
	s := New(img)
	s.Add(Mark{Kind: Highlighter, Color: yellow, Width: 6, Points: []image.Point{{5, 20}, {45, 20}}}) // through the part
	s.Add(Mark{Kind: Box, Rect: image.Rect(30, 25, 48, 38)})                                          // half on it
	s.Add(Mark{Kind: Pen, Color: red, Width: 2, Points: []image.Point{{2, 2}, {10, 4}}})              // not on it
	whole := clone(s.Image())

	if s.Crop(image.Rect(60, 60, 70, 70)) || s.Crop(s.Bounds()) || s.Crop(image.Rect(-5, -5, 99, 99)) {
		t.Error("cropped to nothing, or to all of it")
	}
	part := image.Rect(20, 10, 40, 30)
	if !s.Crop(image.Rect(40, 30, 20, 10)) { // from the right bottom to the left top
		t.Fatal("the snip was not cropped")
	}
	if s.Bounds() != image.Rect(0, 0, 20, 20) {
		t.Fatalf("the size after cropping: %v", s.Bounds())
	}
	cropped := clone(s.Image())
	if !same(cropped, Crop(whole, part)) {
		t.Error("the cropped snip is not that part of the snip")
	}
	if got := at(cropped, 2, 2); got != red {
		t.Errorf("the pixel moved: %v", got)
	}
	if len(s.Marks()) != 2 {
		t.Errorf("marks after cropping: %v", s.Marks())
	}
	// The marks are found, and drawn, at their new places.
	if s.MarkAt(image.Pt(5, 10), 0) != 0 || s.MarkAt(image.Pt(15, 18), 0) != 1 {
		t.Error("the marks are not found where they are")
	}
	s.Add(Mark{Kind: Box, Rect: image.Rect(0, 0, 4, 4)})
	if got := at(s.Image(), 2, 2); got != black {
		t.Errorf("under a box on the cropped snip: %v", got)
	}

	s.Undo()
	if !s.Undo() || s.Bounds() != whole.Rect || !same(s.Image(), whole) || len(s.Marks()) != 3 {
		t.Error("undo: not as it was")
	}
	if !s.Redo() || !same(s.Image(), cropped) {
		t.Error("redo: not as it was")
	}
}

func TestCropAndFrame(t *testing.T) {
	img := picture(20, 10, white)
	img.SetRGBA(7, 4, red)
	part := Crop(img, image.Rect(12, 9, 5, 2)) // from the right bottom to the left top
	if part == nil || part.Rect != image.Rect(0, 0, 7, 7) {
		t.Fatalf("crop: %v", part)
	}
	if got := at(part, 2, 2); got != red {
		t.Errorf("crop moved the pixel: %v", got)
	}
	if Crop(img, image.Rect(30, 30, 40, 40)) != nil {
		t.Error("crop of nothing is something")
	}
	if got := Crop(img, image.Rect(15, 5, 99, 99)).Rect; got != image.Rect(0, 0, 5, 5) {
		t.Errorf("crop over the edge: %v", got)
	}
	Frame(part, black, 2)
	for _, p := range []image.Point{{0, 0}, {1, 3}, {6, 6}, {3, 5}, {5, 3}} {
		if got := at(part, p.X, p.Y); got != black {
			t.Errorf("frame at %v: %v", p, got)
		}
	}
	if got := at(part, 2, 2); got != red {
		t.Errorf("inside the frame: %v", got)
	}
}

func TestLasso(t *testing.T) {
	blue := color.RGBA{0x10, 0x20, 0xC0, 0xFF}
	img := picture(60, 60, blue)
	// A triangle, with the long side from the left bottom to the right top.
	out, pts := Lasso(img, []image.Point{{10, 10}, {50, 10}, {10, 50}})
	if out == nil || out.Rect != image.Rect(0, 0, 41, 41) {
		t.Fatalf("lasso: %v", out)
	}
	if pts[0] != image.Pt(0, 0) || pts[1] != image.Pt(40, 0) || pts[2] != image.Pt(0, 40) {
		t.Errorf("points: %v", pts)
	}
	for _, p := range []image.Point{{0, 0}, {5, 5}, {30, 5}, {5, 30}, {40, 0}, {0, 40}, {20, 20}} {
		if got := at(out, p.X, p.Y); got != blue {
			t.Errorf("inside at %v: %v", p, got)
		}
	}
	for _, p := range []image.Point{{40, 40}, {30, 30}, {22, 22}, {40, 5}} {
		if got := at(out, p.X, p.Y); got != white {
			t.Errorf("outside at %v: %v", p, got)
		}
	}
	// A line that goes around twice is around the same.
	twice, _ := Lasso(img, []image.Point{{10, 10}, {50, 10}, {10, 50}, {10, 10}, {50, 10}, {10, 50}})
	if twice == nil || !same(out, twice) {
		t.Error("twice around differs from once around")
	}
	// A line partly next to the picture.
	if over, _ := Lasso(img, []image.Point{{40, 40}, {80, 40}, {80, 80}, {40, 80}}); over == nil || over.Rect != image.Rect(0, 0, 20, 20) {
		t.Errorf("over the edge: %v", over)
	} else if got := at(over, 10, 10); got != blue {
		t.Errorf("over the edge, inside: %v", got)
	}
	for _, pts := range [][]image.Point{nil, {{1, 1}, {9, 9}}, {{5, 5}, {5, 5}, {5, 5}}, {{5, 5}, {30, 5}, {5, 5}}} {
		if out, _ := Lasso(img, pts); out != nil {
			t.Errorf("a line around nothing gave a picture: %v", pts)
		}
	}
	Trace(out, pts, red, 2)
	if got := at(out, 20, 0); got != red {
		t.Errorf("trace on the line: %v", got)
	}
	if got := at(out, 8, 8); got != blue {
		t.Errorf("trace inside the line: %v", got)
	}
}

func TestEncodeAndFormat(t *testing.T) {
	for name, want := range map[string]string{
		"Capture.png": FormatPNG, `C:\x\a.JPG`: FormatJPEG, "a.jpeg": FormatJPEG, "noext": FormatPNG, "a.gif": FormatPNG,
	} {
		if got := FormatOf(name); got != want {
			t.Errorf("FormatOf(%q) = %q, want %q", name, got, want)
		}
	}
	img := picture(16, 8, red)
	data, err := Encode(img, FormatPNG)
	if err != nil {
		t.Fatal(err)
	}
	back, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, a := back.At(3, 3).RGBA(); r>>8 != 0xE0 || g>>8 != 0x20 || b>>8 != 0x20 || a>>8 != 0xFF {
		t.Errorf("png pixel: %d %d %d %d", r>>8, g>>8, b>>8, a>>8)
	}
	data, err = Encode(img, FormatJPEG)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(data)); err != nil || cfg.Width != 16 || cfg.Height != 8 {
		t.Errorf("jpeg: %v %v", cfg, err)
	}
}

func TestDIB(t *testing.T) {
	img := picture(3, 2, white) // rows of 9 bytes, filled to 12
	img.SetRGBA(0, 0, color.RGBA{1, 2, 3, 0xFF})
	img.SetRGBA(2, 1, color.RGBA{4, 5, 6, 0xFF})
	dib := DIB(img)
	le := binary.LittleEndian
	if len(dib) != 40+2*12 || le.Uint32(dib[0:]) != 40 || le.Uint32(dib[4:]) != 3 || le.Uint32(dib[8:]) != 2 ||
		le.Uint16(dib[12:]) != 1 || le.Uint16(dib[14:]) != 24 || le.Uint32(dib[16:]) != 0 || le.Uint32(dib[20:]) != 24 {
		t.Fatalf("header: % x", dib[:40])
	}
	bottom, top := dib[40:52], dib[52:64]
	if !bytes.Equal(top[:3], []byte{3, 2, 1}) { // blue first
		t.Errorf("top left: % x", top[:3])
	}
	if !bytes.Equal(bottom[6:9], []byte{6, 5, 4}) {
		t.Errorf("bottom right: % x", bottom[6:9])
	}
	if !bytes.Equal(bottom[:3], []byte{0xFF, 0xFF, 0xFF}) || !bytes.Equal(bottom[9:], []byte{0, 0, 0}) {
		t.Errorf("bottom row: % x", bottom)
	}
}
