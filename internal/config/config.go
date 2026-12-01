// Package config keeps the settings of snip4win in
// %APPDATA%\snip4win\settings.json.
package config

import (
	"encoding/json"
	"image/color"
	"os"
	"path/filepath"
	"slices"
)

// The kinds of snips.
const (
	ModeFree   = "free"   // what is inside a line that is drawn around it
	ModeRect   = "rect"   // a rectangle
	ModeWindow = "window" // a window
	ModeFull   = "full"   // all screens
)

// Modes lists the kinds of snips, in the order of the Mode menu.
var Modes = []string{ModeFree, ModeRect, ModeWindow, ModeFull}

// Delays lists the waits before a snip, in seconds, in the order of the
// Delay menu.
var Delays = []int{0, 1, 2, 3, 5, 10}

// The pens.
const (
	PenRed    = "red"
	PenBlue   = "blue"
	PenBlack  = "black"
	PenCustom = "custom"
)

// Pens lists the pens, in the order of the Pen menu.
var Pens = []string{PenRed, PenBlue, PenBlack, PenCustom}

// The colours of the highlighter.
const (
	HighlightYellow = "yellow"
	HighlightGreen  = "green"
	HighlightBlue   = "blue"
	HighlightPink   = "pink"
	HighlightOrange = "orange"
)

// Highlights lists the colours of the highlighter, in the order of its menu.
var Highlights = []string{HighlightYellow, HighlightGreen, HighlightBlue, HighlightPink, HighlightOrange}

// The widths of the line of the custom pen and of the highlighter.
const (
	WidthFine   = "fine"
	WidthMedium = "medium"
	WidthThick  = "thick"
)

// Widths lists the widths of a line, the thinnest first.
var Widths = []string{WidthFine, WidthMedium, WidthThick}

// Color is a colour with its name.
type Color struct {
	Name string // as it is shown
	RGB  color.RGBA
}

// Colors lists the colours of the custom pen and of the selection ink. A
// colour is kept in the settings by its name.
var Colors = []Color{
	{"Black", color.RGBA{0x00, 0x00, 0x00, 0xFF}},
	{"White", color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}},
	{"Gray", color.RGBA{0x80, 0x80, 0x80, 0xFF}},
	{"Red", color.RGBA{0xFF, 0x00, 0x00, 0xFF}},
	{"Orange", color.RGBA{0xFF, 0x8C, 0x00, 0xFF}},
	{"Yellow", color.RGBA{0xFF, 0xFF, 0x00, 0xFF}},
	{"Lime", color.RGBA{0x00, 0xFF, 0x00, 0xFF}},
	{"Green", color.RGBA{0x00, 0x80, 0x00, 0xFF}},
	{"Teal", color.RGBA{0x00, 0x80, 0x80, 0xFF}},
	{"Aqua", color.RGBA{0x00, 0xFF, 0xFF, 0xFF}},
	{"Blue", color.RGBA{0x00, 0x00, 0xFF, 0xFF}},
	{"Navy", color.RGBA{0x00, 0x00, 0x80, 0xFF}},
	{"Purple", color.RGBA{0x80, 0x00, 0x80, 0xFF}},
	{"Magenta", color.RGBA{0xFF, 0x00, 0xFF, 0xFF}},
}

// ColorIndex returns the place of a colour in Colors, and -1 for a name
// that is not in it.
func ColorIndex(name string) int {
	for i, c := range Colors {
		if c.Name == name {
			return i
		}
	}
	return -1
}

// ColorOf returns the colour of a name, and red for a name that is not in
// Colors.
func ColorOf(name string) color.RGBA {
	if i := ColorIndex(name); i >= 0 {
		return Colors[i].RGB
	}
	return Colors[ColorIndex("Red")].RGB
}

// Settings is everything that is remembered between runs.
type Settings struct {
	Mode  string `json:"mode"`
	Delay int    `json:"delay"` // seconds before the snip is taken

	Pen         string `json:"pen"`
	CustomColor string `json:"customColor"`
	CustomWidth string `json:"customWidth"`

	Highlight      string `json:"highlight"`      // the colour of the highlighter
	HighlightWidth string `json:"highlightWidth"` // the width of its line

	HideHint bool   `json:"hideHint"` // no instruction text
	Copy     bool   `json:"copy"`     // every snip goes to the clipboard
	Prompt   bool   `json:"prompt"`   // ask to save a snip before exiting
	Overlay  bool   `json:"overlay"`  // the screen turns pale while a snip is taken
	InkColor string `json:"inkColor"` // of the line around what is selected
	ShowInk  bool   `json:"showInk"`  // that line is on the snip too

	SaveDir string `json:"saveDir"` // the folder of the last file
	Format  string `json:"format"`  // the format of the last file, "png" or "jpeg"

	// Where the window was, when Placed is set.
	X      int  `json:"x"`
	Y      int  `json:"y"`
	Placed bool `json:"placed"`
}

// Default returns the settings of a first run.
func Default() *Settings {
	return &Settings{
		Mode: ModeRect, Pen: PenRed, CustomColor: "Green", CustomWidth: WidthMedium,
		Highlight: HighlightYellow, HighlightWidth: WidthMedium,
		Copy: true, Prompt: true, Overlay: true, InkColor: "Red", Format: "png",
	}
}

// Dir returns the folder of the settings file.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "snip4win"), nil
}

// Load reads the settings; without a readable file it returns the defaults.
func Load(dir string) *Settings {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		return s
	}
	if json.Unmarshal(data, s) != nil {
		return Default()
	}
	s.Check()
	return s
}

func oneOf(value string, list []string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

// Check replaces values that make no sense by the defaults.
func (s *Settings) Check() {
	d := Default()
	if !oneOf(s.Mode, Modes) {
		s.Mode = d.Mode
	}
	if !slices.Contains(Delays, s.Delay) {
		s.Delay = d.Delay
	}
	if !oneOf(s.Pen, Pens) {
		s.Pen = d.Pen
	}
	if ColorIndex(s.CustomColor) < 0 {
		s.CustomColor = d.CustomColor
	}
	if !oneOf(s.CustomWidth, Widths) {
		s.CustomWidth = d.CustomWidth
	}
	if !oneOf(s.Highlight, Highlights) {
		s.Highlight = d.Highlight
	}
	if !oneOf(s.HighlightWidth, Widths) {
		s.HighlightWidth = d.HighlightWidth
	}
	if ColorIndex(s.InkColor) < 0 {
		s.InkColor = d.InkColor
	}
	if s.Format != "png" && s.Format != "jpeg" {
		s.Format = d.Format
	}
}

// Save writes the settings.
func (s *Settings) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "settings.json"))
}
