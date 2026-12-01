//go:build windows

package ui

// The part of the window under the toolbar: the snip at its real size,
// with scroll bars when it does not fit, or the instruction text before
// there is a snip. The pen, the highlighter, the eraser, the boxes that
// black out and the box that the snip is cropped to are worked with the
// mouse here.

import (
	"image"

	"github.com/mevdschee/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	instruction = "Select the snip mode using the Mode button or click the New button."

	wmMouseWheel  = co.WM(0x020A)
	wmMouseHWheel = co.WM(0x020E)

	// boxLine is the colour of the line around a box that is being drawn:
	// black on a dark snip would not be seen. It is #0078D7.
	boxLine = 0x00D77800

	// paleBlend makes what is drawn paler: two fifths of the way to the
	// white that is blended over it, as the screens are while a snip is
	// marked. It is a BLENDFUNCTION.
	paleBlend = 0x00660000
)

// Canvas is the window with the snip.
type Canvas struct {
	app *App
	ctl *ui.Control

	pic    *picture // the snip as it is shown, nil before there is one
	sx, sy int32    // how far it is scrolled
	sizing bool     // the scroll bars are being set

	stroke         *snip.Stroke // the line that is being drawn
	erasing        bool         // the eraser is held down
	boxing         bool         // a box is being drawn
	cropping       bool         // and it is the box that the snip is cropped to
	boxFrom, boxTo image.Point  // its corners, on the snip

	white *picture // a white pixel, to make what is cut off paler

	// The right button gave up what the left one was doing, and opens no
	// menu when it comes up.
	noMenu bool
}

func newCanvas(parent ui.Parent, app *App) *Canvas {
	c := &Canvas{app: app}
	c.ctl = ui.NewControl(parent, ui.OptsControl().
		ClassName("snip4win.canvas").
		ClassBrush(win.HBRUSH(0)).
		Style(co.WS_CHILD|co.WS_VISIBLE|co.WS_CLIPSIBLINGS|co.WS_HSCROLL|co.WS_VSCROLL).
		ExStyle(co.WS_EX_LEFT).
		Position(0, 40).Size(400, 60))
	c.events()
	return c
}

func (c *Canvas) Hwnd() win.HWND { return c.ctl.Hwnd() }

// margin is the room around the snip, with the line around it.
func (c *Canvas) margin() int32 { return c.app.px(10) }

// Size is the room that the snip asks for, with what is around it.
func (c *Canvas) Size() (int32, int32) {
	if c.pic == nil {
		return 0, 0
	}
	return int32(c.pic.w) + 2*c.margin(), int32(c.pic.h) + 2*c.margin()
}

// origin is where the left top of the snip is in the window.
func (c *Canvas) origin() win.POINT {
	return win.POINT{X: c.margin() - c.sx, Y: c.margin() - c.sy}
}

// snipRect is where the snip is in the window.
func (c *Canvas) snipRect() win.RECT {
	if c.pic == nil {
		return win.RECT{}
	}
	o := c.origin()
	return win.RECT{Left: o.X, Top: o.Y, Right: o.X + int32(c.pic.w), Bottom: o.Y + int32(c.pic.h)}
}

// Show shows another snip, or none with nil.
func (c *Canvas) Show(img *image.RGBA) {
	c.drop()
	c.pic.free()
	c.pic, c.sx, c.sy = pictureOf(img), 0, 0
	c.updateScroll()
	invalidate(c.Hwnd())
}

// Refresh shows the snip as it is now. It reports whether the snip has
// another size than it had, as it has when it is cropped.
func (c *Canvas) Refresh(img *image.RGBA) bool {
	if c.pic == nil {
		return false
	}
	if img.Rect.Dx() != c.pic.w || img.Rect.Dy() != c.pic.h {
		c.Show(img)
		return true
	}
	c.pic.set(img, img.Rect)
	invalidateRect(c.Hwnd(), c.snipRect())
	return false
}

