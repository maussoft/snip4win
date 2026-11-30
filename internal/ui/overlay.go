//go:build windows

package ui

// Marking what to snip. The screens are shown as they were when the snip
// was taken, a little paler, in a window that covers them all. On that
// picture the user drags a rectangle, draws a line around something or
// clicks a window. It is a picture, so nothing under it can be clicked by
// accident, and what was on the screen stays as it was: a menu that was
// open is still open in it.

import (
	"image"
	"syscall"
	"unsafe"

	"github.com/mevdschee/snip4win/internal/config"
	"github.com/mevdschee/snip4win/internal/screen"
	"github.com/mevdschee/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
)

const (
	overlayClass = "snip4win.overlay"
	hotKeyEsc    = 1
)

var overlayHints = map[string]string{
	config.ModeFree:   "Draw a line around what you want to snip.  Esc: cancel.",
	config.ModeRect:   "Drag a rectangle around what you want to snip.  Esc: cancel.",
	config.ModeWindow: "Click the window that you want to snip.  Esc: cancel.",
}

// overlay is the state of the window while it is there.
type overlay struct {
	app     *App
	hwnd    uintptr
	mode    string
	w, h    int32
	origin  image.Point     // of the window on the screen
	windows []screen.Window // the windows that were on the screen, the one in front first
	ink     uint32          // the colour of the line around what is marked
	line    int32           // its width

	bright, pale *picture // the screens, and the screens paler
	back         *picture // what is on the window
	hint         win.RECT // where the hint is in the window, empty for none

	dragging bool
	from     win.POINT
	sel      win.RECT      // the rectangle or the window that is marked, in the window
	path     []image.Point // the line that is drawn, in the window
	done     bool
	ok       bool
}

var (
	theOverlay             *overlay
	overlayProc            = syscall.NewCallback(overlayWndProc)
	overlayClassRegistered bool
)

func overlayWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if o := theOverlay; o != nil && (o.hwnd == hwnd || o.hwnd == 0) {
		if r, handled := o.message(hwnd, co.WM(msg), wParam, lParam); handled {
			return r
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return r
}

// paler makes a paler copy of pixels: two fifths of the way to white.
func paler(dst, src []byte) {
	var table [256]byte
	for i := range table {
		table[i] = byte(i + (255-i)*2/5)
	}
	for i, v := range src[:min(len(src), len(dst))] {
		dst[i] = table[v]
	}
}

// selectArea lets the user mark what to snip on a picture of all screens,
// which are at origin. It returns the snip, or nil when the user
// cancelled.
func (a *App) selectArea(shot *image.RGBA, origin image.Point, windows []screen.Window) *image.RGBA {
	w, h := shot.Rect.Dx(), shot.Rect.Dy()
	ink := config.ColorOf(a.cfg.InkColor)
	o := &overlay{app: a, mode: a.cfg.Mode, w: int32(w), h: int32(h), origin: origin, windows: windows,
		ink: colorRef(ink.R, ink.G, ink.B), line: a.px(2)}
	o.bright = pictureOf(shot)
	o.back = newPicture(w, h)
	o.pale = o.bright
	if a.cfg.Overlay && o.bright != nil {
		if o.pale = newPicture(w, h); o.pale != nil {
			paler(o.pale.pix, o.bright.pix)
		}
	}
	defer func() {
		if o.pale != o.bright {
			o.pale.free()
		}
		o.bright.free()
		o.back.free()
	}()
	if o.bright == nil || o.pale == nil || o.back == nil {
		return nil
	}

	main := a.wnd.Hwnd()
	hInst, _ := main.HInstance()
	if !overlayClassRegistered {
		wc := wndClassEx{wndProc: overlayProc, instance: uintptr(hInst), cursor: loadCursor(idcCross),
			className: utf16Ptr(overlayClass)}
		wc.size = uint32(unsafe.Sizeof(wc))
		procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		overlayClassRegistered = true
	}
	if !a.cfg.HideHint {
		// The hint goes at the top of the screen that the window is on.
		place, _ := main.GetWindowRect()
		work := workArea(place)
		hw, hh := min(a.px(560), work.Right-work.Left), a.px(40)
		left := work.Left + (work.Right-work.Left-hw)/2 - int32(origin.X)
		top := work.Top + (work.Bottom-work.Top)/8 - int32(origin.Y)
		o.hint = win.RECT{Left: left, Top: top, Right: left + hw, Bottom: top + hh}
	}

	theOverlay = o
	defer func() { theOverlay = nil }()
	const exStyle = co.WS_EX_TOPMOST | co.WS_EX_TOOLWINDOW
	hwnd, _, _ := procCreateWindowExW.Call(uintptr(exStyle),
		uintptr(unsafe.Pointer(utf16Ptr(overlayClass))), uintptr(unsafe.Pointer(utf16Ptr(appName))),
		uintptr(co.WS_POPUP),
		uintptr(int32(origin.X)), uintptr(int32(origin.Y)), uintptr(w), uintptr(h),
		0, 0, uintptr(hInst), 0)
	if hwnd == 0 {
		return nil
	}
	o.hwnd = hwnd
	if o.mode == config.ModeWindow {
		// The window that the pointer is on is marked from the start.
		if pt, err := win.GetCursorPos(); err == nil {
			o.sel = o.windowAt(win.POINT{X: pt.X - int32(origin.X), Y: pt.Y - int32(origin.Y)})
		}
	}
	o.compose(win.RECT{Right: o.w, Bottom: o.h})
	win.HWND(hwnd).ShowWindow(co.SW_SHOW)
	procSetForegroundWindow.Call(hwnd)
	procSetFocus.Call(hwnd)
	// Esc cancels, also when Windows did not give the keyboard to the
	// window: after a delay another program can be the one in front.
	procRegisterHotKey.Call(hwnd, hotKeyEsc, 0, vkEscape)

	var m message
	for !o.done {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			if ret == 0 {
				win.PostQuitMessage(int(m.wParam)) // the program ends: pass it on
			}
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
	procUnregisterHotKey.Call(hwnd, hotKeyEsc)
	procReleaseCapture.Call()
	procDestroyWindow.Call(hwnd)
	if !o.ok {
		return nil
	}
	return o.result(shot)
}

// result cuts what is marked out of the picture of the screens.
func (o *overlay) result(shot *image.RGBA) *image.RGBA {
	cfg := o.app.cfg
	ink := config.ColorOf(cfg.InkColor)
	if o.mode == config.ModeFree {
		img, pts := snip.Lasso(shot, o.path)
		if img != nil && cfg.ShowInk {
			snip.Trace(img, pts, ink, int(o.line))
		}
		return img
	}
	img := snip.Crop(shot, image.Rect(int(o.sel.Left), int(o.sel.Top), int(o.sel.Right), int(o.sel.Bottom)))
	if img != nil && cfg.ShowInk {
		snip.Frame(img, ink, int(o.line))
	}
	return img
}

// windowAt returns where the window at a place is, in the overlay.
func (o *overlay) windowAt(pt win.POINT) win.RECT {
	w, ok := screen.At(o.windows, image.Pt(int(pt.X), int(pt.Y)).Add(o.origin))
	if !ok {
		return win.RECT{}
	}
	r := w.Rect.Sub(o.origin).Intersect(image.Rect(0, 0, int(o.w), int(o.h)))
	return win.RECT{Left: int32(r.Min.X), Top: int32(r.Min.Y), Right: int32(r.Max.X), Bottom: int32(r.Max.Y)}
}

// compose draws a part of the window in o.back: the pale screens, the
// screens as they were where something is marked, the line around that or
// the line that is drawn, and the hint.
func (o *overlay) compose(rc win.RECT) {
	back := o.back.dc
	blit := func(r win.RECT, from *picture) {
		r.Left, r.Top = max(r.Left, rc.Left, 0), max(r.Top, rc.Top, 0)
		r.Right, r.Bottom = min(r.Right, rc.Right, o.w), min(r.Bottom, rc.Bottom, o.h)
		if r.Right > r.Left && r.Bottom > r.Top {
			from.blit(back, r.Left, r.Top, r)
		}
	}
	blit(rc, o.pale)
	if s := o.sel; s.Right > s.Left && s.Bottom > s.Top {
		blit(s, o.bright)
		if o.mode == config.ModeWindow {
			frame(back, s, o.line, o.ink) // inside: a window can fill the screen
		} else {
			t := o.line // around it: what is marked stays as it is
			frame(back, win.RECT{Left: s.Left - t, Top: s.Top - t, Right: s.Right + t, Bottom: s.Bottom + t}, t, o.ink)
		}
	}
	for i := 1; i < len(o.path); i++ {
		o.stroke(o.path[i-1], o.path[i])
	}
	if !o.dragging && o.hint.Right > o.hint.Left {
		fillRect(back, &o.hint, 0x00202020)
		old, _, _ := procSelectObject.Call(back, o.app.font)
		procSetBkMode.Call(back, 1) // TRANSPARENT
		procSetTextColor.Call(back, 0x00FFFFFF)
		text := o.hint
		drawText(back, overlayHints[o.mode], &text, dtCenter|dtVCenter|dtSingleLine|dtNoPrefix|dtEndEllipse)
		procSelectObject.Call(back, old)
	}
}

// stroke draws a part of the line that is drawn around something.
func (o *overlay) stroke(a, b image.Point) {
	line(o.back.dc, int32(a.X), int32(a.Y), int32(b.X), int32(b.Y), o.line, o.ink)
}

// refresh draws the window again where the mark was and is.
func (o *overlay) refresh(before win.RECT) {
	rc := before
	if s := o.sel; s.Right > s.Left {
		if rc.Right <= rc.Left {
			rc = s
		}
		rc = win.RECT{Left: min(rc.Left, s.Left), Top: min(rc.Top, s.Top), Right: max(rc.Right, s.Right), Bottom: max(rc.Bottom, s.Bottom)}
	}
	if rc.Right > rc.Left {
		t := o.line + 1
		rc = win.RECT{Left: rc.Left - t, Top: rc.Top - t, Right: rc.Right + t, Bottom: rc.Bottom + t}
		o.compose(rc)
		invalidateRect(win.HWND(o.hwnd), rc)
	}
	// The hint goes away while dragging and comes back after it.
	if o.hint.Right > o.hint.Left {
		o.compose(o.hint)
		invalidateRect(win.HWND(o.hwnd), o.hint)
	}
}

// all draws the whole window again.
func (o *overlay) all() {
	rc := win.RECT{Right: o.w, Bottom: o.h}
	o.compose(rc)
	invalidateRect(win.HWND(o.hwnd), rc)
}

// inside is the place in the window that is nearest to a place.
func (o *overlay) inside(p win.POINT) win.POINT {
	return win.POINT{X: max(0, min(p.X, o.w-1)), Y: max(0, min(p.Y, o.h-1))}
}

func (o *overlay) message(hwnd uintptr, msg co.WM, wParam, lParam uintptr) (uintptr, bool) {
	h := win.HWND(hwnd)
	switch msg {
	case co.WM_ERASEBKGND:
		return 1, true
	case co.WM_PAINT:
		var ps win.PAINTSTRUCT
		hdc, err := h.BeginPaint(&ps)
		if err != nil {
			return 0, true
		}
		o.back.blit(uintptr(hdc), ps.RcPaint.Left, ps.RcPaint.Top, ps.RcPaint)
		h.EndPaint(&ps)
		return 0, true
	case co.WM_SETCURSOR:
		if o.mode == config.ModeWindow && uint16(lParam) == htClient {
			procSetCursor.Call(loadCursor(idcHand))
			return 1, true
		}
	case co.WM_LBUTTONDOWN:
		p := o.inside(mousePos(win.LPARAM(lParam)))
		switch o.mode {
		case config.ModeWindow:
			if o.sel = o.windowAt(p); o.sel.Right > o.sel.Left {
				o.done, o.ok = true, true
			}
		case config.ModeFree:
			o.dragging, o.path = true, []image.Point{{X: int(p.X), Y: int(p.Y)}}
			procSetCapture.Call(hwnd)
			o.all()
		default:
			before := o.sel
			o.dragging, o.from, o.sel = true, p, win.RECT{}
			procSetCapture.Call(hwnd)
			o.refresh(before)
		}
		return 0, true
	case co.WM_MOUSEMOVE:
		p := o.inside(mousePos(win.LPARAM(lParam)))
		switch {
		case o.mode == config.ModeWindow:
			if s := o.windowAt(p); s != o.sel {
				before := o.sel
				o.sel = s
				o.refresh(before)
			}
		case !o.dragging:
		case o.mode == config.ModeFree:
			last, next := o.path[len(o.path)-1], image.Pt(int(p.X), int(p.Y))
			if next != last {
				o.path = append(o.path, next)
				o.stroke(last, next)
				t := o.line + 1
				invalidateRect(h, win.RECT{Left: int32(min(last.X, next.X)) - t, Top: int32(min(last.Y, next.Y)) - t,
					Right: int32(max(last.X, next.X)) + t + 1, Bottom: int32(max(last.Y, next.Y)) + t + 1})
			}
		default:
			before := o.sel
			o.sel = win.RECT{Left: min(o.from.X, p.X), Top: min(o.from.Y, p.Y),
				Right: max(o.from.X, p.X) + 1, Bottom: max(o.from.Y, p.Y) + 1}
			o.refresh(before)
		}
		return 0, true
	case co.WM_LBUTTONUP:
		if !o.dragging {
			return 0, true
		}
		o.dragging = false
		procReleaseCapture.Call()
		if o.mode == config.ModeFree {
			// The line must go around something.
			var box image.Rectangle
			for _, p := range o.path {
				box = box.Union(image.Rect(p.X, p.Y, p.X+1, p.Y+1))
			}
			if len(o.path) >= 3 && box.Dx() >= 4 && box.Dy() >= 4 {
				o.done, o.ok = true, true
			} else {
				o.path = nil
				o.all()
			}
		} else if o.sel.Right-o.sel.Left >= 4 && o.sel.Bottom-o.sel.Top >= 4 {
			o.done, o.ok = true, true
		} else { // a click is not a rectangle
			before := o.sel
			o.sel = win.RECT{}
			o.refresh(before)
		}
		return 0, true
	case co.WM_KEYDOWN:
		if co.VK(wParam) == co.VK_ESCAPE {
			o.done, o.ok = true, false
		}
		return 0, true
	case co.WM_HOTKEY:
		if wParam == hotKeyEsc {
			o.done, o.ok = true, false
		}
		return 0, true
	case co.WM_RBUTTONDOWN:
		o.done, o.ok = true, false
		return 0, true
	case co.WM_ACTIVATE:
		// Another window came in front. (The window also hears this when
		// it is closed, after the user is done.)
		if wParam&0xFFFF == 0 && o.hwnd != 0 && !o.done {
			o.done, o.ok = true, false
		}
	case co.WM_CLOSE:
		o.done, o.ok = true, false
		return 0, true
	}
	return 0, false
}
