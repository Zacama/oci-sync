package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/tiramission/oci-sync/internal/tui/tabs"
	"github.com/tiramission/oci-sync/internal/version"
)

const (
	minWidth  = 90
	minHeight = 24
)

// View renders the entire TUI.
func (m *Model) View() tea.View {
	if m.width < minWidth || m.height < minHeight {
		v := tea.NewView(m.theme.WarnText.Render(
			"Window too small — please resize to at least 90x24.",
		))
		v.AltScreen = true
		return v
	}

	chrome := m.renderChrome()
	tabbar := m.renderTabBar()
	statusbar := m.renderStatusBar()

	contentHeight := m.height - lipgloss.Height(chrome) - lipgloss.Height(tabbar) - lipgloss.Height(statusbar) - 1
	if contentHeight < 4 {
		contentHeight = 4
	}

	body := m.activeTab().View(m.tabCtx())
	bodyBox := lipgloss.NewStyle().
		Width(m.width).
		Height(contentHeight).
		Padding(1, 2).
		Render(body)

	frame := lipgloss.JoinVertical(lipgloss.Left, chrome, tabbar, bodyBox, statusbar)

	if m.logOpen {
		frame = m.overlay(frame, m.renderLogOverlay())
	}
	if m.confirmQ {
		frame = m.overlay(frame, m.renderConfirmQuit())
	}
	if m.toast != "" {
		frame = m.overlay(frame, m.renderToast())
	}

	v := tea.NewView(frame)
	v.AltScreen = true
	return v
}

func (m *Model) renderChrome() string {
	red := lipgloss.NewStyle().Foreground(lipgloss.Color("#ff5f57"))
	yellow := lipgloss.NewStyle().Foreground(lipgloss.Color("#febc2e"))
	green := lipgloss.NewStyle().Foreground(lipgloss.Color("#28c840"))
	lights := red.Render("●") + " " + yellow.Render("●") + " " + green.Render("●")

	title := m.theme.BrandTitle.Render("oci-sync") + m.theme.Muted.Render(" · TUI · v"+version.Version)
	padding := m.width - lipgloss.Width(lights) - lipgloss.Width(title) - 4
	if padding < 1 {
		padding = 1
	}
	return m.theme.TitleBar.Width(m.width).Render(
		lights + strings.Repeat(" ", padding) + title,
	)
}

func (m *Model) renderTabBar() string {
	cells := make([]string, 0, tabs.Count*2)
	for i, id := range tabs.All() {
		numStyle := m.theme.TabNumIdle
		titleStyle := m.theme.TabIdle
		if i == m.active {
			numStyle = m.theme.TabNumActive
			titleStyle = m.theme.TabActive
		}
		cells = append(cells, numStyle.Render(itoa(i+1))+titleStyle.Render(" "+id.Title()))
	}
	row := strings.Join(cells, "  ")
	status := m.theme.Muted.Render("theme: " + m.theme.Name)
	pad := m.width - lipgloss.Width(row) - lipgloss.Width(status) - 4
	if pad < 1 {
		pad = 1
	}
	return m.theme.TitleBar.Width(m.width).Render(row + strings.Repeat(" ", pad) + status)
}

func (m *Model) renderStatusBar() string {
	globals := []string{
		m.theme.StatusBarKey.Render("[1-8]") + m.theme.Muted.Render(" tab"),
		m.theme.StatusBarKey.Render("[t]") + m.theme.Muted.Render(" theme"),
		m.theme.StatusBarKey.Render("[L]") + m.theme.Muted.Render(" logs"),
		m.theme.StatusBarKey.Render("[?]") + m.theme.Muted.Render(" help"),
		m.theme.StatusBarKey.Render("[q]") + m.theme.Muted.Render(" quit"),
	}
	tabKeys := make([]string, 0, 6)
	for _, b := range m.activeTab().KeyMap() {
		h := b.Help()
		if h.Key == "" {
			continue
		}
		tabKeys = append(tabKeys, m.theme.StatusBarKey.Render("["+h.Key+"]")+m.theme.Muted.Render(" "+h.Desc))
	}
	line := strings.Join(globals, "  ")
	if len(tabKeys) > 0 {
		line += "   " + m.theme.Muted.Render("·") + "   " + strings.Join(tabKeys, "  ")
	}
	return m.theme.StatusBar.Width(m.width).Render(line)
}

