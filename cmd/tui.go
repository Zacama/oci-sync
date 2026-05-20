package cmd

import (
	"github.com/spf13/cobra"

	"github.com/tiramission/oci-sync/internal/tui"
)

func newTUICmd() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Launch the interactive terminal UI",
		Long: `Launch the full-screen TUI: browse artifacts, push/pull, manage aliases and labels.

Switch tabs with 1-8 or tab/shift+tab. Press ? for help and q to quit.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return tui.Run(cmd.Context())
		},
	}
}