// update shows a part of the snip as it is now.
func (c *Canvas) update(img *image.RGBA, r image.Rectangle) {
	if c.pic == nil || r.Empty() {
		return
	}
	c.pic.set(img, r)
	o := c.origin()
	invalidateRect(c.Hwnd(), win.RECT{Left: o.X + int32(r.Min.X), Top: o.Y + int32(r.Min.Y),
		Right: o.X + int32(r.Max.X), Bottom: o.Y + int32(r.Max.Y)})
}

// drop gives up what is being drawn with the mouse.
func (c *Canvas) drop() {
	busy := c.stroke != nil || c.boxing || c.erasing
	c.stroke, c.boxing, c.erasing = nil, false, false
	if busy {
		procReleaseCapture.Call()
	}
}

// ---- scrolling ----

// room returns how much of the snip shows, from the size of the window
// with its scroll bars. A bar that is needed takes room from the other
// direction, which can make the other bar needed too.
func (c *Canvas) room() (int32, int32) {
	wr, _ := c.Hwnd().GetWindowRect()
	w, h := wr.Right-wr.Left, wr.Bottom-wr.Top
	cw, ch := c.Size()
	barW, barH := metric(2, c.app.dpi), metric(3, c.app.dpi) // SM_CXVSCROLL, SM_CYHSCROLL
	across, down := cw > w, ch > h
	if across && !down {
		down = ch > h-barH
	} else if down && !across {
		across = cw > w-barW
	}
	if down {
		w -= barW
	}
	if across {
		h -= barH
	}
	return max(w, 1), max(h, 1)
}

// updateScroll sets the scroll bars to the size of the snip and of the
// window. A bar is there when the snip does not fit.
func (c *Canvas) updateScroll() {
	h := c.Hwnd()
	if h == 0 || c.sizing {
		return
	}
	c.sizing = true // a bar that comes or goes changes the size of the window
	defer func() { c.sizing = false }()
	cw, ch := c.Size()
	w, hgt := c.room()
	c.sx = c.setBar(co.SBB_HORZ, cw, w, c.sx)
	c.sy = c.setBar(co.SBB_VERT, ch, hgt, c.sy)
}

// setBar sets a scroll bar for a length of which a page shows, and returns
// the place that it scrolled to.
func (c *Canvas) setBar(bar co.SBB, length, page, pos int32) int32 {
	pos = max(0, min(pos, length-page))
	var si win.SCROLLINFO
	si.SetCbSize()
	si.Mask = co.SIF_RANGE | co.SIF_PAGE | co.SIF_POS
	si.Max, si.Page, si.Pos = max(length-1, 0), uint32(max(page, 1)), pos
	c.Hwnd().SetScrollInfo(bar, &si, true)
	return pos
}

// scrollTo scrolls a bar to a place.
func (c *Canvas) scrollTo(bar co.SBB, pos int32) {
	cw, ch := c.Size()
	w, h := c.room()
	before := win.POINT{X: c.sx, Y: c.sy}
	if bar == co.SBB_HORZ {
		c.sx = c.setBar(bar, cw, w, pos)
	} else {
		c.sy = c.setBar(bar, ch, h, pos)
	}
	if before.X != c.sx || before.Y != c.sy {
		invalidate(c.Hwnd())
	}
}

func (c *Canvas) scroll(bar co.SBB, p ui.Wm) {
	var si win.SCROLLINFO
	si.SetCbSize()
	si.Mask = co.SIF_ALL
	if c.Hwnd().GetScrollInfo(bar, &si) != nil {
		return
	}
	pos, step := si.Pos, c.app.px(40)
	switch co.SB_REQ(uint16(p.WParam)) {
	case 0: // SB_LINEUP
		pos -= step
	case 1: // SB_LINEDOWN
		pos += step
	case 2: // SB_PAGEUP
		pos -= int32(si.Page)
	case 3: // SB_PAGEDOWN
		pos += int32(si.Page)
	case 4, 5: // SB_THUMBPOSITION, SB_THUMBTRACK
		pos = si.TrackPos
	case 6: // SB_TOP
		pos = 0
	case 7: // SB_BOTTOM
		pos = si.Max
	default:
		return
	}
	c.scrollTo(bar, pos)
}