func (m *Model) renderLogOverlay() string {
	if m.logSink == nil {
		return m.theme.Modal.Render("(log sink not initialized)")
	}
	lines := m.logSink.Lines()
	if len(lines) == 0 {
		lines = []string{m.theme.Muted.Render("(no log lines yet)")}
	}
	maxLines := m.height - 12
	if maxLines < 4 {
		maxLines = 4
	}
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	body := strings.Join(lines, "\n")
	w := m.width - 8
	if w < 40 {
		w = 40
	}
	overlay := m.theme.Modal.Width(w).Render(
		m.theme.ModalTitle.Render("LOG") + "\n\n" + body + "\n\n" + m.theme.Muted.Render("press [L] or [esc] to close"),
	)
	return overlay
}

func (m *Model) renderConfirmQuit() string {
	w := 60
	body := m.theme.WarnText.Render("Operations are still in progress.") + "\n" +
		m.theme.Dim.Render("Press [y] to quit anyway, [n] to keep the TUI open.")
	return m.theme.Modal.Width(w).Render(m.theme.ModalTitle.Render("CONFIRM QUIT") + "\n\n" + body)
}

func (m *Model) renderToast() string {
	style := m.theme.Toast
	prefix := "•"
	switch m.toastKind {
	case toastOK:
		style = m.theme.ToastOK
		prefix = "✓"
	case toastErr:
		style = m.theme.ToastErr
		prefix = "✗"
	}
	return style.Render(prefix + "  " + m.toast)
}

// overlay places a centered/anchored box on top of base by replacing the last
// N lines of base with the overlay block. This avoids a full re-flow at the
// cost of exact pixel alignment; sufficient for v1.
func (m *Model) overlay(base, over string) string {
	if strings.TrimSpace(over) == "" {
		return base
	}
	baseLines := strings.Split(base, "\n")
	overLines := strings.Split(over, "\n")

	// Center horizontally for modal-style overlays; bottom-right for toasts.
	bottomAnchor := strings.HasPrefix(strings.TrimSpace(over), "✓") ||
		strings.HasPrefix(strings.TrimSpace(over), "✗") ||
		strings.HasPrefix(strings.TrimSpace(over), "•")

	if bottomAnchor {
		row := len(baseLines) - 3
		if row < 0 {
			row = 0
		}
		for i, ol := range overLines {
			r := row + i
			if r >= len(baseLines) {
				break
			}
			padding := m.width - lipgloss.Width(ol) - 2
			if padding < 0 {
				padding = 0
			}
			baseLines[r] = strings.Repeat(" ", padding) + ol
		}
		return strings.Join(baseLines, "\n")
	}

	// Modal: center vertically + horizontally.
	startRow := (len(baseLines) - len(overLines)) / 2
	if startRow < 0 {
		startRow = 0
	}
	overWidth := lipgloss.Width(overLines[0])
	leftPad := (m.width - overWidth) / 2
	if leftPad < 0 {
		leftPad = 0
	}
	for i, ol := range overLines {
		r := startRow + i
		if r < 0 || r >= len(baseLines) {
			continue
		}
		baseLines[r] = strings.Repeat(" ", leftPad) + ol
	}
	return strings.Join(baseLines, "\n")
}

func itoa(n int) string {
	if n < 10 {
		return string(rune('0' + n))
	}
	return strings.TrimSpace(string([]byte{byte('0' + n/10), byte('0' + n%10)}))
}
