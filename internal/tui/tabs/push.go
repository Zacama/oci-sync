package tabs

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

// PushModel renders the push form.
type PushModel struct {
	local      textinput.Model
	remote     textinput.Model
	passphrase textinput.Model
	labels     textinput.Model
	focus      int
	spinner    spinner.Model
	busy       bool
	stage      string
	lastErr    error
	lastOK     string
}

// NewPush constructs the push tab.
func NewPush() *PushModel {
	mk := func(prompt, placeholder string) textinput.Model {
		ti := textinput.New()
		ti.Prompt = prompt
		ti.Placeholder = placeholder
		return ti
	}
	sp := spinner.New()
	sp.Spinner = spinner.MiniDot
	return &PushModel{
		local:      mk("local: ", "./mydir or ./file.txt"),
		remote:     mk("remote: ", "registry.example.com/myrepo:latest"),
		passphrase: mk("pass:  ", "(optional) encrypt with AES-256-GCM"),
		labels:     mk("labels:", "key=value,key2=value2 (optional)"),
		spinner:    sp,
	}
}

func (*PushModel) ID() ID { return Push }

func (m *PushModel) Init() tea.Cmd { return nil }

func (m *PushModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case PushDoneMsg:
		m.busy = false
		m.stage = ""
		if msg.Err != nil {
			m.lastErr = msg.Err
			m.lastOK = ""
		} else {
			m.lastErr = nil
			m.lastOK = msg.RemoteRef
		}
		return m, nil
	case PushStageMsg:
		if msg.Origin() == Push {
			m.stage = msg.Stage
		}
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tea.KeyPressMsg:
		fields := []*textinput.Model{&m.local, &m.remote, &m.passphrase, &m.labels}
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
			m.local.Focus()
			return m, textinput.Blink
		case "p":
			if !m.busy {
				return m, m.submit(ctx)
			}
		}
	}
	return m, nil
}

func (m *PushModel) cycleFocus(delta int) {
	fields := []*textinput.Model{&m.local, &m.remote, &m.passphrase, &m.labels}
	for _, f := range fields {
		f.Blur()
	}
	m.focus = (m.focus + delta + len(fields)) % len(fields)
	fields[m.focus].Focus()
}

func (m *PushModel) submit(ctx Ctx) tea.Cmd {
	local := strings.TrimSpace(m.local.Value())
	remote := strings.TrimSpace(m.remote.Value())
	if local == "" || remote == "" {
		m.lastErr = errMissingField{"local and remote are required"}
		return nil
	}
	for _, f := range []*textinput.Model{&m.local, &m.remote, &m.passphrase, &m.labels} {
		f.Blur()
	}
	m.busy = true
	m.stage = "Packing files…"
	m.lastErr = nil
	m.lastOK = ""
	params := PushParams{
		Origin:     Push,
		LocalPath:  local,
		RemoteRef:  remote,
		Passphrase: m.passphrase.Value(),
		LabelsRaw:  m.labels.Value(),
		Background: ctx.Background,
	}
	return tea.Batch(m.spinner.Tick, doPush(params))
}

func (m *PushModel) View(ctx Ctx) string {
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
		t.PanelHeader.Render("PUSH"),
		"",
		field("LOCAL", m.local),
		field("REMOTE", m.remote),
		field("PASS", m.passphrase),
		field("LABELS", m.labels),
		"",
	}
	if m.busy {
		rows = append(rows, t.AccentText.Render(m.spinner.View())+"  "+t.Dim.Render(m.stage))
	} else if m.lastErr != nil {
		rows = append(rows, t.ErrText.Render("✗ "+m.lastErr.Error()))
	} else if m.lastOK != "" {
		rows = append(rows, t.OKText.Render("✓ pushed: "+m.lastOK))
	} else {
		rows = append(rows, t.Muted.Render("press [tab] to move between fields, [enter] on last field to push, or [p] to push now"))
	}
	hint := t.Muted.Render("[e/enter] edit · [tab/shift+tab] cycle fields · [esc] blur · [p] push")
	return lipgloss.JoinVertical(lipgloss.Left, append(rows, "", hint)...)
}

func (m *PushModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("e", "enter"), key.WithHelp("e", "edit")),
		key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "push")),
		key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next field")),
	}
}

func (m *PushModel) InputFocused() bool {
	return m.local.Focused() || m.remote.Focused() || m.passphrase.Focused() || m.labels.Focused()
}

type errMissingField struct{ msg string }

func (e errMissingField) Error() string { return e.msg }