// ---- events ----

func (c *Canvas) events() {
	on := c.ctl.On()
	on.WmSize(func(_ ui.WmSize) { c.updateScroll() })
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 })
	on.WmPaint(c.paint)
	on.WmDestroy(func() {
		c.pic.free()
		c.white.free()
		c.pic, c.white = nil, nil
	})
	on.Wm(co.WM_HSCROLL, func(p ui.Wm) uintptr {
		c.scroll(co.SBB_HORZ, p)
		return 0
	})
	on.Wm(co.WM_VSCROLL, func(p ui.Wm) uintptr {
		c.scroll(co.SBB_VERT, p)
		return 0
	})
	wheel := func(bar co.SBB, sign int32) func(p ui.Wm) uintptr {
		return func(p ui.Wm) uintptr {
			turn := sign * int32(int16(uint16(p.WParam>>16))) * c.app.px(48) / 120
			if bar == co.SBB_VERT && keyDown(vkShift) {
				c.scrollTo(co.SBB_HORZ, c.sx-turn)
			} else if bar == co.SBB_VERT {
				c.scrollTo(bar, c.sy-turn)
			} else {
				c.scrollTo(bar, c.sx-turn)
			}
			return 0
		}
	}
	on.Wm(wmMouseWheel, wheel(co.SBB_VERT, 1))
	on.Wm(wmMouseHWheel, wheel(co.SBB_HORZ, -1))

	on.WmLButtonDown(c.down)
	on.WmLButtonDblClk(c.down) // the second of two fast clicks
	on.WmMouseMove(func(p ui.WmMouse) {
		switch {
		case c.stroke == nil && !c.boxing && !c.erasing:
		case keyDown(vkEscape):
			c.cancel()
		default:
			c.move(c.onSnip(mousePos(p.Raw.LParam)))
		}
	})
	on.WmLButtonUp(func(p ui.WmMouse) {
		if c.stroke != nil || c.boxing || c.erasing {
			c.move(c.onSnip(mousePos(p.Raw.LParam)))
			c.up()
		}
	})
	// The right button gives up what is being drawn. When nothing is, it
	// opens the menu of the snip as it comes up.
	on.WmRButtonDown(func(_ ui.WmMouse) {
		c.noMenu = c.stroke != nil || c.boxing || c.erasing
		c.cancel()
	})
	on.Wm(co.WM_CONTEXTMENU, func(p ui.Wm) uintptr {
		quiet := c.noMenu
		c.noMenu = false
		if !quiet && c.pic != nil && c.app.editing() {
			c.app.contextMenu(mousePos(p.LParam)) // on the screen
		}
		return 0
	})
	// Another window took the mouse: what was being drawn is given up.
	on.WmCaptureChanged(func(_ ui.WmCaptureChanged) {
		if c.stroke != nil || c.boxing || c.erasing {
			c.stroke, c.boxing, c.erasing = nil, false, false
			c.app.redraw()
		}
	})
	on.Wm(co.WM_SETCURSOR, func(p ui.Wm) uintptr {
		h := c.Hwnd()
		if win.HWND(p.WParam) == h && uint16(p.LParam) == htClient && c.pic != nil && c.app.editing() {
			if pt, err := win.GetCursorPos(); err == nil && h.ScreenToClientPt(&pt) == nil && inRect(c.snipRect(), pt) {
				cursor := uintptr(idcCross)
				if c.app.tool == toolEraser {
					cursor = idcArrow
					if c.app.snip.MarkAt(c.onSnip(pt), int(c.app.px(3))) >= 0 {
						cursor = idcHand
					}
				}
				procSetCursor.Call(loadCursor(cursor))
				return 1
			}
		}
		return h.DefWindowProc(p.Msg, p.WParam, p.LParam)
	})
}

