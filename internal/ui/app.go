//go:build windows

package ui

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"github.com/mevdschee/snip4win/internal/config"
	"github.com/mevdschee/snip4win/internal/screen"
	"github.com/mevdschee/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

const (
	appName = "snip4win"
	repoURL = "https://github.com/mevdschee/snip4win"
	author  = "Maurits van der Schee"
	iconId  = 1 // RT_GROUP_ICON "#1" in winres/winres.json

	windowClass = "snip4win"

	timerCount = 1 // a second of the delay went by
	timerShoot = 2 // the window is off the screen: take the snip

	// shootAfter is how long the window is given to leave the screen
	// before the screen is copied, in milliseconds.
	shootAfter = 200
)

// Menu, toolbar and accelerator commands. The kinds of snips, the delays,
// the pens, the colours of the highlighter and the widths of both follow
// each other, as their menus need.
const (
	cmdNew uint16 = 0x9000 + iota
	cmdSave
	cmdExit
	cmdUndo
	cmdRedo
	cmdCopy
	cmdPen // the pen that is chosen
	cmdHighlighter
	cmdEraser
	cmdBlackOut
	cmdCrop
	cmdEdit // in paint4win
	cmdOptions
	cmdHelp
	cmdUpdate
	cmdAbout
	cmdCancel
	cmdMode                                    // the menu of the Mode button
	cmdDelay                                   // the menu of the Delay button
	cmdModeFirst                               // as many as config.Modes
	cmdDelayFirst          = cmdModeFirst + 8  // as many as config.Delays
	cmdPenFirst            = cmdDelayFirst + 8 // as many as config.Pens
	cmdPenLast             = cmdPenFirst + 4
	cmdPenWidthFirst       = cmdPenFirst + 8 // as many as config.Widths
	cmdPenWidthLast        = cmdPenWidthFirst + 2
	cmdHighlightFirst      = cmdPenWidthFirst + 8 // as many as config.Highlights
	cmdHighlightLast       = cmdHighlightFirst + 4
	cmdHighlightWidthFirst = cmdHighlightFirst + 8 // as many as config.Widths
	cmdHighlightWidthLast  = cmdHighlightWidthFirst + 2
	cmdLast                = cmdHighlightWidthLast
)

// The commands of which one is chosen, and has a dot in its menu: the first
// and the last of each.
var chosenOf = [][2]uint16{
	{cmdModeFirst, cmdModeFirst + uint16(len(config.Modes)) - 1},
	{cmdDelayFirst, cmdDelayFirst + uint16(len(config.Delays)) - 1},
	{cmdPenFirst, cmdPenLast},
	{cmdPenWidthFirst, cmdPenWidthLast},
	{cmdHighlightFirst, cmdHighlightLast},
	{cmdHighlightWidthFirst, cmdHighlightWidthLast},
}

// tool is what the mouse does on the snip.
type tool int

const (
	toolPen tool = iota
	toolHighlighter
	toolEraser
	toolBlackOut
	toolCrop
)

// The colours of the highlighter. They are light: a highlighter takes away
// what its colour does not have, and text under a dark one is hard to read.
var highlightColors = map[string]color.RGBA{
	config.HighlightYellow: {0xFF, 0xFF, 0x00, 0xFF},
	config.HighlightGreen:  {0x7F, 0xFF, 0x00, 0xFF},
	config.HighlightBlue:   {0x4D, 0xD2, 0xFF, 0xFF},
	config.HighlightPink:   {0xFF, 0x66, 0xCC, 0xFF},
	config.HighlightOrange: {0xFF, 0xA0, 0x20, 0xFF},
}

// The colours of the pens.
var penColors = map[string]color.RGBA{
	config.PenRed:    {0xFF, 0x00, 0x00, 0xFF},
	config.PenBlue:   {0x00, 0x00, 0xFF, 0xFF},
	config.PenBlack:  {0x00, 0x00, 0x00, 0xFF},
	config.PenWhite:  {0xFF, 0xFF, 0xFF, 0xFF},
	config.PenSilver: {0xC0, 0xC0, 0xC0, 0xFF},
}

