package tabs

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// LabelsModel manages labels on a single OCI artifact.
type LabelsModel struct {
	remote   textinput.Model
	keyIn    textinput.Model
	valueIn  textinput.Model
	focus    int
	mode     labelMode
	labels   map[string]string
	keys     []string
	selected int
	busy     bool
	flash    string
	flashErr bool
}

type labelMode int

const (
	labelView labelMode = iota
	labelLoading
	labelAdding
)

// NewLabels constructs the labels tab.
func NewLabels() *LabelsModel {
	r := textinput.New()
	r.Prompt = "remote: "
	r.Placeholder = "registry.example.com/myrepo:latest"

	k := textinput.New()
	k.Prompt = "key:   "
	k.Placeholder = "env"

	v := textinput.New()
	v.Prompt = "value: "
	v.Placeholder = "prod (may be empty)"

	return &LabelsModel{remote: r, keyIn: k, valueIn: v, labels: map[string]string{}}
}

func (*LabelsModel) ID() ID { return Labels }

func (m *LabelsModel) Init() tea.Cmd { return nil }

func (m *LabelsModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case LabelsLoadedMsg:
		m.busy = false
		if msg.Err != nil {
			m.flash = "✗ " + msg.Err.Error()
			m.flashErr = true
			return m, nil
		}
		m.labels = msg.Labels
		m.refreshKeys()
		m.flash = fmt.Sprintf("loaded %d label(s)", len(m.labels))
		m.flashErr = false
		m.mode = labelView
	case LabelsAppliedMsg:
		m.busy = false
		if msg.Err != nil {
			m.flash = "✗ " + msg.Err.Error()
			m.flashErr = true
			return m, nil
		}
		m.flash = "✓ " + msg.Summary
		m.flashErr = false
		return m, loadLabels(m.remote.Value())
	case tea.KeyPressMsg:
		if m.remote.Focused() {
			switch msg.String() {
			case "esc":
				m.remote.Blur()
				return m, nil
			case "enter":
				m.remote.Blur()
				if v := strings.TrimSpace(m.remote.Value()); v != "" {
					m.busy = true
					m.mode = labelLoading
					return m, loadLabels(v)
				}
			}
			var cmd tea.Cmd
			m.remote, cmd = m.remote.Update(msg)
			return m, cmd
		}
		if m.mode == labelAdding {
			fields := []*textinput.Model{&m.keyIn, &m.valueIn}
			switch msg.String() {
			case "esc":
				for _, f := range fields {
					f.Blur()
				}
				m.mode = labelView
				return m, nil
			case "tab", "shift+tab":
				for _, f := range fields {
					f.Blur()
				}
				m.focus = (m.focus + 1) % 2
				fields[m.focus].Focus()
				return m, textinput.Blink
			case "enter":
				ref := strings.TrimSpace(m.remote.Value())
				k := strings.TrimSpace(m.keyIn.Value())
				if ref == "" || k == "" {
					m.flash = "remote and key are required"
					m.flashErr = true
					return m, nil
				}
				updates := map[string]string{k: m.valueIn.Value()}
				m.keyIn.SetValue("")
				m.valueIn.SetValue("")
				for _, f := range fields {
					f.Blur()
				}
				m.mode = labelView
				m.busy = true
				return m, applyLabels(ref, updates, nil)
			}
			var cmd tea.Cmd
			*fields[m.focus], cmd = fields[m.focus].Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "e", "enter":
			m.remote.Focus()
			return m, textinput.Blink
		case "j", "down":
			if m.selected < len(m.keys)-1 {
				m.selected++
			}
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "a":
			m.mode = labelAdding
			m.focus = 0
			m.keyIn.Focus()
			return m, textinput.Blink
		case "d":
			ref := strings.TrimSpace(m.remote.Value())
			if ref != "" && len(m.keys) > 0 {
				k := m.keys[m.selected]
				m.busy = true
				return m, applyLabels(ref, nil, []string{k})
			}
		case "r":
			ref := strings.TrimSpace(m.remote.Value())
			if ref != "" {
				m.busy = true
				return m, loadLabels(ref)
			}
		}
	}
	return m, nil
}

func (m *LabelsModel) refreshKeys() {
	m.keys = m.keys[:0]
	for k := range m.labels {
		m.keys = append(m.keys, k)
	}
	sort.Strings(m.keys)
	if m.selected >= len(m.keys) {
		m.selected = 0
	}
}

func (m *LabelsModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 60 {
		contentWidth = 60
	}
	formW := contentWidth

	remoteStyle := t.Input
	if m.remote.Focused() {
		remoteStyle = t.InputFocus
	}

	rows := []string{
		t.PanelHeader.Render("LABELS"),
		remoteStyle.Width(formW).Render(m.remote.View()),
		"",
	}

	switch {
	case m.busy:
		rows = append(rows, t.AccentText.Render("…")+"  "+t.Dim.Render("Working…"))
	case len(m.labels) == 0 && m.flash == "":
		rows = append(rows, t.Muted.Render("Enter a remote reference above and press [enter] to load labels."))
	case len(m.labels) == 0:
		rows = append(rows, t.Muted.Render("(no user labels — press [a] to add one)"))
	default:
		kw := 24
		vw := contentWidth - kw - 4
		if vw < 10 {
			vw = 10
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top,
			t.TableHead.Width(kw).Render("KEY"),
			t.TableHead.Width(vw).Render("VALUE"),
		))
		for i, k := range m.keys {
			line := lipgloss.JoinHorizontal(lipgloss.Top,
				lipgloss.NewStyle().Width(kw).Render(truncateMiddle(k, kw-1)),
				lipgloss.NewStyle().Width(vw).Render(truncateMiddle(m.labels[k], vw-1)),
			)
			if i == m.selected {
				rows = append(rows, t.TableRowSel.Render("▸ "+line))
			} else {
				rows = append(rows, "  "+t.TableCell.Render(line))
			}
		}
	}

	rows = append(rows, "")
	if m.mode == labelAdding {
		keyStyle := t.Input
		if m.keyIn.Focused() {
			keyStyle = t.InputFocus
		}
		valueStyle := t.Input
		if m.valueIn.Focused() {
			valueStyle = t.InputFocus
		}
		rows = append(rows,
			t.PanelHeader.Render("ADD/UPDATE LABEL"),
			keyStyle.Width(formW).Render(m.keyIn.View()),
			valueStyle.Width(formW).Render(m.valueIn.View()),
			t.Muted.Render("[tab] switch · [enter] save · [esc] cancel"),
		)
	} else {
		rows = append(rows, t.Muted.Render("[e/enter] edit remote · [a] add · [d] remove selected · [r] reload"))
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

func (m *LabelsModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("e", "enter"), key.WithHelp("e", "edit remote")),
		key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "add")),
		key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "remove")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "reload")),
	}
}

func (m *LabelsModel) InputFocused() bool {
	return m.remote.Focused() || m.keyIn.Focused() || m.valueIn.Focused()
}
