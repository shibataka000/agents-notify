package cmd

import (
	"github.com/spf13/cobra"

	"github.com/shibataka000/agent-notify/hooks/copilot"
)

func newCopilotCommand(notify NotifyFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "copilot",
		Short: "Handle a GitHub Copilot CLI hook from stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return handleHook[copilot.InputPayload](cmd.InOrStdin(), "GitHub Copilot CLI", notify)
		},
	}
}