// The widths of a line at 96 dots per inch, of a pen and of the highlighter.
var (
	penWidths       = map[string]int{config.WidthFine: 1, config.WidthMedium: 3, config.WidthThick: 6}
	highlightWidths = map[string]int{config.WidthFine: 10, config.WidthMedium: 18, config.WidthThick: 28}
)

// Options are the command line arguments.
type Options struct {
	Clip bool // take a snip, put it on the clipboard and exit
	Demo bool // open with a snip that is made up, and keep no settings
}

// App is the main window with its snip.
type App struct {
	wnd     *ui.Main
	bar     *Toolbar
	view    *Canvas
	menu    win.HMENU
	cfg     *config.Settings
	cfgDir  string
	version string
	opts    Options

	snip  *snip.Snip // nil before the first snip
	dirty bool       // the snip is not saved as it is
	path  string     // the file the snip was saved in
	tool  tool
	back  tool // the tool that was on before Crop, and is on again after it
	count int  // the seconds until the snip is taken, 0 when none is waited for
	busy  bool // a snip is being taken: the window is hidden

	sending sync.WaitGroup // the snips on their way to paint4win
	sent    *snip.Snip     // the last of them

	dpi   int     // of the screen the window is on
	font  uintptr // of the toolbar and of what is drawn
	title string
}

// wmStart runs once the window is up.
const wmStart = co.WM(wmUser + 100)

// Run shows the main window and returns the exit code.
func Run(version string, opts Options) int {
	a := &App{version: version, opts: opts, dpi: 96}
	a.cfgDir, _ = config.Dir()
	a.cfg = config.Default()
	if !opts.Demo {
		a.cfg = config.Load(a.cfgDir)
	}
	initTheme()

	a.menu = buildMenu()
	a.wnd = ui.NewMain(ui.OptsMain().
		ClassName(windowClass).
		Title(appName).
		ClassIconId(iconId).
		ClassBrush(win.HBRUSH(0)).
		Menu(a.menu).
		AccelTable(accelerators()).
		Size(ui.Dpi(440, 100)).
		CmdShow(a.showCommand()).
		Style(co.WS_OVERLAPPEDWINDOW | co.WS_CLIPCHILDREN))
	a.bar = newToolbar(a.wnd, a)
	a.view = newCanvas(a.wnd, a)
	a.events()
	code := a.wnd.RunAsMain()
	a.finishSending()
	return code
}

// menuOf makes a menu of items: a command and its text, a menu and its
// text, or nil for a line.
func menuOf(items ...any) win.HMENU {
	m, _ := win.CreatePopupMenu()
	for i := 0; i < len(items); i++ {
		switch item := items[i].(type) {
		case uint16:
			i++
			appendMenu(m, mfString, uintptr(item), items[i].(string))
		case win.HMENU:
			i++
			appendMenu(m, mfPopup, uintptr(item), items[i].(string))
		default:
			appendMenu(m, mfSeparator, 0, "")
		}
	}
	return m
}

// penMenu is the menu of the pens, in the Tools menu and under the Pen
// button: the pens and the widths of their line.
func penMenu() win.HMENU {
	return menuOf(
		cmdPenFirst+0, "&Red Pen",
		cmdPenFirst+1, "&Blue Pen",
		cmdPenFirst+2, "Blac&k Pen",
		cmdPenFirst+3, "&White Pen",
		cmdPenFirst+4, "&Silver Pen",
		nil,
		cmdPenWidthFirst+0, "&Fine Point",
		cmdPenWidthFirst+1, "&Medium Point",
		cmdPenWidthFirst+2, "&Thick Point")
}

// highlighterMenu is the menu of the highlighter, in the Tools menu and
// under the Highlighter button: its colours and the widths of its line.
func highlighterMenu() win.HMENU {
	return menuOf(
		cmdHighlightFirst+0, "&Yellow Highlighter",
		cmdHighlightFirst+1, "&Green Highlighter",
		cmdHighlightFirst+2, "&Blue Highlighter",
		cmdHighlightFirst+3, "&Pink Highlighter",
		cmdHighlightFirst+4, "&Orange Highlighter",
		nil,
		cmdHighlightWidthFirst+0, "&Fine Tip",
		cmdHighlightWidthFirst+1, "&Medium Tip",
		cmdHighlightWidthFirst+2, "&Thick Tip")
}

