package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/tiramission/oci-sync/internal/tui/logsink"
	"github.com/tiramission/oci-sync/internal/tui/styles"
	"github.com/tiramission/oci-sync/internal/tui/tabs"
)

func newModel(t *testing.T) *Model {
	t.Helper()
	m := NewModel(context.Background(), logsink.New(10), "charm")
	m.width = 120
	m.height = 30
	return m
}

func TestSwitchTabSelectsTarget(t *testing.T) {
	m := newModel(t)
	if m.active != int(tabs.Dashboard) {
		t.Fatalf("initial active=%d want %d", m.active, tabs.Dashboard)
	}
	updated, _ := m.handleKey(keyPress("3"))
	got := updated.(*Model).active
	if got != int(tabs.Push) {
		t.Fatalf("after pressing 3, active=%d want %d", got, tabs.Push)
	}
}

func TestThemeCycleViaT(t *testing.T) {
	m := newModel(t)
	initial := m.theme.Name
	updated, _ := m.handleKey(keyPress("t"))
	next := updated.(*Model).theme.Name
	if next == initial {
		t.Fatalf("theme did not change after 't' press")
	}
	if next != styles.Next(initial) {
		t.Fatalf("theme cycled to %q, want %q", next, styles.Next(initial))
	}
}

func TestLogOverlayToggle(t *testing.T) {
	m := newModel(t)
	if m.logOpen {
		t.Fatalf("log overlay should start closed")
	}
	updated, _ := m.handleKey(keyPress("L"))
	if !updated.(*Model).logOpen {
		t.Fatalf("L did not open log overlay")
	}
	updated2, _ := updated.(*Model).handleKey(keyPress("L"))
	if updated2.(*Model).logOpen {
		t.Fatalf("L did not close log overlay")
	}
}

func TestThemeApplyMsgSwitchesTheme(t *testing.T) {
	m := newModel(t)
	upd, _ := m.Update(tabs.ThemeApplyMsg{Name: "phosphor"})
	if upd.(*Model).theme.Name != "phosphor" {
		t.Fatalf("ThemeApplyMsg did not switch theme; got %q", upd.(*Model).theme.Name)
	}
}

func TestViewRendersWhenLargeEnough(t *testing.T) {
	m := newModel(t)
	v := m.View()
	if !strings.Contains(v.Content, "DASHBOARD") {
		t.Fatalf("view does not mention DASHBOARD; got:\n%s", v.Content)
	}
	if !v.AltScreen {
		t.Fatalf("expected AltScreen true")
	}
}

func TestViewRefusesToRenderWhenTooSmall(t *testing.T) {
	m := newModel(t)
	m.width = 40
	m.height = 10
	v := m.View()
	if !strings.Contains(v.Content, "Window too small") {
		t.Fatalf("expected 'Window too small' message; got: %q", v.Content)
	}
}

// keyPress synthesizes a KeyPressMsg from a string.
// For single-letter keys (incl. "t", "L", "1"-"8"), v2 derives both Code and Text;
// here we provide a minimal value that String() will round-trip through Keystroke().
func keyPress(s string) tea.KeyPressMsg {
	if len(s) == 1 {
		r := rune(s[0])
		return tea.KeyPressMsg{Code: r, Text: s}
	}
	// For non-printable keys we wouldn't normally hit this code path in our tests.
	return tea.KeyPressMsg{Text: s}
}
