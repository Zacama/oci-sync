package tabs

import (
	tea "charm.land/bubbletea/v2"

	"github.com/tiramission/oci-sync/internal/cache"
)

// statsLoadedMsg carries the result of an async stats reload (Dashboard tab).
type statsLoadedMsg struct {
	stats *cache.ActivityStats
	err   error
}

func loadStats() tea.Cmd {
	return func() tea.Msg {
		s, err := cache.GetStats(10)
		return statsLoadedMsg{stats: s, err: err}
	}
}