func buildMenu() win.HMENU {
	bar, _ := win.CreateMenu()
	appendMenu(bar, mfPopup, uintptr(menuOf(
		cmdNew, "&New Snip\tCtrl+N",
		cmdSave, "Save &As...\tCtrl+S",
		nil,
		cmdExit, "E&xit")), "&File")
	appendMenu(bar, mfPopup, uintptr(menuOf(
		cmdUndo, "&Undo\tCtrl+Z",
		cmdRedo, "&Redo\tCtrl+Y",
		nil,
		cmdCopy, "&Copy\tCtrl+C",
		nil,
		cmdEdit, "Edit &with "+editorName)), "&Edit")
	appendMenu(bar, mfPopup, uintptr(menuOf(
		penMenu(), "&Pen",
		highlighterMenu(), "&Highlighter",
		cmdEraser, "&Eraser",
		cmdBlackOut, "&Black Out",
		cmdCrop, "&Crop",
		nil,
		cmdOptions, "&Options...")), "&Tools")
	appendMenu(bar, mfPopup, uintptr(menuOf(
		cmdHelp, "View &Help\tF1",
		cmdUpdate, "Check for &Updates...",
		nil,
		cmdAbout, "&About "+appName)), "&Help")
	return bar
}

func accelerators() win.HACCEL {
	const (
		key   = co.ACCELF_VIRTKEY
		ctrl  = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL
		shift = co.ACCELF_VIRTKEY | co.ACCELF_CONTROL | co.ACCELF_SHIFT
		alt   = co.ACCELF_VIRTKEY | co.ACCELF_ALT
	)
	h, _ := win.CreateAcceleratorTable(
		win.ACCEL{FVirt: ctrl, Key: co.VK('N'), Cmd: cmdNew},
		win.ACCEL{FVirt: ctrl, Key: co.VK('S'), Cmd: cmdSave},
		win.ACCEL{FVirt: ctrl, Key: co.VK('C'), Cmd: cmdCopy},
		win.ACCEL{FVirt: ctrl, Key: co.VK('W'), Cmd: cmdExit},
		win.ACCEL{FVirt: ctrl, Key: co.VK('Z'), Cmd: cmdUndo},
		win.ACCEL{FVirt: ctrl, Key: co.VK('Y'), Cmd: cmdRedo},
		win.ACCEL{FVirt: shift, Key: co.VK('Z'), Cmd: cmdRedo},
		// The keys of the Snipping Tool.
		win.ACCEL{FVirt: alt, Key: co.VK('N'), Cmd: cmdNew},
		win.ACCEL{FVirt: alt, Key: co.VK('M'), Cmd: cmdMode},
		win.ACCEL{FVirt: alt, Key: co.VK('D'), Cmd: cmdDelay},
		win.ACCEL{FVirt: key, Key: co.VK_ESCAPE, Cmd: cmdCancel},
		win.ACCEL{FVirt: key, Key: co.VK_F1, Cmd: cmdHelp},
	)
	return h
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		a.setDpi(a.wnd.Hwnd().GetDpiForWindow())
		a.applyTheme()
		a.update()
		a.fit()
		a.place()
		// What the command line asks for is done once the window is up.
		a.wnd.Hwnd().PostMessage(wmStart, 0, 0)
		return 0
	})
	on.Wm(wmStart, func(_ ui.Wm) uintptr {
		switch {
		case a.opts.Demo:
			a.demo()
		case a.opts.Clip:
			a.shoot()
		}
		return 0
	})
	on.Wm(wmSent, func(_ ui.Wm) uintptr {
		a.closeSent()
		return 0
	})
	on.WmSize(func(p ui.WmSize) {
		if p.Request() != co.SIZE_REQ_MINIMIZED {
			a.layout()
		}
	})
	on.WmEraseBkgnd(func(_ ui.WmEraseBkgnd) int { return 1 }) // the toolbar and the snip fill the window
	on.WmTimer(timerCount, a.tick)
	on.WmTimer(timerShoot, a.take)
	on.WmClose(func() {
		a.cancel()
		if a.busy || !a.confirmSave() {
			return
		}
		a.saveSettings()
		a.wnd.Hwnd().DestroyWindow()
	})
	on.WmDestroy(func() {
		deleteObject(a.font)
		clearIcons()
	})
	on.Wm(co.WM_QUERYENDSESSION, func(_ ui.Wm) uintptr {
		a.saveSettings()
		return 1
	})
	on.Wm(co.WM_INITMENUPOPUP, func(p ui.Wm) uintptr {
		a.enableCommands(win.HMENU(p.WParam)) // the menu that opens
		return 0
	})
	on.WmGetMinMaxInfo(func(p ui.WmGetMinMaxInfo) {
		w, h := a.frameSize()
		p.Info().PtMinTrackSize = win.POINT{X: a.bar.Width() + w, Y: a.bar.Height() + h}
	})
	// The window went to a screen with another scale.
	on.Wm(co.WM_DPICHANGED, func(p ui.Wm) uintptr {
		a.setDpi(int(p.WParam & 0xFFFF))
		rc := *(**win.RECT)(unsafe.Pointer(&p.LParam)) // the size for that scale
		a.wnd.Hwnd().SetWindowPos(0, win.POINT{X: rc.Left, Y: rc.Top},
			win.SIZE{Cx: rc.Right - rc.Left, Cy: rc.Bottom - rc.Top}, co.SWP_NOZORDER|co.SWP_NOACTIVATE)
		return 0
	})
	for _, msg := range []co.WM{wmSettingChange, co.WM_SYSCOLORCHANGE, co.WM_THEMECHANGED} {
		on.Wm(msg, func(p ui.Wm) uintptr {
			if loadTheme() || p.Msg != wmSettingChange {
				a.applyTheme()
				a.layout() // the line above the toolbar comes and goes
			}
			return a.wnd.Hwnd().DefWindowProc(p.Msg, p.WParam, p.LParam)
		})
	}
	a.menuBarEvents()

	for id := cmdNew; id <= cmdLast; id++ {
		on.WmCommandAccelMenu(id, func() { a.command(id) })
	}
}

