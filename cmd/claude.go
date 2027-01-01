package cmd

import (
	"github.com/spf13/cobra"

	"github.com/shibataka000/agents-notify/notification"
)

func newClaudeCommand(send SendFunc) *cobra.Command {
	return &cobra.Command{
		Use:   "claude",
		Short: "Handle a Claude Code hook (Notification, Stop) from stdin",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return notify(cmd.InOrStdin(), notification.ParseClaude, send)
		},
	}
}
