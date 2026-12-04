//go:build windows

package ui

// Edit opens the snip in paint4win, where the Snipping Tool has "Edit with
// Paint 3D".

import (
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/mevdschee/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/co"
	"golang.org/x/sys/windows/registry"
)

const (
	editorName = "paint4win"
	editorURL  = "https://github.com/mevdschee/paint4win"
)

// findEditor returns the exe of paint4win, or "" when it is not installed.
// Its installer registers it for the Run box.
func findEditor() string {
	key, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\App Paths\`+editorName+".exe", registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	exe, _, err := key.GetStringValue("")
	if err != nil {
		return ""
	}
	exe = strings.Trim(exe, `"`)
	if fi, err := os.Stat(exe); err != nil || !fi.Mode().IsRegular() {
		return ""
	}
	return exe
}

// edit opens the snip in paint4win, as it is shown. When paint4win is not
// installed it offers the download page.
func (a *App) edit() {
	if a.snip == nil {
		return
	}
	h := a.wnd.Hwnd()
	exe := findEditor()
	if exe == "" {
		ret, _ := h.MessageBox(editorName+" is recommended for editing screenshots, but it is not installed.\n\nOpen the download page?",
			appName, co.MB_YESNO|co.MB_ICONINFORMATION)
		if ret == co.ID_YES {
			shellOpen(h, editorURL+"/releases/latest")
		}
		return
	}
	restore := waitCursor()
	err := a.send(exe)
	restore()
	if err != nil {
		h.MessageBox("The snip could not be opened in "+editorName+".\n\n"+reason(err), appName, co.MB_ICONEXCLAMATION)
	}
}

// wmSent tells that paint4win has the snip.
const wmSent = co.WM(wmUser + 101)

// send starts paint4win and writes the snip to its standard input, as a PNG
// file. The writing is done in the background: it waits for paint4win to
// read. Once it has read all of it the window closes, see closeSent.
func (a *App) send(exe string) error {
	data, err := snip.Encode(a.snip.Image(), snip.FormatPNG)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-")
	out, in, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stdin = out
	err = cmd.Start()
	out.Close() // paint4win has its own
	if err != nil {
		in.Close()
		return err
	}
	cmd.Process.Release()
	h := a.wnd.Hwnd()
	a.sent = a.snip
	a.sending.Add(1)
	go func() {
		defer a.sending.Done()
		// Both fail when paint4win is closed before it read all. Sync waits
		// until the last of it is read, and not only in the pipe.
		_, err := in.Write(data)
		if err == nil {
			err = in.Sync()
		}
		in.Close()
		if err == nil {
			h.PostMessage(wmSent, 0, 0)
		}
	}()
	return nil
}

// closeSent closes the window once paint4win has the snip, without asking
// to save it: it goes on there. The window stays when it has something else
// to do by now: another snip, or a dialog that is open.
func (a *App) closeSent() {
	h := a.wnd.Hwnd()
	enabled, _, _ := procIsWindowEnabled.Call(uintptr(h)) // not under a dialog
	if a.busy || a.count > 0 || a.snip != a.sent || enabled == 0 {
		return
	}
	a.dirty = false
	h.PostMessage(co.WM_CLOSE, 0, 0)
}

// finishSending gives paint4win the time to read a snip, when snip4win is
// closed right after Edit. It does not wait forever: a paint4win that does
// not know "-" never reads.
func (a *App) finishSending() {
	done := make(chan struct{})
	go func() {
		a.sending.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
	}
}
