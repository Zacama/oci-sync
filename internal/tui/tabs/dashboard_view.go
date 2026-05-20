package tabs

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// View renders the dashboard tab.
func (m *DashboardModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 40 {
		contentWidth = 40
	}

	if m.loadErr != nil {
		return t.ErrText.Render("Failed to load activity stats: " + m.loadErr.Error())
	}

	stats := m.stats
	if stats == nil {
		return t.Muted.Render("Loading stats…")
	}

	cardWidth := (contentWidth - 6) / 4
	if cardWidth < 18 {
		cardWidth = 18
	}

	cards := []struct {
		label string
		value string
		accent bool
	}{
		{"TOTAL", fmt.Sprintf("%d", stats.Total), false},
		{"PUSH", fmt.Sprintf("%d", stats.ByType["push"]), false},
		{"PULL", fmt.Sprintf("%d", stats.ByType["pull"]), false},
		{"DELETE", fmt.Sprintf("%d", stats.ByType["delete"]), false},
	}

	cells := make([]string, 0, len(cards))
	for i, c := range cards {
		body := lipgloss.JoinVertical(lipgloss.Left,
			t.Muted.Render(c.label),
			t.AccentText.Render(c.value),
		)
		style := t.Card.Width(cardWidth)
		if m.selected == i {
			style = t.CardSelected.Width(cardWidth)
		}
		cells = append(cells, style.Render(body))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Top, cells...)

	// Recent activity preview
	recentTitle := t.PanelHeader.Render("RECENT ACTIVITY")
	var recentLines []string
	for i, a := range stats.Recent {
		if i >= 6 {
			break
		}
		typ := string(a.Type)
		ts := a.Timestamp.Format("15:04:05")
		ref := truncateMiddle(a.RemoteRef, contentWidth-30)
		marker := t.OKText.Render("✓")
		if !a.Success {
			marker = t.ErrText.Render("✗")
		}
		recentLines = append(recentLines, fmt.Sprintf("%s %s  %s  %s", marker, t.Dim.Render(ts), t.AccentText.Render(padRight(typ, 6)), ref))
	}
	if len(recentLines) == 0 {
		recentLines = []string{t.Muted.Render("(no recent activity — run a push or pull)")}
	}

	recentPanel := t.Panel.Width(contentWidth).Render(
		lipgloss.JoinVertical(lipgloss.Left, append([]string{recentTitle, ""}, recentLines...)...),
	)

	hint := t.Muted.Render("press [r] to refresh · [j/k] to select a card · [5] to open Recent for full history")

	return strings.Join([]string{row, "", recentPanel, "", hint}, "\n")
}

func truncateMiddle(s string, max int) string {
	if max < 8 {
		max = 8
	}
	if len(s) <= max {
		return s
	}
	keep := (max - 1) / 2
	return s[:keep] + "…" + s[len(s)-keep:]
}

func padRight(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}
