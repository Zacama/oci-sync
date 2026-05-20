package tabs

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"

	"github.com/tiramission/oci-sync/internal/config"
	"github.com/tiramission/oci-sync/internal/tui/styles"
)

// SettingsModel renders configuration and theme picker.
type SettingsModel struct {
	selected int
	themeIdx int
	flash    string
	flashErr bool
}

// NewSettings constructs the settings tab.
func NewSettings(initial string) *SettingsModel {
	s := &SettingsModel{}
	for i, n := range styles.Names() {
		if n == initial {
			s.themeIdx = i
			break
		}
	}
	return s
}

func (*SettingsModel) ID() ID { return Settings }

func (m *SettingsModel) Init() tea.Cmd { return nil }

func (m *SettingsModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case SettingsSavedMsg:
		if msg.Err != nil {
			m.flash = "✗ " + msg.Err.Error()
			m.flashErr = true
		} else {
			m.flash = "✓ theme saved to " + msg.Path
			m.flashErr = false
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			m.selected++
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "h", "left":
			if m.selected == 0 {
				m.themeIdx = (m.themeIdx - 1 + len(styles.Names())) % len(styles.Names())
				return m, requestThemeApply(styles.Names()[m.themeIdx])
			}
		case "l", "right", "enter":
			if m.selected == 0 {
				m.themeIdx = (m.themeIdx + 1) % len(styles.Names())
				return m, requestThemeApply(styles.Names()[m.themeIdx])
			}
		case "s":
			return m, saveTheme(styles.Names()[m.themeIdx])
		}
	}
	return m, nil
}

func (m *SettingsModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 60 {
		contentWidth = 60
	}

	themes := styles.Names()
	swatches := make([]string, 0, len(themes))
	for i, n := range themes {
		label := strings.ToUpper(n)
		style := t.Card.Padding(0, 2).Bold(false)
		if i == m.themeIdx {
			style = t.CardSelected.Padding(0, 2)
			label = "● " + label
		}
		swatches = append(swatches, style.Render(label))
	}

	cfgPath := config.ConfigFileUsed()
	if cfgPath == "" {
		cfgPath = "(none — first save creates ~/.config/oci-sync/oci-sync.yaml)"
	}

	rows := []string{
		t.PanelHeader.Render("SETTINGS"),
		"",
		t.Dim.Render("THEME") + "   " + t.Muted.Render("[h/l] cycle · [s] save to config"),
		lipgloss.JoinHorizontal(lipgloss.Top, swatches...),
		"",
		t.Dim.Render("CONFIG"),
		"  path: " + t.Foreground.Render(cfgPath),
	}

	if auths := registryAuths(); len(auths) > 0 {
		rows = append(rows, "", t.Dim.Render("AUTHS"))
		for _, name := range auths {
			rows = append(rows, "  • "+t.Foreground.Render(name))
		}
	}
	if shortcuts := config.GetAllShortcuts(); len(shortcuts) > 0 {
		rows = append(rows, "", t.Dim.Render("SHORTCUTS"))
		for _, s := range shortcuts {
			rows = append(rows, "  • "+t.Foreground.Render(s.Name)+" → "+t.Dim.Render(s.Repo))
		}
	}

	if m.flash != "" {
		rows = append(rows, "")
		if m.flashErr {
			rows = append(rows, t.ErrText.Render(m.flash))
		} else {
			rows = append(rows, t.OKText.Render(m.flash))
		}
	}

	rows = append(rows, "", t.Muted.Render("[t] cycle theme globally · [L] toggle log overlay · [?] toggle help"))
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func (m *SettingsModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("h", "l"), key.WithHelp("h/l", "cycle theme")),
		key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "save")),
	}
}

func (*SettingsModel) InputFocused() bool { return false }

// SetThemeIndex updates the picker after a global theme cycle.
func (m *SettingsModel) SetThemeIndex(name string) {
	for i, n := range styles.Names() {
		if n == name {
			m.themeIdx = i
			return
		}
	}
}

func registryAuths() []string {
	// config does not expose a list helper, so we inspect via configured file path indirectly.
	// Settings tab keeps this best-effort: it just reports nothing if no helper is available.
	return nil
}