// onSnip is the place on the snip of a place in the window.
func (c *Canvas) onSnip(pt win.POINT) image.Point {
	o := c.origin()
	return image.Pt(int(pt.X-o.X), int(pt.Y-o.Y))
}

// clamp is the place on the snip that is nearest to a place.
func (c *Canvas) clamp(p image.Point) image.Point {
	return image.Pt(max(0, min(p.X, c.pic.w)), max(0, min(p.Y, c.pic.h)))
}

// down starts to draw, to erase, to black out or to crop where the mouse
// is.
func (c *Canvas) down(p ui.WmMouse) {
	a := c.app
	pt := mousePos(p.Raw.LParam)
	if !a.editing() || c.pic == nil || !inRect(c.snipRect(), pt) {
		return
	}
	at := c.onSnip(pt)
	switch a.tool {
	case toolPen:
		c.stroke = a.snip.Begin(snip.Pen, a.penColor(), a.penWidth(), at)
	case toolHighlighter:
		c.stroke = a.snip.Begin(snip.Highlighter, a.highlightColor(), a.highlightWidth(), at)
	case toolEraser:
		c.erasing = true
		c.erase(at)
	case toolBlackOut, toolCrop:
		c.boxing, c.cropping, c.boxFrom, c.boxTo = true, a.tool == toolCrop, at, at
	}
	if c.stroke != nil {
		c.update(c.stroke.Image(), c.stroke.Bounds())
	}
	procSetCapture.Call(uintptr(c.Hwnd()))
}

// move takes what is being drawn on to where the mouse is.
func (c *Canvas) move(at image.Point) {
	switch {
	case c.stroke != nil:
		// Shift keeps the line level, to underline or to highlight a line
		// of text.
		to := c.stroke.To
		if keyDown(vkShift) {
			to = c.stroke.Level
		}
		c.update(c.stroke.Image(), to(at))
	case c.erasing:
		c.erase(at)
	case c.boxing:
		if at = c.clamp(at); at != c.boxTo {
			c.invalidateBand()
			c.boxTo = at
			c.invalidateBand()
		}
	}
}

// up ends what is being drawn: it is on the snip from now on.
func (c *Canvas) up() {
	a := c.app
	stroke, boxing, cropping := c.stroke, c.boxing, c.cropping
	box := image.Rectangle{Min: c.boxFrom, Max: c.boxTo}.Canon()
	c.drop()
	switch {
	case keyDown(vkEscape):
		a.redraw()
	case stroke != nil:
		stroke.End()
		a.changed()
	case !boxing:
	case box.Dx() < 2 || box.Dy() < 2:
		// A box that is no more than a click is a slip of the hand.
		invalidate(c.Hwnd())
	case cropping && a.snip.Crop(box):
		a.changed()
		a.setTool(a.back) // a snip is cropped once
	case !cropping && a.snip.Add(snip.Mark{Kind: snip.Box, Rect: box}):
		a.changed()
	default:
		invalidate(c.Hwnd())
	}
}

// drawing tells that the mouse is drawing a line or a box.
func (c *Canvas) drawing() bool { return c.stroke != nil || c.boxing }

// cancel gives up what is being drawn, with Esc or the right button.
func (c *Canvas) cancel() {
	if c.drawing() {
		c.drop()
		c.app.redraw()
	}
}

// erase takes the mark at a place off the snip.
func (c *Canvas) erase(at image.Point) {
	if c.app.snip.Erase(at, int(c.app.px(3))) {
		c.app.changed()
	}
}

// band is the box that is being drawn, in the window.
func (c *Canvas) band() win.RECT {
	o := c.origin()
	r := image.Rectangle{Min: c.boxFrom, Max: c.boxTo}.Canon()
	return win.RECT{Left: o.X + int32(r.Min.X), Top: o.Y + int32(r.Min.Y), Right: o.X + int32(r.Max.X), Bottom: o.Y + int32(r.Max.Y)}
}