// command runs a command of the menu, the toolbar or a key, when the state
// of the window allows it: a key can ask for what its menu item does not
// offer now.
func (a *App) command(id uint16) {
	if !a.allowed(id) {
		return
	}
	switch {
	case id >= cmdModeFirst && int(id-cmdModeFirst) < len(config.Modes):
		// As in the Snipping Tool, choosing a kind of snip takes one.
		a.cfg.Mode = config.Modes[id-cmdModeFirst]
		a.keepSettings()
		a.newSnip()
		return
	case id >= cmdDelayFirst && int(id-cmdDelayFirst) < len(config.Delays):
		a.cfg.Delay = config.Delays[id-cmdDelayFirst]
		a.keepSettings()
		return
	case id >= cmdPenFirst && int(id-cmdPenFirst) < len(config.Pens):
		a.cfg.Pen = config.Pens[id-cmdPenFirst]
		a.keepSettings()
		a.setTool(toolPen)
		return
	case id >= cmdPenWidthFirst && int(id-cmdPenWidthFirst) < len(config.Widths):
		a.cfg.PenWidth = config.Widths[id-cmdPenWidthFirst]
		a.keepSettings()
		a.setTool(toolPen)
		return
	case id >= cmdHighlightFirst && int(id-cmdHighlightFirst) < len(config.Highlights):
		a.cfg.Highlight = config.Highlights[id-cmdHighlightFirst]
		a.keepSettings()
		a.setTool(toolHighlighter)
		return
	case id >= cmdHighlightWidthFirst && int(id-cmdHighlightWidthFirst) < len(config.Widths):
		a.cfg.HighlightWidth = config.Widths[id-cmdHighlightWidthFirst]
		a.keepSettings()
		a.setTool(toolHighlighter)
		return
	}
	switch id {
	case cmdNew:
		a.newSnip()
	case cmdSave:
		a.save()
	case cmdExit:
		a.wnd.Hwnd().PostMessage(co.WM_CLOSE, 0, 0)
	case cmdUndo:
		if a.snip.Undo() {
			a.changed()
		}
	case cmdRedo:
		if a.snip.Redo() {
			a.changed()
		}
	case cmdCopy:
		a.copy()
	case cmdPen:
		a.setTool(toolPen)
	case cmdHighlighter:
		a.setTool(toolHighlighter)
	case cmdEraser:
		a.setTool(toolEraser)
	case cmdBlackOut:
		a.setTool(toolBlackOut)
	case cmdCrop:
		a.setTool(toolCrop)
	case cmdEdit:
		a.edit()
	case cmdOptions:
		a.showOptions()
	case cmdCancel:
		a.cancel()
	case cmdMode, cmdDelay:
		a.bar.Drop(id)
	case cmdHelp:
		shellOpen(a.wnd.Hwnd(), repoURL+"#readme")
	case cmdUpdate:
		a.checkForUpdates()
	case cmdAbout:
		showAbout(a)
	}
}

