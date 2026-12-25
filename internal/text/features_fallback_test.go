package text

import (
	_ "embed"
	"testing"
)

// Go Regular's 0-9, : and /, with a tnum GSUB lookup that substitutes .notdef
// (glyph 0) for every digit, matching broken converted fonts (#1547).
//
//go:embed testdata/tnum_notdef.ttf
var tnumNotdefTTF []byte

func TestLayoutDropsFeaturesThatSubstituteNotdef(t *testing.T) {
	const family = "MyGo Test Broken Tnum"
	s := newSystem()
	if err := s.RegisterFont(tnumNotdefTTF, family); err != nil {
		t.Fatal(err)
	}
	l := s.Layout(Params{
		Text:  "01:23 / 45:67",
		Style: Style{Size: 16, Family: family, Features: "tnum"},
	})
	if l.Params.Style.Features != "tnum" {
		t.Errorf("Params.Style.Features = %q, want tnum preserved", l.Params.Style.Features)
	}
	if got := missingGlyphs(l); got != 0 {
		t.Errorf("missingGlyphs = %d, want 0 (layout should retry without broken tnum)", got)
	}
	// Verify that layoutOnce with tnum alone did indeed trigger .notdef so the test is meaningful.
	s.mu.Lock()
	raw := s.layoutOnce(Params{
		Text:  "01:23 / 45:67",
		Style: Style{Size: 16, Family: family, Features: "tnum"},
	})
	s.mu.Unlock()
	if got := missingGlyphs(&raw.layout); got == 0 {
		t.Fatalf("expected raw tnum layout to have .notdef glyphs, got 0")
	}
}