func (c *Canvas) invalidateBand() {
	rc := c.band()
	if c.cropping {
		rc = c.snipRect() // all that is around the box is paler
	}
	invalidateRect(c.Hwnd(), win.RECT{Left: rc.Left - 2, Top: rc.Top - 2, Right: rc.Right + 2, Bottom: rc.Bottom + 2})
}

// ---- painting ----

func (c *Canvas) paint() {
	h := c.Hwnd()
	var ps win.PAINTSTRUCT
	hdcW, err := h.BeginPaint(&ps)
	if err != nil {
		return
	}
	defer h.EndPaint(&ps)
	if ps.RcPaint.Right <= ps.RcPaint.Left || ps.RcPaint.Bottom <= ps.RcPaint.Top {
		return
	}
	buf := newBuffer(uintptr(hdcW), ps.RcPaint)
	hdc := buf.hdc
	fillRect(hdc, &ps.RcPaint, colors.window)
	if c.pic == nil {
		c.paintText(hdc)
	} else {
		// A line around the snip: its edge is often the colour of the
		// window.
		rc := c.snipRect()
		around := win.RECT{Left: rc.Left - 1, Top: rc.Top - 1, Right: rc.Right + 1, Bottom: rc.Bottom + 1}
		frame(hdc, around, 1, colors.barLine)
		// The part of the snip that is to be painted.
		part := win.RECT{Left: max(rc.Left, ps.RcPaint.Left), Top: max(rc.Top, ps.RcPaint.Top),
			Right: min(rc.Right, ps.RcPaint.Right), Bottom: min(rc.Bottom, ps.RcPaint.Bottom)}
		if part.Right > part.Left && part.Bottom > part.Top {
			c.pic.blit(hdc, part.Left, part.Top, win.RECT{Left: part.Left - rc.Left, Top: part.Top - rc.Top,
				Right: part.Right - rc.Left, Bottom: part.Bottom - rc.Top})
		}
		if c.boxing {
			// The box that is being drawn, with a line around it: black as
			// it will be, or what stays of the snip, with what is cut off
			// paler.
			if band := c.band(); band.Right > band.Left && band.Bottom > band.Top {
				if c.cropping {
					c.pale(hdc, part)
					c.pic.blit(hdc, band.Left, band.Top, win.RECT{Left: band.Left - rc.Left, Top: band.Top - rc.Top,
						Right: band.Right - rc.Left, Bottom: band.Bottom - rc.Top})
				} else {
					fillRect(hdc, &band, 0)
				}
				frame(hdc, band, 1, boxLine)
			}
		}
	}
	buf.show(uintptr(hdcW))
}

// pale makes a part of what is painted paler.
func (c *Canvas) pale(hdc uintptr, rc win.RECT) {
	if c.white == nil {
		if c.white = newPicture(1, 1); c.white == nil {
			return
		}
		copy(c.white.pix, []byte{0xFF, 0xFF, 0xFF, 0xFF})
	}
	if rc.Right > rc.Left && rc.Bottom > rc.Top {
		procGdiAlphaBlend.Call(hdc, uintptr(rc.Left), uintptr(rc.Top), uintptr(rc.Right-rc.Left), uintptr(rc.Bottom-rc.Top),
			c.white.dc, 0, 0, 1, 1, paleBlend)
	}
}

// paintText paints what the window tells before there is a snip.
func (c *Canvas) paintText(hdc uintptr) {
	a := c.app
	text := instruction
	if a.count > 0 {
		text = a.countText()
	} else if a.cfg.HideHint {
		return
	}
	rc, _ := c.Hwnd().GetClientRect()
	m := a.px(12)
	rc = win.RECT{Left: m, Top: m, Right: max(m, rc.Right-m), Bottom: rc.Bottom}
	old, _, _ := procSelectObject.Call(hdc, a.font)
	procSetBkMode.Call(hdc, 1) // TRANSPARENT
	procSetTextColor.Call(hdc, uintptr(colors.text))
	drawText(hdc, text, &rc, dtWordBreak|dtNoPrefix)
	procSelectObject.Call(hdc, old)
}