// editing tells that there is a snip to work on, and no other is waited
// for.
func (a *App) editing() bool { return a.snip != nil && a.count == 0 }

// allowed tells whether a command can run in the state of the window.
func (a *App) allowed(id uint16) bool {
	switch {
	case a.busy:
		return false
	case id == cmdCancel:
		return a.count > 0 || a.view.drawing()
	case id == cmdExit, id == cmdHelp:
		return true
	case a.count > 0:
		return false
	case id == cmdUndo:
		return a.snip != nil && a.snip.CanUndo()
	case id == cmdRedo:
		return a.snip != nil && a.snip.CanRedo()
	case id == cmdSave, id == cmdCopy, id == cmdPen, id == cmdHighlighter, id == cmdEraser, id == cmdBlackOut,
		id == cmdCrop, id == cmdEdit, id >= cmdPenFirst && id <= cmdLast:
		return a.snip != nil
	}
	return true
}

// checked tells whether a command shows as being on: the tool that the
// mouse has, and what is chosen in a menu.
func (a *App) checked(id uint16) bool {
	switch {
	case id == cmdPen:
		return a.tool == toolPen
	case id == cmdHighlighter:
		return a.tool == toolHighlighter
	case id == cmdEraser:
		return a.tool == toolEraser
	case id == cmdBlackOut:
		return a.tool == toolBlackOut
	case id == cmdCrop:
		return a.tool == toolCrop
	case id >= cmdModeFirst && int(id-cmdModeFirst) < len(config.Modes):
		return config.Modes[id-cmdModeFirst] == a.cfg.Mode
	case id >= cmdDelayFirst && int(id-cmdDelayFirst) < len(config.Delays):
		return config.Delays[id-cmdDelayFirst] == a.cfg.Delay
	case id >= cmdPenFirst && int(id-cmdPenFirst) < len(config.Pens):
		return config.Pens[id-cmdPenFirst] == a.cfg.Pen
	case id >= cmdPenWidthFirst && int(id-cmdPenWidthFirst) < len(config.Widths):
		return config.Widths[id-cmdPenWidthFirst] == a.cfg.PenWidth
	case id >= cmdHighlightFirst && int(id-cmdHighlightFirst) < len(config.Highlights):
		return config.Highlights[id-cmdHighlightFirst] == a.cfg.Highlight
	case id >= cmdHighlightWidthFirst && int(id-cmdHighlightWidthFirst) < len(config.Widths):
		return config.Widths[id-cmdHighlightWidthFirst] == a.cfg.HighlightWidth
	}
	return false
}

// enableCommands greys the items of a menu that cannot run now and puts a
// mark at those that are on.
func (a *App) enableCommands(menu win.HMENU) {
	for id := cmdNew; id <= cmdLast; id++ {
		flags := uintptr(mfGrayed)
		if a.allowed(id) {
			flags = 0
		}
		procEnableMenuItem.Call(uintptr(menu), uintptr(id), flags)
		flags = 0
		if a.checked(id) && (id != cmdPen) {
			flags = mfChecked
		}
		procCheckMenuItem.Call(uintptr(menu), uintptr(id), flags)
	}
	// What is chosen of several, with a dot.
	for _, of := range chosenOf {
		for id := of[0]; id <= of[1]; id++ {
			if a.checked(id) {
				procCheckMenuRadioItem.Call(uintptr(menu), uintptr(of[0]), uintptr(of[1]), uintptr(id), 0)
			}
		}
	}
}

// delayText is a delay as the Delay menu shows it. The key of it is its
// last digit, which no other delay has.
func delayText(seconds int) string {
	switch seconds {
	case 0:
		return "&No Delay"
	case 1:
		return "&1 Second"
	}
	digits := strconv.Itoa(seconds)
	return digits[:len(digits)-1] + "&" + digits[len(digits)-1:] + " Seconds"
}

