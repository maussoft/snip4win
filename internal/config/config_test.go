package config

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndLoad(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sub")
	if got := Load(dir); *got != *Default() {
		t.Fatalf("without a file: %+v", got)
	}
	s := Default()
	s.Mode, s.Delay, s.Pen, s.CustomColor, s.CustomWidth = ModeWindow, 3, PenCustom, "Navy", WidthThick
	s.Highlight, s.HighlightWidth = HighlightPink, WidthFine
	s.HideHint, s.Copy, s.Prompt, s.Overlay, s.InkColor, s.ShowInk = true, false, false, false, "Blue", true
	s.SaveDir, s.Format, s.X, s.Y, s.Placed = `C:\Users\me\Pictures`, "jpeg", 40, -30, true
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if got := Load(dir); *got != *s {
		t.Fatalf("got %+v, want %+v", got, s)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte("{broken"), 0o600)
	if got := Load(dir); *got != *Default() {
		t.Fatalf("with a broken file: %+v", got)
	}
	os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"delay":2}`), 0o600)
	if got := Load(dir); got.Mode != ModeRect || !got.Copy || !got.Prompt || !got.Overlay || got.Delay != 2 {
		t.Fatalf("with a partial file: %+v", got)
	}
	// Values that make no sense give way to the defaults, and so does a
	// delay that is not in the menu.
	os.WriteFile(filepath.Join(dir, "settings.json"),
		[]byte(`{"mode":"moon","delay":4,"pen":"gold","customColor":"Mauve","customWidth":"huge","highlight":"mud","highlightWidth":"vast","inkColor":"","format":"gif"}`), 0o600)
	got, d := Load(dir), Default()
	got.Placed, got.X, got.Y = d.Placed, d.X, d.Y
	if *got != *d {
		t.Fatalf("with a strange file: %+v", got)
	}
}

func TestColors(t *testing.T) {
	if got := ColorOf("Blue"); got != (color.RGBA{0, 0, 0xFF, 0xFF}) {
		t.Errorf("Blue is %v", got)
	}
	if got := ColorOf("nothing"); got != (color.RGBA{0xFF, 0, 0, 0xFF}) {
		t.Errorf("an unknown colour is %v, want red", got)
	}
	seen := map[string]bool{}
	for i, c := range Colors {
		if seen[c.Name] || ColorIndex(c.Name) != i || c.RGB.A != 0xFF {
			t.Errorf("colour %d: %+v", i, c)
		}
		seen[c.Name] = true
	}
	d := Default()
	if ColorIndex(d.CustomColor) < 0 || ColorIndex(d.InkColor) < 0 {
		t.Errorf("the default colours are not in the list: %+v", d)
	}
}
