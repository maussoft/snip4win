//go:build windows

package ui

import (
	"image"
	"math"

	"github.com/mevdschee/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/win"
)

// With --demo snip4win opens with a snip that is made up, to make a
// screenshot of snip4win without snipping anything that is real. The snip
// is drawn here: a window of a program that does not exist, with an
// invoice in it, and on it a line of the highlighter, a box that blacks
// out and a line of the red pen.

// The size of the snip of the demo, at 96 dots per inch.
const demoW, demoH = 528, 300

// Colours, as Windows counts them: blue first.
const (
	demoText   = 0x00202020
	demoGrey   = 0x00707070
	demoLine   = 0x00C8C8C8
	demoFace   = 0x00F3F3F3
	demoWhite  = 0x00FFFFFF
	demoAccent = 0x00C06700
)

// demoScene draws the snip of the demo. Places and sizes are in pixels at
// 96 dots per inch.
type demoScene struct {
	hdc uintptr
	app *App
}

func (d *demoScene) rect(x, y, w, h int) win.RECT {
	return win.RECT{Left: d.app.px(x), Top: d.app.px(y), Right: d.app.px(x + w), Bottom: d.app.px(y + h)}
}

func (d *demoScene) fill(x, y, w, h int, color uint32) {
	rc := d.rect(x, y, w, h)
	fillRect(d.hdc, &rc, color)
}

// box is a rectangle of a colour with a line around it.
func (d *demoScene) box(x, y, w, h int, line, color uint32) {
	d.fill(x, y, w, h, line)
	rc := d.rect(x, y, w, h)
	rc.Left, rc.Top, rc.Right, rc.Bottom = rc.Left+1, rc.Top+1, rc.Right-1, rc.Bottom-1
	fillRect(d.hdc, &rc, color)
}

func (d *demoScene) text(s string, x, y, w, h int, color uint32, flags uintptr) {
	rc := d.rect(x, y, w, h)
	procSetTextColor.Call(d.hdc, uintptr(color))
	drawText(d.hdc, s, &rc, flags|dtSingleLine|dtVCenter|dtNoPrefix)
}

// demo makes the snip of the demo the snip of the window.
func (a *App) demo() {
	p := newPicture(int(a.px(demoW)), int(a.px(demoH)))
	if p == nil {
		return
	}
	d := &demoScene{hdc: p.dc, app: a}
	old, _, _ := procSelectObject.Call(d.hdc, a.font)
	procSetBkMode.Call(d.hdc, 1) // TRANSPARENT

	// The window, with its title bar.
	d.box(0, 0, demoW, demoH, demoGrey, demoWhite)
	d.fill(1, 1, demoW-2, 32, demoFace)
	d.fill(1, 33, demoW-2, 1, demoLine)
	d.fill(12, 10, 14, 14, demoAccent)
	d.text("Invoice 2026-041 - Books", 36, 1, 300, 32, demoText, 0)
	d.text("–      □      ×", demoW-112, 1, 100, 32, demoGrey, dtRight)

	// The invoice.
	rows := []struct{ name, value string }{
		{"Customer", "Example Tools B.V."},
		{"Date", "30 November 2026"},
		{"Description", "Twelve hours of work on the web shop"},
		{"Account", "NL00 BANK 0123 4567 89"},
		{"Total", "€ 1,250.00"},
	}
	for i, row := range rows {
		y := 56 + i*34
		d.text(row.name, 28, y, 110, 24, demoGrey, 0)
		d.text(row.value, 140, y, 340, 24, demoText, 0)
		d.fill(28, y+28, demoW-56, 1, demoFace)
	}
	d.box(demoW-212, demoH-52, 88, 30, demoLine, demoFace)
	d.text("Print", demoW-212, demoH-52, 88, 30, demoText, dtCenter)
	d.box(demoW-116, demoH-52, 88, 30, demoAccent, demoAccent)
	d.text("Send", demoW-116, demoH-52, 88, 30, demoWhite, dtCenter)

	procSelectObject.Call(d.hdc, old)
	img := p.image()
	p.free()
	a.setSnip(img)

	// What is drawn on it.
	k := func(v int) int { return int(a.px(v)) }
	a.snip.Add(snip.Mark{Kind: snip.Highlighter, Color: a.highlightColor(), Width: a.highlightWidth(),
		Points: []image.Point{{X: k(138), Y: k(204)}, {X: k(222), Y: k(204)}}})
	a.snip.Add(snip.Mark{Kind: snip.Box, Rect: image.Rect(k(136), k(160), k(318), k(182))})
	// A line around the Send button, as a hand draws it: not quite round
	// and a little past where it began.
	var around []image.Point
	for i := 0; i <= 44; i++ {
		t := float64(i) / 40 * 2 * math.Pi
		rx, ry := 58+3*math.Sin(3*t), 25+2*math.Cos(2*t)
		around = append(around, image.Pt(k(demoW-72)+int(float64(k(1))*rx*math.Cos(t-2.4)), k(demoH-37)+int(float64(k(1))*ry*math.Sin(t-2.4))))
	}
	a.snip.Add(snip.Mark{Kind: snip.Pen, Color: penColors["red"], Width: a.penWidth(), Points: around})
	a.dirty = false // nothing to save: it is made up
	a.redraw()
}
