package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// toastShownMsg carries a transient notification to display in the corner.
type toastShownMsg struct {
	text string
	kind toastKind
}

type toastKind int

const (
	toastInfo toastKind = iota
	toastOK
	toastErr
)

// toastExpiredMsg is dispatched after a delay to dismiss the toast.
type toastExpiredMsg struct{ id int }

func scheduleToastExpiry(id int, delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return toastExpiredMsg{id: id}
	})
}
