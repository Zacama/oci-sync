package tui

import (
	"context"

	"github.com/tiramission/oci-sync/internal/tui/logsink"
	"github.com/tiramission/oci-sync/internal/tui/styles"
	"github.com/tiramission/oci-sync/internal/tui/tabs"
)

// Model is the root model of the TUI.
type Model struct {
	ctx           context.Context
	width, height int

	theme styles.Theme
	keys  GlobalKeyMap

	tabs   [tabs.Count]tabs.Tab
	active int

	help    bool
	logOpen bool
	logSink *logsink.Sink

	toast      string
	toastKind  toastKind
	toastID    int
	confirmQ   bool
	pendingOps int
}

// NewModel constructs the root model with all tabs initialized.
// initialTheme picks one of the three themes by name; falls back to charm.
func NewModel(ctx context.Context, sink *logsink.Sink, initialTheme string) *Model {
	theme, ok := styles.ByName(initialTheme)
	if !ok {
		theme = styles.NewCharmTheme()
	}

	settingsTab := tabs.NewSettings(theme.Name)

	m := &Model{
		ctx:     ctx,
		theme:   theme,
		keys:    DefaultGlobalKeyMap(),
		logSink: sink,
	}
	m.tabs[tabs.Dashboard] = tabs.NewDashboard()
	m.tabs[tabs.Browse] = tabs.NewBrowse()
	m.tabs[tabs.Push] = tabs.NewPush()
	m.tabs[tabs.Pull] = tabs.NewPull()
	m.tabs[tabs.Recent] = tabs.NewRecent()
	m.tabs[tabs.Aliases] = tabs.NewAliases()
	m.tabs[tabs.Labels] = tabs.NewLabels()
	m.tabs[tabs.Settings] = settingsTab
	return m
}

func (m *Model) tabCtx() tabs.Ctx {
	return tabs.Ctx{
		Width:        m.width,
		Height:       m.height,
		Theme:        m.theme,
		Background:   m.ctx,
		InputFocused: m.activeTab().InputFocused(),
	}
}

func (m *Model) activeTab() tabs.Tab {
	return m.tabs[m.active]
}
