package cmd

import (
	"github.com/spf13/cobra"

	"github.com/shibataka000/agents-notify/notification"
)

func newCopilotCommand(send SendFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "copilot",
		Short: "Handle a GitHub Copilot CLI hook (Notification, Stop) from stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notify(cmd.InOrStdin(), notification.ParseCopilot, send)
		},
	}
}
