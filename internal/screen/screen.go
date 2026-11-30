//go:build windows

// Package screen copies what is on the screens and tells where the windows
// are, for the snips of snip4win. The places are in the real pixels of
// every screen, which the manifest asks for ("per monitor v2").
package screen

import (
	"image"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")
	dwmapi = windows.NewLazySystemDLL("dwmapi.dll")

	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procGetDC                      = user32.NewProc("GetDC")
	procReleaseDC                  = user32.NewProc("ReleaseDC")
	procEnumWindows                = user32.NewProc("EnumWindows")
	procIsWindowVisible            = user32.NewProc("IsWindowVisible")
	procIsIconic                   = user32.NewProc("IsIconic")
	procGetWindowRect              = user32.NewProc("GetWindowRect")
	procGetWindowLongW             = user32.NewProc("GetWindowLongW")
	procGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	procGetLayeredWindowAttributes = user32.NewProc("GetLayeredWindowAttributes")

	procCreateCompatibleDC = gdi32.NewProc("CreateCompatibleDC")
	procCreateDIBSection   = gdi32.NewProc("CreateDIBSection")
	procSelectObject       = gdi32.NewProc("SelectObject")
	procBitBlt             = gdi32.NewProc("BitBlt")
	procDeleteObject       = gdi32.NewProc("DeleteObject")
	procDeleteDC           = gdi32.NewProc("DeleteDC")
	procGdiFlush           = gdi32.NewProc("GdiFlush")

	procDwmGetWindowAttribute = dwmapi.NewProc("DwmGetWindowAttribute")
)

const (
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCxVirtualScreen = 78
	smCyVirtualScreen = 79

	srcCopy    = 0x00CC0020
	captureBlt = 0x40000000 // windows that are drawn over the others too

	gwlExStyle      = ^uintptr(19) // -20
	wsExTransparent = 0x00000020
	wsExLayered     = 0x00080000
	lwaAlpha        = 0x00000002

	dwmwaExtendedFrameBounds = 9
	dwmwaCloaked             = 14
)

type rect struct{ left, top, right, bottom int32 }

func (r rect) image() image.Rectangle {
	return image.Rect(int(r.left), int(r.top), int(r.right), int(r.bottom))
}

type bitmapInfoHeader struct {
	size                         uint32
	width, height                int32
	planes, bitCount             uint16
	compression, sizeImage       uint32
	xPelsPerMeter, yPelsPerMeter int32
	clrUsed, clrImportant        uint32
}

func metric(index uintptr) int {
	v, _, _ := procGetSystemMetrics.Call(index)
	return int(int32(v))
}

// Virtual returns the rectangle of all screens together. A screen left of
// or above the main one has places below zero.
func Virtual() image.Rectangle {
	x, y := metric(smXVirtualScreen), metric(smYVirtualScreen)
	return image.Rect(x, y, x+metric(smCxVirtualScreen), y+metric(smCyVirtualScreen))
}

// Capture copies a part of the screens. It returns nil when that fails.
// The mouse pointer is not in the picture.
func Capture(area image.Rectangle) *image.RGBA {
	w, h := area.Dx(), area.Dy()
	if w <= 0 || h <= 0 || w > 1<<15 || h > 1<<15 {
		return nil
	}
	screen, _, _ := procGetDC.Call(0)
	if screen == 0 {
		return nil
	}
	defer procReleaseDC.Call(0, screen)
	mem, _, _ := procCreateCompatibleDC.Call(screen)
	if mem == 0 {
		return nil
	}
	defer procDeleteDC.Call(mem)

	// A bitmap of 32 bits per pixel with the rows from the top down, whose
	// pixels can be read.
	bi := bitmapInfoHeader{width: int32(w), height: -int32(h), planes: 1, bitCount: 32}
	bi.size = uint32(unsafe.Sizeof(bi))
	var bits unsafe.Pointer
	bmp, _, _ := procCreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil
	}
	defer procDeleteObject.Call(bmp)
	old, _, _ := procSelectObject.Call(mem, bmp)
	defer procSelectObject.Call(mem, old)

	if ok, _, _ := procBitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), screen,
		uintptr(int32(area.Min.X)), uintptr(int32(area.Min.Y)), srcCopy|captureBlt); ok == 0 {
		return nil
	}
	procGdiFlush.Call()

	// Windows has blue first, a picture in Go red.
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	src := unsafe.Slice((*byte)(bits), w*h*4)
	dst := img.Pix
	for i := 0; i+3 < len(dst); i += 4 {
		dst[i], dst[i+1], dst[i+2], dst[i+3] = src[i+2], src[i+1], src[i], 0xFF
	}
	return img
}

// Window is a window on the screen.
type Window struct {
	Handle uintptr
	Rect   image.Rectangle // the frame as it is drawn
}

var (
	found      []Window
	enumWindow = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		if w, ok := windowOf(hwnd); ok {
			found = append(found, w)
		}
		return 1
	})
)

// windowOf tells where a window is, and whether it is one that shows.
func windowOf(hwnd uintptr) (Window, bool) {
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return Window{}, false
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return Window{}, false
	}
	var pid uint32
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == windows.GetCurrentProcessId() {
		return Window{}, false
	}
	// Windows 10 and 11 keep windows around that are not shown: those of
	// apps that are suspended and those on another virtual desktop.
	var cloaked uint32
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), 4); hr == 0 && cloaked != 0 {
		return Window{}, false
	}
	// A window that lets the mouse through is drawn over the others and is
	// not one to pick, and neither is one that is fully transparent.
	ex, _, _ := procGetWindowLongW.Call(hwnd, gwlExStyle)
	if ex&wsExLayered != 0 {
		if ex&wsExTransparent != 0 {
			return Window{}, false
		}
		var key, flags uint32
		var alpha byte
		if ok, _, _ := procGetLayeredWindowAttributes.Call(hwnd, uintptr(unsafe.Pointer(&key)),
			uintptr(unsafe.Pointer(&alpha)), uintptr(unsafe.Pointer(&flags))); ok != 0 && flags&lwaAlpha != 0 && alpha == 0 {
			return Window{}, false
		}
	}
	// The frame as it is drawn: the window rectangle of Windows 10 and 11
	// has invisible borders around it.
	var rc rect
	if hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmwaExtendedFrameBounds, uintptr(unsafe.Pointer(&rc)), unsafe.Sizeof(rc)); hr != 0 {
		if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc))); ok == 0 {
			return Window{}, false
		}
	}
	r := rc.image().Intersect(Virtual())
	if r.Dx() < 8 || r.Dy() < 8 {
		return Window{}, false
	}
	return Window{Handle: hwnd, Rect: r}, true
}

// Windows returns the windows that show, the one in front first. Those of
// snip4win itself are left out. The desktop is one of them, and so is the
// taskbar.
func Windows() []Window {
	found = nil
	procEnumWindows.Call(enumWindow, 0)
	list := found
	found = nil
	return list
}

// At returns the window in front at a point of the screen, from a list
// that Windows made.
func At(list []Window, p image.Point) (Window, bool) {
	for _, w := range list {
		if p.In(w.Rect) {
			return w, true
		}
	}
	return Window{}, false
}
