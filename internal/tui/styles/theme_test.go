package styles

import (
	"image/color"
	"testing"
)

func TestByNameRoundtrip(t *testing.T) {
	for _, name := range Names() {
		theme, ok := ByName(name)
		if !ok {
			t.Fatalf("ByName(%q) returned ok=false", name)
		}
		if theme.Name != name {
			t.Fatalf("ByName(%q).Name = %q, want %q", name, theme.Name, name)
		}
	}
}

func TestByNameUnknownReturnsFalse(t *testing.T) {
	if theme, ok := ByName("does-not-exist"); ok {
		t.Fatalf("ByName(unknown) = (%v, true), want false", theme)
	}
}

func TestByNameEmptyDefaultsToCharm(t *testing.T) {
	theme, ok := ByName("")
	if !ok {
		t.Fatalf("ByName(\"\") returned ok=false")
	}
	if theme.Name != "charm" {
		t.Fatalf("ByName(\"\").Name = %q, want charm", theme.Name)
	}
}

func TestPalettesArePopulated(t *testing.T) {
	for _, name := range Names() {
		theme, _ := ByName(name)
		checks := []struct {
			label string
			c     color.Color
		}{
			{"Bg", theme.Bg},
			{"BgElev", theme.BgElev},
			{"BgSunk", theme.BgSunk},
			{"Fg", theme.Fg},
			{"FgDim", theme.FgDim},
			{"FgMute", theme.FgMute},
			{"Border", theme.Border},
			{"BorderStrong", theme.BorderStrong},
			{"Accent", theme.Accent},
			{"Accent2", theme.Accent2},
			{"Accent3", theme.Accent3},
			{"Accent4", theme.Accent4},
			{"OK", theme.OK},
			{"Warn", theme.Warn},
			{"Err", theme.Err},
			{"SelectedBg", theme.SelectedBg},
			{"SelectedFg", theme.SelectedFg},
		}
		for _, c := range checks {
			if c.c == nil {
				t.Fatalf("theme %q: %s is nil", name, c.label)
			}
		}
	}
}

func TestNextCyclesThemes(t *testing.T) {
	all := Names()
	for i, name := range all {
		got := Next(name)
		want := all[(i+1)%len(all)]
		if got != want {
			t.Fatalf("Next(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNextUnknownReturnsFirst(t *testing.T) {
	if got := Next("unknown"); got != Names()[0] {
		t.Fatalf("Next(unknown) = %q, want %q", got, Names()[0])
	}
}
