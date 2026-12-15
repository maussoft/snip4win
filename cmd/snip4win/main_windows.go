// Command snip4win snips a part of the screen, to draw on, copy and save,
// like the Snipping Tool of Windows did.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/snip4win/internal/diag"
	"github.com/maussoft/snip4win/internal/ui"
	"github.com/maussoft/snip4win/internal/update"
	"github.com/rodrigocfd/windigo/co"
	wui "github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	runtime.LockOSThread() // the Win32 GUI is single-threaded
	diag.Start("snip4win", version, update.Verify)

	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "snip4win", "snip4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()

	// COM is needed for the file dialog.
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE)
	defer win.CoUninitialize()

	diag.Exit(ui.Run(version, parseArgs(os.Args[1:])))
}

// parseArgs reads the command line. "/clip" takes a snip, puts it on the
// clipboard and exits, without the window, which is for a shortcut with a
// key of its own. "--demo" opens with a snip that is made up, for
// screenshots of snip4win itself.
func parseArgs(args []string) (opts ui.Options) {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "/") && !strings.HasPrefix(arg, "-") {
			continue
		}
		switch strings.ToLower(strings.TrimLeft(arg, "/-")) {
		case "clip":
			opts.Clip = true
		case "demo":
			opts.Demo = true
		}
	}
	return opts
}
