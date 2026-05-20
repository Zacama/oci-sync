package tabs

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/tiramission/oci-sync/internal/config"
)

// AliasesModel manages shortcut aliases.
type AliasesModel struct {
	shortcuts []config.ShortcutInfo
	selected  int
	mode      aliasMode // 0=view, 1=adding, 2=confirm remove
	nameIn    textinput.Model
	repoIn    textinput.Model
	focus     int
	flash     string
	flashErr  bool
}

type aliasMode int

const (
	aliasView aliasMode = iota
	aliasAdding
	aliasConfirmRemove
)

// NewAliases constructs the aliases tab.
func NewAliases() *AliasesModel {
	n := textinput.New()
	n.Prompt = "name: "
	n.Placeholder = "x"

	r := textinput.New()
	r.Prompt = "repo: "
	r.Placeholder = "registry.example.com/myteam/files"

	return &AliasesModel{nameIn: n, repoIn: r}
}

func (*AliasesModel) ID() ID { return Aliases }

func (m *AliasesModel) Init() tea.Cmd { return refreshShortcuts() }

func (m *AliasesModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case shortcutsLoadedMsg:
		m.shortcuts = msg.shortcuts
		if m.selected >= len(m.shortcuts) {
			m.selected = 0
		}
	case shortcutSavedMsg:
		m.mode = aliasView
		m.nameIn.SetValue("")
		m.repoIn.SetValue("")
		if msg.err != nil {
			m.flash = "✗ " + msg.err.Error()
			m.flashErr = true
		} else {
			m.flash = "✓ saved " + msg.name
			m.flashErr = false
		}
		return m, refreshShortcuts()
	case shortcutRemovedMsg:
		m.mode = aliasView
		if msg.err != nil {
			m.flash = "✗ " + msg.err.Error()
			m.flashErr = true
		} else {
			m.flash = "✓ removed " + msg.name
			m.flashErr = false
		}
		return m, refreshShortcuts()
	case tea.KeyPressMsg:
		if m.mode == aliasAdding {
			fields := []*textinput.Model{&m.nameIn, &m.repoIn}
			switch msg.String() {
			case "esc":
				m.mode = aliasView
				for _, f := range fields {
					f.Blur()
				}
				return m, nil
			case "tab", "shift+tab":
				for _, f := range fields {
					f.Blur()
				}
				if msg.String() == "tab" {
					m.focus = (m.focus + 1) % 2
				} else {
					m.focus = (m.focus + 1) % 2 // only 2 fields → same
				}
				fields[m.focus].Focus()
				return m, textinput.Blink
			case "enter":
				name := strings.TrimSpace(m.nameIn.Value())
				repo := strings.TrimSpace(m.repoIn.Value())
				if name == "" || repo == "" {
					m.flash = "name and repo are required"
					m.flashErr = true
					return m, nil
				}
				return m, addShortcut(name, repo)
			}
			var cmd tea.Cmd
			*fields[m.focus], cmd = fields[m.focus].Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "j", "down":
			if m.selected < len(m.shortcuts)-1 {
				m.selected++
			}
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "a":
			m.mode = aliasAdding
			m.focus = 0
			m.nameIn.Focus()
			m.flash = ""
			return m, textinput.Blink
		case "d":
			if len(m.shortcuts) == 0 || m.mode == aliasConfirmRemove {
				if m.mode == aliasConfirmRemove {
					name := m.shortcuts[m.selected].Name
					m.mode = aliasView
					return m, removeShortcut(name)
				}
				return m, nil
			}
			m.mode = aliasConfirmRemove
		case "esc":
			m.mode = aliasView
		case "r":
			return m, refreshShortcuts()
		}
	}
	return m, nil
}

func (m *AliasesModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 60 {
		contentWidth = 60
	}

	var rows []string
	rows = append(rows, t.PanelHeader.Render("ALIASES"))
	cfgPath := config.ConfigFileUsed()
	if cfgPath != "" {
		rows = append(rows, t.Muted.Render("config: "+cfgPath))
	} else {
		rows = append(rows, t.Muted.Render("config: (none — saving will create ~/.config/oci-sync/oci-sync.yaml)"))
	}
	rows = append(rows, "")

	if len(m.shortcuts) == 0 {
		rows = append(rows, t.Muted.Render("No shortcuts configured. Press [a] to add one."))
	} else {
		nameW := 16
		repoW := contentWidth - nameW - 4
		if repoW < 20 {
			repoW = 20
		}
		header := lipgloss.JoinHorizontal(lipgloss.Top,
			t.TableHead.Width(nameW).Render("NAME"),
			t.TableHead.Width(repoW).Render("REPO"),
		)
		rows = append(rows, header)
		for i, s := range m.shortcuts {
			line := lipgloss.JoinHorizontal(lipgloss.Top,
				lipgloss.NewStyle().Width(nameW).Render(s.Name),
				lipgloss.NewStyle().Width(repoW).Render(truncateMiddle(s.Repo, repoW-1)),
			)
			if i == m.selected {
				rows = append(rows, t.TableRowSel.Render("▸ "+line))
			} else {
				rows = append(rows, "  "+t.TableCell.Render(line))
			}
		}
	}

	rows = append(rows, "")
	switch m.mode {
	case aliasAdding:
		nameStyle := t.Input
		if m.nameIn.Focused() {
			nameStyle = t.InputFocus
		}
		repoStyle := t.Input
		if m.repoIn.Focused() {
			repoStyle = t.InputFocus
		}
		formW := contentWidth
		rows = append(rows,
			t.PanelHeader.Render("ADD SHORTCUT"),
			nameStyle.Width(formW).Render(m.nameIn.View()),
			repoStyle.Width(formW).Render(m.repoIn.View()),
			t.Muted.Render("[tab] switch · [enter] save · [esc] cancel"),
		)
	case aliasConfirmRemove:
		if len(m.shortcuts) > 0 {
			name := m.shortcuts[m.selected].Name
			rows = append(rows, t.WarnText.Render(fmt.Sprintf("Press [d] again to remove %q, [esc] to cancel.", name)))
		}
	default:
		hints := t.Muted.Render("[a] add · [d] remove · [j/k] navigate · [r] refresh")
		rows = append(rows, hints)
	}

	if m.flash != "" {
		if m.flashErr {
			rows = append(rows, t.ErrText.Render(m.flash))
		} else {
			rows = append(rows, t.OKText.Render(m.flash))
		}
	}

	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func (m *AliasesModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
		key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove")),
		key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
	}
}

func (m *AliasesModel) InputFocused() bool {
	return m.nameIn.Focused() || m.repoIn.Focused()
}
