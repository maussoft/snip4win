//go:build windows

package ui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/maussoft/snip4win/internal/diag"
	"github.com/maussoft/snip4win/internal/snip"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/win"
	"github.com/rodrigocfd/windigo/x/cosh"
	"github.com/rodrigocfd/windigo/x/winsh"
	"golang.org/x/sys/windows"
)

// defaultName is the name of a snip that was not saved before, as in the
// Snipping Tool.
const defaultName = "Capture"

// The kinds of files in the dialog, in its order.
var fileTypes = []struct{ format, name, spec, ext string }{
	{snip.FormatPNG, "Portable Network Graphic file (PNG)", "*.png", "png"},
	{snip.FormatJPEG, "JPEG file", "*.jpg;*.jpeg", "jpg"},
}

// confirmSave asks what to do with a snip that is not saved, when the
// settings say to ask. It returns false when the user cancels, or when
// saving fails.
func (a *App) confirmSave() bool {
	if !a.dirty || a.snip == nil || !a.cfg.Prompt {
		return true
	}
	const question = "Do you want to save changes to the snip?"
	const idSave, idDont = 100, 101
	ret, err := win.TaskDialogIndirect(&win.TASKDIALOGCONFIG{
		HwndParent:      a.wnd.Hwnd(),
		Flags:           co.TDF_ALLOW_DIALOG_CANCELLATION | co.TDF_POSITION_RELATIVE_TO_WINDOW,
		WindowTitle:     appName,
		MainInstruction: question,
		Buttons: []win.TASKDIALOG_BUTTON{
			{Id: idSave, Text: "&Save"},
			{Id: idDont, Text: "Do&n't Save"},
			{Id: co.ID_CANCEL, Text: "Cancel"},
		},
		DefaultButtonId: idSave,
	})
	if err != nil { // no task dialogs: the plain question
		ret, _ = a.wnd.Hwnd().MessageBox(question, appName, co.MB_YESNOCANCEL|co.MB_ICONEXCLAMATION)
		switch ret {
		case co.ID_YES:
			ret = idSave
		case co.ID_NO:
			ret = idDont
		}
	}
	switch ret {
	case idSave:
		return a.save()
	case idDont:
		return true
	}
	return false
}

// save asks for a file and saves the snip in it, as it is shown.
func (a *App) save() bool {
	if a.snip == nil {
		return false
	}
	name := a.path
	if name == "" {
		name = filepath.Join(a.cfg.SaveDir, defaultName)
	}
	format := a.cfg.Format
	if a.path != "" {
		format = snip.FormatOf(a.path)
	}
	path, ok := saveDialog(a.wnd.Hwnd(), name, format)
	if !ok {
		return false
	}
	return a.write(path)
}

// write saves the snip in a file, in the format that goes with its name.
// The snip goes to a temporary file next to it first, which then replaces
// it. So a file that exists is not lost when writing fails, and nothing of
// a file that was there is left in the new one.
func (a *App) write(path string) bool {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	format := snip.FormatOf(path)
	logged := diag.File("save", path)
	restore := waitCursor()
	data, err := snip.Encode(a.snip.Image(), format)
	if err == nil {
		tmp := path + ".snip4win.tmp"
		if err = os.WriteFile(tmp, data, 0o644); err == nil {
			err = replaceFile(tmp, path)
		}
		if err != nil {
			os.Remove(tmp)
		}
	}
	restore()
	logged(err)
	if err != nil {
		a.wnd.Hwnd().MessageBox("Cannot save "+path+".\n\n"+reason(err), appName, co.MB_ICONEXCLAMATION)
		return false
	}
	a.path, a.dirty = path, false
	a.cfg.SaveDir, a.cfg.Format = filepath.Dir(path), format
	a.keepSettings()
	a.update()
	return true
}

// reason tells why a file could not be written, without its name.
func reason(err error) string {
	if pe, ok := err.(*os.PathError); ok {
		return pe.Err.Error()
	}
	if le, ok := err.(*os.LinkError); ok {
		return le.Err.Error()
	}
	return err.Error()
}

// replaceFile moves tmp over path.
func replaceFile(tmp, path string) error {
	t, err := windows.UTF16PtrFromString(tmp)
	if err != nil {
		return err
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(t, p, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return &os.PathError{Op: "write", Path: path, Err: err}
	}
	return nil
}

// saveDialog shows the dialog to save a snip, with the name and the folder
// of current and the kind of file of a format.
func saveDialog(owner win.HWND, current, format string) (string, bool) {
	rel := win.NewOleReleaser()
	defer rel.Release()
	var dlg *winsh.IFileSaveDialog
	if err := win.CoCreateInstance(rel, &cosh.CLSID_FileSaveDialog, nil, co.CLSCTX_INPROC_SERVER, &dlg); err != nil {
		return "", false
	}
	opts, _ := dlg.GetOptions()
	dlg.SetOptions(opts | cosh.FOS_FORCEFILESYSTEM | cosh.FOS_OVERWRITEPROMPT)
	var specs []winsh.COMDLG_FILTERSPEC
	index := 1
	for i, t := range fileTypes {
		specs = append(specs, winsh.COMDLG_FILTERSPEC{Name: t.name + " (" + t.spec + ")", Spec: t.spec})
		if t.format == format {
			index = i + 1
		}
	}
	dlg.SetFileTypes(specs)
	dlg.SetFileTypeIndex(index)
	// The dialog adds the ending of the kind of file that is chosen.
	dlg.SetDefaultExtension(fileTypes[index-1].ext)
	dlg.SetFileName(filepath.Base(strings.TrimSuffix(current, filepath.Ext(current))))
	if dir := filepath.Dir(current); dir != "." && dir != "" {
		var folder *winsh.IShellItem
		if winsh.SHCreateItemFromParsingName(rel, dir, &folder) == nil {
			dlg.SetFolder(folder)
		}
	}
	if ok, _ := dlg.Show(owner); !ok {
		return "", false
	}
	item, err := dlg.GetResult(rel)
	if err != nil {
		return "", false
	}
	path, err := item.GetDisplayName(cosh.SIGDN_FILESYSPATH)
	return path, err == nil && path != ""
}
