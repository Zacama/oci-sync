package tui

import "charm.land/bubbles/v2/key"

// GlobalKeyMap defines the keys the root model owns, shared across tabs.
type GlobalKeyMap struct {
	Tab1, Tab2, Tab3, Tab4 key.Binding
	Tab5, Tab6, Tab7, Tab8 key.Binding
	NextTab                key.Binding
	PrevTab                key.Binding
	CycleTheme             key.Binding
	ToggleLog              key.Binding
	ToggleHelp             key.Binding
	Quit                   key.Binding
}

// DefaultGlobalKeyMap returns the canonical binding set used by the TUI.
func DefaultGlobalKeyMap() GlobalKeyMap {
	return GlobalKeyMap{
		Tab1:       key.NewBinding(key.WithKeys("1"), key.WithHelp("1", "dashboard")),
		Tab2:       key.NewBinding(key.WithKeys("2"), key.WithHelp("2", "browse")),
		Tab3:       key.NewBinding(key.WithKeys("3"), key.WithHelp("3", "push")),
		Tab4:       key.NewBinding(key.WithKeys("4"), key.WithHelp("4", "pull")),
		Tab5:       key.NewBinding(key.WithKeys("5"), key.WithHelp("5", "recent")),
		Tab6:       key.NewBinding(key.WithKeys("6"), key.WithHelp("6", "aliases")),
		Tab7:       key.NewBinding(key.WithKeys("7"), key.WithHelp("7", "labels")),
		Tab8:       key.NewBinding(key.WithKeys("8"), key.WithHelp("8", "settings")),
		NextTab:    key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next")),
		PrevTab:    key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev")),
		CycleTheme: key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "theme")),
		ToggleLog:  key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "logs")),
		ToggleHelp: key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:       key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
	}
}