// dropMenu shows the menu of a toolbar button under it, and returns the
// command that is chosen, 0 for none.
func (a *App) dropMenu(id uint16, at win.POINT) uint16 {
	var menu win.HMENU
	switch id {
	case cmdMode:
		menu = menuOf(
			cmdModeFirst+0, "&Free-form Snip",
			cmdModeFirst+1, "&Rectangular Snip",
			cmdModeFirst+2, "&Window Snip",
			cmdModeFirst+3, "Full-&screen Snip")
	case cmdDelay:
		var items []any
		for i, seconds := range config.Delays {
			items = append(items, cmdDelayFirst+uint16(i), delayText(seconds))
		}
		menu = menuOf(items...)
	case cmdPen:
		menu = penMenu()
	case cmdHighlighter:
		menu = highlighterMenu()
	default:
		return 0
	}
	defer menu.DestroyMenu()
	a.enableCommands(menu)
	cmd, _ := menu.TrackPopupMenu(co.TPM_RETURNCMD, int(at.X), int(at.Y), a.wnd.Hwnd())
	return uint16(cmd)
}

// contextMenu shows the menu of the snip, which the right mouse button
// asks for, at a place on the screen, and runs what is chosen.
func (a *App) contextMenu(at win.POINT) {
	menu := menuOf(
		cmdCopy, "&Copy\tCtrl+C",
		cmdSave, "Save &As...\tCtrl+S",
		nil,
		cmdUndo, "&Undo\tCtrl+Z",
		cmdRedo, "&Redo\tCtrl+Y",
		nil,
		penMenu(), "&Pen",
		highlighterMenu(), "&Highlighter",
		cmdEraser, "&Eraser",
		cmdBlackOut, "&Black Out",
		cmdCrop, "Cr&op",
		nil,
		cmdEdit, "Edit &with "+editorName)
	a.enableCommands(menu)
	cmd, _ := menu.TrackPopupMenu(co.TPM_RETURNCMD|co.TPM_RIGHTBUTTON, int(at.X), int(at.Y), a.wnd.Hwnd())
	menu.DestroyMenu()
	if cmd != 0 {
		a.command(uint16(cmd))
	}
}

// ---- taking a snip ----

// newSnip takes a snip, after the delay that is set.
func (a *App) newSnip() {
	if a.busy || a.count > 0 {
		return
	}
	a.view.cancel()
	if a.cfg.Delay == 0 {
		a.shoot()
		return
	}
	// The window stays while the seconds go by, to cancel in, and tells
	// how many are left.
	a.count = a.cfg.Delay
	a.wnd.Hwnd().SetTimer(timerCount, 1000)
	a.update()
}

// tick is a second of the delay that went by.
func (a *App) tick() {
	if a.count == 0 {
		return
	}
	if a.count--; a.count > 0 {
		a.update()
		return
	}
	a.wnd.Hwnd().KillTimer(timerCount)
	a.shoot()
}

// cancel gives up the snip that is waited for, or else what is being drawn
// on the snip.
func (a *App) cancel() {
	if a.count == 0 {
		a.view.cancel()
		return
	}
	a.count = 0
	a.wnd.Hwnd().KillTimer(timerCount)
	a.update()
}

// countText tells how long it is until the snip is taken.
func (a *App) countText() string {
	if a.count == 1 {
		return "The snip is taken in 1 second."
	}
	return fmt.Sprintf("The snip is taken in %d seconds.", a.count)
}

// animate turns the fading in and out of the window on or off. Hidden
// without it the window is off the screen at once, and not half there in
// the snip.
func (a *App) animate(on bool) {
	off := uint32(boolArg(!on))
	procDwmSetWindowAttr.Call(uintptr(a.wnd.Hwnd()), 3, uintptr(unsafe.Pointer(&off)), 4) // DWMWA_TRANSITIONS_FORCEDISABLED
}

// shoot takes the window off the screen. The snip is taken a moment later,
// when the screen is drawn without it.
func (a *App) shoot() {
	h := a.wnd.Hwnd()
	a.busy = true
	a.animate(false)
	h.ShowWindow(co.SW_HIDE)
	h.SetTimer(timerShoot, shootAfter)
}

