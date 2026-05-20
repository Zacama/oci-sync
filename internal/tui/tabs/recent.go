package tabs

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"

	"github.com/tiramission/oci-sync/internal/cache"
)

// RecentModel lists activity history.
type RecentModel struct {
	activities []cache.Activity
	loadErr    error
	selected   int
	confirmClr bool
}

// NewRecent constructs the recent tab.
func NewRecent() *RecentModel { return &RecentModel{} }

func (*RecentModel) ID() ID { return Recent }

func (m *RecentModel) Init() tea.Cmd { return loadActivities() }

func (m *RecentModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case activitiesLoadedMsg:
		m.activities = msg.activities
		m.loadErr = msg.err
		if m.selected >= len(m.activities) {
			m.selected = 0
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			if m.selected < len(m.activities)-1 {
				m.selected++
			}
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "r":
			return m, loadActivities()
		case "c":
			if !m.confirmClr {
				m.confirmClr = true
				return m, nil
			}
			m.confirmClr = false
			return m, clearActivities()
		case "esc":
			m.confirmClr = false
		}
	}
	return m, nil
}

func (m *RecentModel) View(ctx Ctx) string {
	t := ctx.Theme
	contentWidth := ctx.Width - 4
	if contentWidth < 60 {
		contentWidth = 60
	}
	if m.loadErr != nil {
		return t.ErrText.Render("Failed to load activities: " + m.loadErr.Error())
	}
	if len(m.activities) == 0 {
		return t.Muted.Render("No recent activities. Run a push or pull from the corresponding tab.")
	}

	timeW := 19
	typeW := 8
	refW := contentWidth / 2
	pathW := contentWidth - timeW - typeW - refW - 14
	if pathW < 10 {
		pathW = 10
	}

	header := lipgloss.JoinHorizontal(lipgloss.Top,
		t.TableHead.Width(timeW).Render("TIME"),
		t.TableHead.Width(typeW).Render("TYPE"),
		t.TableHead.Width(6).Render("OK"),
		t.TableHead.Width(refW).Render("REMOTE REF"),
		t.TableHead.Width(pathW).Render("LOCAL PATH / LABELS"),
	)
	rows := []string{header}
	for i, a := range m.activities {
		typ := string(a.Type)
		ts := a.Timestamp.Format("2006-01-02 15:04:05")
		status := t.OKText.Render("✓")
		if !a.Success {
			status = t.ErrText.Render("✗")
		}
		ref := truncateMiddle(a.RemoteRef, refW-1)
		extra := a.LocalPath
		if extra == "" && len(a.Labels) > 0 {
			extra = strings.Join(a.Labels, ", ")
		}
		extra = truncateMiddle(extra, pathW-1)

		cells := lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(timeW).Render(ts),
			lipgloss.NewStyle().Width(typeW).Render(typ),
			lipgloss.NewStyle().Width(6).Render(status),
			lipgloss.NewStyle().Width(refW).Render(ref),
			lipgloss.NewStyle().Width(pathW).Render(extra),
		)
		if i == m.selected {
			rows = append(rows, t.TableRowSel.Render("▸ "+cells))
		} else {
			rows = append(rows, "  "+t.TableCell.Render(cells))
		}
	}

	total := t.Muted.Render(fmt.Sprintf("Total: %d activity(s)", len(m.activities)))
	var foot string
	if m.confirmClr {
		foot = t.WarnText.Render("Press [c] again to confirm clearing all history, [esc] to cancel.")
	} else {
		foot = t.Muted.Render("[j/k] navigate · [r] refresh · [c] clear history")
	}
	return lipgloss.JoinVertical(lipgloss.Left, append(rows, "", total, foot)...)
}

func (m *RecentModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "clear")),
	}
}

func (*RecentModel) InputFocused() bool { return false }
