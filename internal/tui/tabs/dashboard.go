package tabs

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/bubbles/v2/key"

	"github.com/tiramission/oci-sync/internal/cache"
)

// DashboardModel renders overall stats and recent activity.
type DashboardModel struct {
	stats    *cache.ActivityStats
	loadErr  error
	selected int
}

// NewDashboard constructs the dashboard tab.
func NewDashboard() *DashboardModel { return &DashboardModel{} }

func (*DashboardModel) ID() ID { return Dashboard }

func (m *DashboardModel) Init() tea.Cmd { return loadStats() }

func (m *DashboardModel) Update(msg tea.Msg, ctx Ctx) (Tab, tea.Cmd) {
	switch msg := msg.(type) {
	case statsLoadedMsg:
		m.stats = msg.stats
		m.loadErr = msg.err
	case tea.KeyPressMsg:
		switch msg.String() {
		case "j", "down":
			if m.selected < 3 {
				m.selected++
			}
		case "k", "up":
			if m.selected > 0 {
				m.selected--
			}
		case "r":
			return m, loadStats()
		}
	}
	return m, nil
}

func (m *DashboardModel) KeyMap() []key.Binding {
	return []key.Binding{
		key.NewBinding(key.WithKeys("j", "k"), key.WithHelp("j/k", "navigate")),
		key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
	}
}

func (*DashboardModel) InputFocused() bool { return false }
