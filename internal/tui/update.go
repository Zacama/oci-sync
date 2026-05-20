package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/tiramission/oci-sync/internal/tui/styles"
	"github.com/tiramission/oci-sync/internal/tui/tabs"
)

// Init satisfies tea.Model.
func (m *Model) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, tabs.Count)
	for _, t := range m.tabs {
		if c := t.Init(); c != nil {
			cmds = append(cmds, c)
		}
	}
	return tea.Batch(cmds...)
}

// Update is the root reducer.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil
	case tabs.ThemeApplyMsg:
		if theme, ok := styles.ByName(msg.Name); ok {
			m.theme = theme
			if s, ok := m.tabs[tabs.Settings].(*tabs.SettingsModel); ok {
				s.SetThemeIndex(theme.Name)
			}
		}
		return m, nil
	case tabs.SettingsSavedMsg:
		newTab, cmd := m.tabs[tabs.Settings].Update(msg, m.tabCtx())
		m.tabs[tabs.Settings] = newTab
		if msg.Err == nil {
			return m, tea.Batch(cmd, m.showToast("theme saved", toastOK))
		}
		return m, tea.Batch(cmd, m.showToast("save failed: "+msg.Err.Error(), toastErr))
	case toastExpiredMsg:
		if msg.id == m.toastID {
			m.toast = ""
		}
		return m, nil
	case tabs.Targeted:
		return m.routeTargeted(msg)
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m.forwardToActive(msg)
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	s := msg.String()

	// Modal/overlay layer absorbs keys first.
	if m.confirmQ {
		switch s {
		case "y", "enter":
			return m, tea.Quit
		case "n", "esc":
			m.confirmQ = false
			return m, nil
		}
		return m, nil
	}
	if m.logOpen {
		switch s {
		case "esc", "L", "q":
			m.logOpen = false
			return m, nil
		}
	}

	inputFocused := m.activeTab().InputFocused()

	// Quit always works.
	if !inputFocused && (s == "q" || s == "ctrl+c") {
		if m.pendingOps > 0 {
			m.confirmQ = true
			return m, nil
		}
		return m, tea.Quit
	}
	if inputFocused && s == "ctrl+c" {
		return m, tea.Quit
	}

	if !inputFocused {
		switch s {
		case "1":
			return m.switchTab(tabs.Dashboard)
		case "2":
			return m.switchTab(tabs.Browse)
		case "3":
			return m.switchTab(tabs.Push)
		case "4":
			return m.switchTab(tabs.Pull)
		case "5":
			return m.switchTab(tabs.Recent)
		case "6":
			return m.switchTab(tabs.Aliases)
		case "7":
			return m.switchTab(tabs.Labels)
		case "8":
			return m.switchTab(tabs.Settings)
		case "tab":
			return m.switchTab(tabs.ID((m.active + 1) % tabs.Count))
		case "shift+tab":
			return m.switchTab(tabs.ID((m.active - 1 + tabs.Count) % tabs.Count))
		case "t":
			next := styles.Next(m.theme.Name)
			m.theme, _ = styles.ByName(next)
			if s, ok := m.tabs[tabs.Settings].(*tabs.SettingsModel); ok {
				s.SetThemeIndex(next)
			}
			return m, m.showToast("theme: "+next, toastInfo)
		case "L":
			m.logOpen = !m.logOpen
			return m, nil
		case "?":
			m.help = !m.help
			return m, nil
		}
	}

	return m.forwardToActive(msg)
}

func (m *Model) switchTab(target tabs.ID) (tea.Model, tea.Cmd) {
	if int(target) < 0 || int(target) >= tabs.Count {
		return m, nil
	}
	if int(target) == m.active {
		return m, nil
	}
	m.active = int(target)
	if init := m.activeTab().Init(); init != nil {
		return m, init
	}
	return m, nil
}

func (m *Model) routeTargeted(msg tabs.Targeted) (tea.Model, tea.Cmd) {
	id := msg.Origin()
	if int(id) < 0 || int(id) >= tabs.Count {
		return m, nil
	}
	m.adjustPendingOps(msg, -1)
	tab, cmd := m.tabs[id].Update(msg.(tea.Msg), m.tabCtx())
	m.tabs[id] = tab

	// Surface success/failure as a toast when delivery is to a non-active tab.
	if int(id) != m.active {
		switch v := msg.(type) {
		case tabs.PushDoneMsg:
			if v.Err != nil {
				return m, tea.Batch(cmd, m.showToast("push failed", toastErr))
			}
			return m, tea.Batch(cmd, m.showToast("push complete: "+truncate(v.RemoteRef, 40), toastOK))
		case tabs.PullDoneMsg:
			if v.Err != nil {
				return m, tea.Batch(cmd, m.showToast("pull failed", toastErr))
			}
			return m, tea.Batch(cmd, m.showToast("pull complete", toastOK))
		case tabs.LabelsAppliedMsg:
			if v.Err != nil {
				return m, tea.Batch(cmd, m.showToast("labels failed", toastErr))
			}
			return m, tea.Batch(cmd, m.showToast("labels applied", toastOK))
		}
	}
	return m, cmd
}

func (m *Model) adjustPendingOps(msg tabs.Targeted, delta int) {
	switch msg.(type) {
	case tabs.PushDoneMsg, tabs.PullDoneMsg:
		m.pendingOps += delta
		if m.pendingOps < 0 {
			m.pendingOps = 0
		}
	}
}

func (m *Model) forwardToActive(msg tea.Msg) (tea.Model, tea.Cmd) {
	tab, cmd := m.activeTab().Update(msg, m.tabCtx())
	m.tabs[m.active] = tab
	return m, cmd
}

func (m *Model) showToast(text string, kind toastKind) tea.Cmd {
	m.toast = text
	m.toastKind = kind
	m.toastID++
	id := m.toastID
	return scheduleToastExpiry(id, 4*time.Second)
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max < 4 {
		return s[:max]
	}
	return s[:max-1] + "…"
}
