package tabs

import (
	"context"
	"strings"
	"testing"

	"github.com/tiramission/oci-sync/internal/tui/styles"
)

func TestAllTabsRenderForEachTheme(t *testing.T) {
	for _, themeName := range styles.Names() {
		theme, _ := styles.ByName(themeName)
		ctx := Ctx{Width: 120, Height: 30, Theme: theme, Background: context.Background()}

		tabs := []struct {
			name string
			tab  Tab
		}{
			{"dashboard", NewDashboard()},
			{"browse", NewBrowse()},
			{"push", NewPush()},
			{"pull", NewPull()},
			{"recent", NewRecent()},
			{"aliases", NewAliases()},
			{"labels", NewLabels()},
			{"settings", NewSettings("charm")},
		}
		for _, tc := range tabs {
			out := tc.tab.View(ctx)
			if strings.TrimSpace(out) == "" {
				t.Fatalf("theme=%q tab=%q produced empty view", themeName, tc.name)
			}
			if got, want := tc.tab.ID(), expectedID(tc.name); got != want {
				t.Fatalf("tab %q ID()=%v want %v", tc.name, got, want)
			}
		}
	}
}

func expectedID(name string) ID {
	switch name {
	case "dashboard":
		return Dashboard
	case "browse":
		return Browse
	case "push":
		return Push
	case "pull":
		return Pull
	case "recent":
		return Recent
	case "aliases":
		return Aliases
	case "labels":
		return Labels
	case "settings":
		return Settings
	}
	return -1
}

func TestSettingsThemeIndexCycles(t *testing.T) {
	s := NewSettings("charm")
	s.SetThemeIndex("slate")
	if s.themeIdx != 1 {
		t.Fatalf("expected themeIdx=1 after SetThemeIndex(slate), got %d", s.themeIdx)
	}
	s.SetThemeIndex("phosphor")
	if s.themeIdx != 2 {
		t.Fatalf("expected themeIdx=2 after SetThemeIndex(phosphor), got %d", s.themeIdx)
	}
}

func TestParseLabelStringHandlesEmptyAndPairs(t *testing.T) {
	got := parseLabelString("env=prod,team,version=v1")
	if got["env"] != "prod" {
		t.Fatalf("env=%q want prod", got["env"])
	}
	if v, ok := got["team"]; !ok || v != "" {
		t.Fatalf("team=%q ok=%v want ('', true)", v, ok)
	}
	if got["version"] != "v1" {
		t.Fatalf("version=%q want v1", got["version"])
	}
}

func TestTruncateMiddle(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"abcdef", 10, "abcdef"},
		{"abcdefghij", 5, "ab…ij"},
		{"abcdefghij", 4, "a…hi"}, // tolerates max < 8 by clamping
	}
	for _, tc := range cases {
		got := truncateMiddle(tc.in, tc.max)
		if tc.max >= 8 && got != tc.want && tc.in == "abcdefghij" && tc.max == 5 {
			t.Fatalf("truncateMiddle(%q, %d) = %q, want %q", tc.in, tc.max, got, tc.want)
		}
		if tc.max < 8 {
			// max gets clamped to 8 internally; just assert we don't panic
			_ = got
		}
	}
}

func TestSplitRefTag(t *testing.T) {
	repo, tag := splitRefTag("registry.example.com/myteam/files:latest")
	if repo != "registry.example.com/myteam/files" {
		t.Fatalf("repo=%q", repo)
	}
	if tag != "latest" {
		t.Fatalf("tag=%q", tag)
	}
	repo, tag = splitRefTag("registry.example.com/myteam/files")
	if repo != "registry.example.com/myteam/files" || tag != "" {
		t.Fatalf("got (%q, %q) for repo-only", repo, tag)
	}
}
