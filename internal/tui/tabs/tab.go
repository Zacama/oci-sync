// Package tabs defines the Tab interface implemented by every screen in the TUI.
package tabs

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"

	"github.com/tiramission/oci-sync/internal/tui/styles"
)

// ID identifies a tab in the fixed 1..8 layout.
type ID int

const (
	Dashboard ID = iota
	Browse
	Push
	Pull
	Recent
	Aliases
	Labels
	Settings
)

// Count is the total number of tabs.
const Count = 8

// All returns the tabs in their tab-bar order.
func All() []ID {
	return []ID{Dashboard, Browse, Push, Pull, Recent, Aliases, Labels, Settings}
}

// Title returns the display title used in the tab bar (uppercased word).
func (id ID) Title() string {
	switch id {
	case Dashboard:
		return "DASHBOARD"
	case Browse:
		return "BROWSE"
	case Push:
		return "PUSH"
	case Pull:
		return "PULL"
	case Recent:
		return "RECENT"
	case Aliases:
		return "ALIASES"
	case Labels:
		return "LABELS"
	case Settings:
		return "SETTINGS"
	}
	return "?"
}

// Ctx is the rendering/update context injected into each tab.
// Tabs do not store this; they receive a fresh one per call.
type Ctx struct {
	Width      int
	Height     int
	Theme      styles.Theme
	Background context.Context

	// InputFocused is true when a textinput inside a tab is focused.
	// Root uses this to suppress global single-letter keys (1-8, t, L, ...).
	InputFocused bool
}

// Tab is the contract every screen implements.
type Tab interface {
	ID() ID
	Init() tea.Cmd
	Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd)
	View(ctx Ctx) string
	KeyMap() []key.Binding
	// InputFocused returns true when an interactive input inside the tab
	// is consuming keystrokes, so the root model can disable globals.
	InputFocused() bool
}

// Targeted is implemented by messages that originate from a specific tab,
// so the root router can dispatch them back even if the user has switched tabs.
type Targeted interface {
	Origin() ID
}
