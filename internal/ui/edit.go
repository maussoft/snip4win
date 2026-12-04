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

// send starts paint4win and writes the snip to its standard input, as a PNG
// file. The writing is done in the background: it waits for paint4win to
// read.
func (a *App) send(exe string) error {
	data, err := snip.Encode(a.snip.Image(), snip.FormatPNG)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, "-")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	a.sending.Add(1)
	go func() {
		defer a.sending.Done()
		in.Write(data) // fails when paint4win is closed before it read all
		in.Close()
		cmd.Process.Release()
	}()
	return nil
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
