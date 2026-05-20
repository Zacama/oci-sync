// Package tui implements the interactive terminal UI invoked by `oci-sync tui`.
// The package is organized around the elm architecture: Model holds state,
// Update reduces messages, and View renders. Sub-tabs live in internal/tui/tabs.
package tui

import (
	"context"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/log/v2"

	"github.com/tiramission/oci-sync/internal/config"
	"github.com/tiramission/oci-sync/internal/tui/logsink"
)

// Run launches the TUI program and blocks until the user exits.
// charm.land/log/v2 output is redirected to a ring buffer for the
// duration so it doesn't disturb the alternate screen.
func Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if !isTerminal(os.Stdout) {
		return fmt.Errorf("stdout is not a terminal; cannot launch TUI")
	}

	sink := logsink.New(200)
	log.Default().SetOutput(sink)
	defer log.Default().SetOutput(os.Stderr)

	model := NewModel(ctx, sink, config.GetTUITheme())
	prog := tea.NewProgram(model, tea.WithContext(ctx))
	_, err := prog.Run()
	return err
}

// isTerminal returns true when f is connected to a terminal. The check is
// best-effort; bubbletea has its own probing, so we keep this simple.
func isTerminal(f *os.File) bool {
	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return (stat.Mode() & os.ModeCharDevice) != 0
}