// take copies the screens, lets the user mark what to snip, and shows the
// window again with the snip.
func (a *App) take() {
	h := a.wnd.Hwnd()
	h.KillTimer(timerShoot)
	if !a.busy {
		return
	}
	procDwmFlush.Call() // wait for what is drawn to be on the screen
	area := screen.Virtual()
	shot := screen.Capture(area)
	var img *image.RGBA
	switch {
	case shot == nil:
	case a.cfg.Mode == config.ModeFull:
		img = shot
	default:
		img = a.selectArea(shot, area.Min, screen.Windows())
	}
	a.busy = false

	if a.opts.Clip {
		// Only the clipboard was asked for.
		if img != nil {
			copyImage(h, img)
		}
		h.DestroyWindow()
		return
	}
	if h.IsIconic() {
		h.ShowWindow(co.SW_RESTORE)
	} else {
		h.ShowWindow(co.SW_SHOW)
	}
	a.animate(true)
	// In front of the window that was in front while this one was hidden.
	h.SetWindowPos(win.HWND(0), win.POINT{}, win.SIZE{}, co.SWP_NOMOVE|co.SWP_NOSIZE) // HWND_TOP
	h.SetForegroundWindow()
	switch {
	case shot == nil:
		a.update()
		h.MessageBox("The screen could not be copied.", appName, co.MB_ICONEXCLAMATION)
	case img == nil: // cancelled: the window is as it was
		a.update()
	default:
		a.setSnip(img)
		if a.cfg.Copy {
			a.copy()
		}
	}
}

// setSnip makes a picture the snip of the window, which takes its size.
func (a *App) setSnip(img *image.RGBA) {
	a.snip = snip.New(img)
	a.path, a.dirty = "", true
	a.view.Show(a.snip.Image())
	a.update()
	a.fit()
}

// ---- the snip ----

// changed shows the snip after something was drawn on it or taken off it.
func (a *App) changed() {
	a.dirty = true
	a.redraw()
}

// redraw shows the snip as it is. A snip that was cropped, or that is no
// longer, has another size, which the window takes.
func (a *App) redraw() {
	if a.snip != nil && a.view.Refresh(a.snip.Image()) {
		a.fit()
	}
}

func (a *App) setTool(t tool) {
	a.view.cancel()
	if t == toolCrop && a.tool != toolCrop {
		a.back = a.tool
	}
	a.tool = t
	invalidate(a.bar.Hwnd())
}

// penColor is the colour of the pen that is chosen.
func (a *App) penColor() color.RGBA { return penColors[a.cfg.Pen] }

// penWidth is the width of the line of the pen, in pixels: wider on a
// screen with more of them.
func (a *App) penWidth() int { return int(a.px(penWidths[a.cfg.PenWidth])) }

// highlightColor is the colour of the highlighter that is chosen.
func (a *App) highlightColor() color.RGBA { return highlightColors[a.cfg.Highlight] }

// highlightWidth is the width of the line of the highlighter, in pixels.
func (a *App) highlightWidth() int { return int(a.px(highlightWidths[a.cfg.HighlightWidth])) }

// copy puts the snip on the clipboard, as it is shown.
func (a *App) copy() {
	if a.snip == nil {
		return
	}
	if err := copyImage(a.wnd.Hwnd(), a.snip.Image()); err != nil {
		a.wnd.Hwnd().MessageBox("The snip could not be copied.\n\n"+err.Error(), appName, co.MB_ICONEXCLAMATION)
	}
}

// ---- window ----

// px is a size of 96 dots per inch at the scale of the window's screen.
func (a *App) px(n int) int32 { return int32(n * a.dpi / 96) }

// setDpi takes over the scale of the screen the window is on.
func (a *App) setDpi(dpi int) {
	if dpi < 96 {
		dpi = 96
	}
	a.dpi = dpi
	lf := messageFont() // at the scale of the main screen
	lf.Height = lf.Height * int32(dpi) / int32(ui.DpiY(96))
	old := a.font
	a.font = createFont(&lf)
	deleteObject(old)
	clearIcons()
	a.layout()
}

