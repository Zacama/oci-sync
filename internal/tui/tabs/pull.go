package tabs

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// PullModel renders the pull form.
type PullModel struct {
	remote     textinput.Model
	local      textinput.Model
	passphrase textinput.Model
	focus      int
	spinner    spinner.Model
	busy       bool
	stage      string
	lastErr    error
	lastOK     string
}

// NewPull constructs the pull tab.
func NewPull() *PullModel {
	mk := func(prompt, placeholder string) textinput.Model {
		ti := textinput.New()
		ti.Prompt = prompt
		ti.Placeholder = placeholder
		return ti
	}
	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	return &PullModel{
		remote:     mk("remote: ", "registry.example.com/myrepo:latest"),
		local:      mk("dest:   ", "./output"),
		passphrase: mk("pass:   ", "(required if encrypted)"),
		spinner:    sp,
	}
}

func (*PullModel) ID() ID { return Pull }

func (m *PullModel) Init() tea.Cmd { return nil }

func (m *PullModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case PullDoneMsg:
		m.busy = false
		m.stage = ""
		if msg.Err != nil {
			m.lastErr = msg.Err
			m.lastOK = ""
		} else {
			m.lastErr = nil
			m.lastOK = msg.LocalPath
		}
		return m, nil
	case PullStageMsg:
		if msg.Origin() == Pull {
			m.stage = msg.Stage
		}
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		fields := []*textinput.Model{&m.remote, &m.local, &m.passphrase}
		any := false
		for _, f := range fields {
			if f.Focused() {
				any = true
				break
			}
		}
		if any {
			switch msg.String() {
			case "esc":
				for _, f := range fields {
					f.Blur()
				}
				return m, nil
			case "tab":
				m.cycleFocus(1)
				return m, textinput.Blink
			case "shift+tab":
				m.cycleFocus(-1)
				return m, textinput.Blink
			case "enter":
				if m.focus == len(fields)-1 {
					return m, m.submit(ctx)
				}
				m.cycleFocus(1)
				return m, textinput.Blink
			}
			var cmd tea.Cmd
			*fields[m.focus], cmd = fields[m.focus].Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "e", "i", "enter":
			m.focus = 0
			m.remote.Focus()
			return m, textinput.Blink
		case "p":
			if !m.busy {
				return m, m.submit(ctx)
			}
		}
	}
	return m, nil
}

func (m *PullModel) cycleFocus(delta int) {
	fields := []*textinput.Model{&m.remote, &m.local, &m.passphrase}
	for _, f := range fields {
		f.Blur()
	}
	m.focus = (m.focus + delta + len(fields)) % len(fields)
	fields[m.focus].Focus()
}

func (m *PullModel) submit(ctx Ctx) tea.Cmd {
	remote := strings.TrimSpace(m.remote.Value())
	local := strings.TrimSpace(m.local.Value())
	if remote == "" || local == "" {
		m.lastErr = errMissingField{"remote and local are required"}
		return nil
	}
	for _, f := range []*textinput.Model{&m.remote, &m.local, &m.passphrase} {
		f.Blur()
	}
	m.busy = true
	m.stage = "Pulling…"
	m.lastErr = nil
	m.lastOK = ""
	return tea.Batch(m.spinner.Tick, doPull(PullParams{
		Origin:     Pull,
		RemoteRef:  remote,
		LocalPath:  local,
		Passphrase: m.passphrase.Value(),
		Background: ctx.Background,
	}))
}

func (m *PullModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 60 {
		contentWidth = 60
	}
	formW := contentWidth
	field := func(label string, ti textinput.Model) string {
		style := t.Input
		if ti.Focused() {
			style = t.InputFocus
		}
		labelStyled := t.Muted.Width(10).Render(label)
		return lipgloss.JoinHorizontal(lipgloss.Top, labelStyled, style.Width(formW-12).Render(ti.View()))
	}
	rows := []string{
		t.PanelHeader.Render("PULL"),
		"",
		field("REMOTE", m.remote),
		field("DEST", m.local),
		field("PASS", m.passphrase),
		"",
	}
	if m.busy {
		rows = append(rows, t.AccentText.Render(m.spinner.View())+"  "+t.Dim.Render(m.stage))
	} else if m.lastErr != nil {
		rows = append(rows, t.ErrText.Render("✗ "+m.lastErr.Error()))
	} else if m.lastOK != "" {
		rows = append(rows, t.OKText.Render("✓ pulled to: "+m.lastOK))
	} else {
		rows = append(rows, t.Muted.Render("press [tab] to move between fields, [enter] on last field to pull"))
	}
	hint := t.Muted.Render("[e/enter] edit · [tab/shift+tab] cycle · [esc] blur · [p] pull")
	return lipgloss.JoinVertical(lipgloss.Left, append(rows, "", hint)...)
}

func (m *PullModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("e", "enter"), key.WithHelp("e", "edit")),
		key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "pull")),
		key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next field")),
	}
}

func (m *PullModel) InputFocused() bool {
	return m.remote.Focused() || m.local.Focused() || m.passphrase.Focused()
}
