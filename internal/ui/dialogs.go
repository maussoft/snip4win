//go:build windows

package ui

import (
	"github.com/mevdschee/snip4win/internal/config"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
)

func label(parent ui.Parent, text string, x, y, cx int) *ui.Static {
	return ui.NewStatic(parent, ui.OptsStatic().Text(text).Position(ui.Dpi(x, y+3)).Size(ui.Dpi(cx, 20)))
}

func okCancel(wnd *ui.Modal, x, y int) (*ui.Button, *ui.Button) {
	ok := ui.NewButton(wnd, ui.OptsButton().Text("OK").Position(ui.Dpi(x, y)).
		CtrlId(uint16(co.ID_OK)).CtrlStyle(co.BS_DEFPUSHBUTTON))
	cancel := ui.NewButton(wnd, ui.OptsButton().Text("Cancel").Position(ui.Dpi(x+96, y)).
		CtrlId(uint16(co.ID_CANCEL)))
	cancel.On().BnClicked(func() { closeModal(wnd) })
	return ok, cancel
}

// checkBox makes a check box with a label. In dark mode the label is a
// separate text (a themed check box draws its text black, also in dark
// mode); clicking it toggles the box.
func checkBox(parent ui.Parent, text string, x, y, cx int, checked bool) *ui.CheckBox {
	state := co.BST_UNCHECKED
	if checked {
		state = co.BST_CHECKED
	}
	if !darkMode {
		return ui.NewCheckBox(parent, ui.OptsCheckBox().Text(text).Position(ui.Dpi(x, y+2)).Size(ui.Dpi(cx, 20)).State(state))
	}
	box := ui.NewCheckBox(parent, ui.OptsCheckBox().Position(ui.Dpi(x, y+2)).Size(ui.Dpi(18, 20)).State(state))
	lbl := ui.NewStatic(parent, ui.OptsStatic().Text(text).Position(ui.Dpi(x+19, y+4)).Size(ui.Dpi(cx-19, 18)).
		CtrlStyle(co.SS_LEFT|co.SS_NOTIFY))
	lbl.On().StnClicked(func() {
		if r, _, _ := procIsWindowEnabled.Call(uintptr(box.Hwnd())); r != 0 {
			box.SetCheckAndTrigger(!box.IsChecked())
		}
	})
	return box
}

// colorNames lists the names of the colours that can be chosen.
func colorNames() []string {
	names := make([]string, len(config.Colors))
	for i, c := range config.Colors {
		names[i] = c.Name
	}
	return names
}

func indexOf(list []string, value string) int {
	for i, v := range list {
		if v == value {
			return i
		}
	}
	return 0
}

// pick returns what is selected in a list of a combo box.
func pick(list []string, selected int) string {
	return list[max(0, min(selected, len(list)-1))]
}

// showOptions shows the options, which are those of the Snipping Tool.
func (a *App) showOptions() {
	wnd := newModal(a.wnd, ui.OptsModal().Title("Options").Size(ui.Dpi(400, 244)))
	const lx, cx = 14, 372
	hide := checkBox(wnd, "&Hide instruction text", lx, 12, cx, a.cfg.HideHint)
	copies := checkBox(wnd, "&Always copy snips to the Clipboard", lx, 38, cx, a.cfg.Copy)
	prompt := checkBox(wnd, "&Prompt to save snips before exiting", lx, 64, cx, a.cfg.Prompt)
	overlay := checkBox(wnd, "Show screen &overlay when "+appName+" is active", lx, 90, cx, a.cfg.Overlay)
	label(wnd, "&Ink color", lx, 128, 96)
	names := colorNames()
	ink := ui.NewComboBox(wnd, ui.OptsComboBox().Position(ui.Dpi(114, 128)).Width(ui.DpiX(160)).
		Texts(names...).Select(indexOf(names, a.cfg.InkColor)))
	show := checkBox(wnd, "&Show selection ink after snips are captured", lx, 162, cx, a.cfg.ShowInk)
	ok, _ := okCancel(wnd, 194, 204)
	ok.On().BnClicked(func() {
		before := a.cfg.HideHint
		a.cfg.HideHint, a.cfg.Copy, a.cfg.Prompt = hide.IsChecked(), copies.IsChecked(), prompt.IsChecked()
		a.cfg.Overlay, a.cfg.ShowInk = overlay.IsChecked(), show.IsChecked()
		a.cfg.InkColor = pick(names, ink.SelectedIndex())
		a.keepSettings()
		closeModal(wnd)
		if a.snip == nil && before != a.cfg.HideHint {
			a.fit() // the text came or went
		}
	})
	wnd.ShowModal()
}