// layout places the toolbar and the snip.
func (a *App) layout() {
	h := a.wnd.Hwnd()
	if h == 0 || a.bar.Hwnd() == 0 || a.view.Hwnd() == 0 {
		return
	}
	rc, _ := h.GetClientRect()
	top := a.bar.Height()
	move(a.bar.Hwnd(), 0, 0, rc.Right, top)
	move(a.view.Hwnd(), 0, top, rc.Right, rc.Bottom-top)
	a.bar.Layout()
}

// frameSize is what the window is wider and higher than what is in it:
// its borders, its title bar and its menu bar.
func (a *App) frameSize() (int32, int32) {
	h := a.wnd.Hwnd()
	wr, _ := h.GetWindowRect()
	cr, _ := h.GetClientRect()
	return wr.Right - wr.Left - cr.Right, wr.Bottom - wr.Top - cr.Bottom
}

// fit gives the window the size of what it shows: the toolbar with the
// snip under it, or with the instruction text before there is a snip. A
// snip that is larger than the screen gets scroll bars.
func (a *App) fit() {
	h := a.wnd.Hwnd()
	a.layout()
	if h.IsZoomed() || h.IsIconic() {
		return
	}
	w, hgt := a.view.Size()
	if a.snip == nil && !a.cfg.HideHint {
		hgt = a.px(52)
	}
	fw, fh := a.frameSize()
	wr, _ := h.GetWindowRect()
	work := workArea(wr)
	w = min(max(w, a.bar.Width())+fw, work.Right-work.Left)
	hgt = min(a.bar.Height()+hgt+fh, work.Bottom-work.Top)
	h.SetWindowPos(0, win.POINT{}, win.SIZE{Cx: w, Cy: hgt}, co.SWP_NOMOVE|co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	keepOnScreen(h)
}

// place puts the window, which is still hidden, where it was, or in the
// middle of the screen the first time.
func (a *App) place() {
	h := a.wnd.Hwnd()
	wr, _ := h.GetWindowRect()
	at := win.POINT{X: int32(a.cfg.X), Y: int32(a.cfg.Y)}
	if !a.cfg.Placed {
		work := workArea(wr)
		at = win.POINT{X: (work.Left + work.Right - (wr.Right - wr.Left)) / 2, Y: work.Top + (work.Bottom-work.Top)/4}
	}
	h.SetWindowPos(0, at, win.SIZE{}, co.SWP_NOSIZE|co.SWP_NOZORDER|co.SWP_NOACTIVATE)
	keepOnScreen(h)
}

// showCommand tells how the window appears: as a shortcut asks, and not at
// all when only the clipboard is asked for.
func (a *App) showCommand() co.SW {
	if a.opts.Clip {
		return co.SW_HIDE
	}
	show := co.SW_SHOWNORMAL
	var si syscall.StartupInfo
	if syscall.GetStartupInfo(&si) == nil && si.Flags&1 != 0 { // STARTF_USESHOWWINDOW
		switch co.SW(si.ShowWindow) {
		case co.SW_SHOWMINIMIZED, co.SW_SHOWMAXIMIZED, co.SW_MINIMIZE, co.SW_SHOWMINNOACTIVE:
			show = co.SW(si.ShowWindow)
		}
	}
	return show
}

func (a *App) saveSettings() {
	h := a.wnd.Hwnd()
	if wp, err := h.GetWindowPlacement(); err == nil && !a.opts.Clip {
		a.cfg.X, a.cfg.Y, a.cfg.Placed = int(wp.RcNormalPosition.Left), int(wp.RcNormalPosition.Top), true
	}
	a.keepSettings()
}

// keepSettings writes the settings to their file. The demo does not: it
// runs with the settings of a first run and leaves those of the user alone.
func (a *App) keepSettings() {
	if !a.opts.Demo {
		a.cfg.Save(a.cfgDir)
	}
}

// update refreshes the title, the toolbar and the text, where they
// changed.
func (a *App) update() {
	title := appName
	switch {
	case a.count > 0:
		title = fmt.Sprintf("Snip in %d - %s", a.count, appName)
	case a.snip != nil && a.path != "":
		title = filepath.Base(a.path) + " - " + appName
	}
	if title != a.title {
		a.title = title
		a.wnd.Hwnd().SetWindowText(title)
	}
	a.bar.Layout()
	if a.snip == nil {
		invalidate(a.view.Hwnd())
	}
}
